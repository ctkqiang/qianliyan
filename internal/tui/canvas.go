// Package tui implements the alternate-screen console: a canvas renderer, a
// raw terminal driver and the globe/HUD composition.
//
// It deliberately has no third-party dependency. Everything is ANSI SGR, box
// drawing and buffered writes, which is what keeps the binary a single static
// file on Termux, macOS, Linux and Windows.
package tui

import (
	"fmt"
	"strings"

	"github.com/ctkqiang/qianliyan/internal/utilities"
)

// Style is a terminal cell style. Empty colours mean "inherit the canvas
// background"; every theme sets an explicit background so frames are stable
// over transparent terminals.
type Style struct {
	Fg      string
	Bg      string
	Bold    bool
	Dim     bool
	Italic  bool
	Reverse bool
	Blink   bool
}

// Cell is one character cell. R == 0 marks the trailing half of a wide rune and
// is skipped by the renderer.
type Cell struct {
	R     rune
	Style Style
}

// Rect is a half-open rectangle.
type Rect struct {
	X, Y, W, H int
}

func (r Rect) Empty() bool { return r.W <= 0 || r.H <= 0 }

func (r Rect) Contains(x, y int) bool {
	return x >= r.X && x < r.X+r.W && y >= r.Y && y < r.Y+r.H
}

func (r Rect) Intersect(other Rect) Rect {
	x1 := maxInt(r.X, other.X)
	y1 := maxInt(r.Y, other.Y)
	x2 := minInt(r.X+r.W, other.X+other.W)
	y2 := minInt(r.Y+r.H, other.Y+other.H)
	if x2 <= x1 || y2 <= y1 {
		return Rect{}
	}
	return Rect{X: x1, Y: y1, W: x2 - x1, H: y2 - y1}
}

// Canvas is a shared cell buffer with a movable origin. Sub canvases let panels
// draw in local coordinates while clipping to their allocated rectangle.
type Canvas struct {
	width  int
	height int
	buf    []Cell
	stride int
	ox     int
	oy     int
	clip   Rect
}

func NewCanvas(width, height int) *Canvas {
	if width < 0 {
		width = 0
	}
	if height < 0 {
		height = 0
	}
	canvas := &Canvas{
		width: width, height: height,
		buf:    make([]Cell, width*height),
		stride: width,
		clip:   Rect{X: 0, Y: 0, W: width, H: height},
	}
	for index := range canvas.buf {
		canvas.buf[index] = Cell{R: ' '}
	}
	return canvas
}

func (c *Canvas) Width() int  { return c.width }
func (c *Canvas) Height() int { return c.height }
func (c *Canvas) Bounds() Rect {
	return Rect{X: 0, Y: 0, W: c.width, H: c.height}
}

// Sub returns a clipped child canvas at local (x, y).
func (c *Canvas) Sub(x, y, width, height int) *Canvas {
	child := &Canvas{
		width: width, height: height,
		buf: c.buf, stride: c.stride,
		ox: c.ox + x, oy: c.oy + y,
	}
	child.clip = Rect{X: c.ox + x, Y: c.oy + y, W: width, H: height}.Intersect(c.clip)
	return child
}

func (c *Canvas) Set(x, y int, char rune, style Style) {
	absX := c.ox + x
	absY := c.oy + y
	if !c.clip.Contains(absX, absY) {
		return
	}
	if absX < 0 || absY < 0 || absX >= c.stride || absY*c.stride+absX >= len(c.buf) {
		return
	}
	c.buf[absY*c.stride+absX] = Cell{R: char, Style: style}
}

// Get reads a cell in local coordinates (used by tests and hit testing).
func (c *Canvas) Get(x, y int) Cell {
	absX := c.ox + x
	absY := c.oy + y
	if !c.clip.Contains(absX, absY) || absY*c.stride+absX >= len(c.buf) {
		return Cell{R: ' '}
	}
	return c.buf[absY*c.stride+absX]
}

// Text writes a string, advancing by display width. Wide runes occupy two cells;
// the trailing cell is marked with R=0.
func (c *Canvas) Text(x, y int, text string, style Style) int {
	cursor := x
	for _, char := range text {
		if char == '\n' {
			y++
			cursor = x
			continue
		}
		width := utilities.CharWidth(char)
		if width == 0 {
			continue
		}
		c.Set(cursor, y, char, style)
		if width == 2 {
			c.Set(cursor+1, y, 0, style)
		}
		cursor += width
	}
	return cursor
}

// TextRight right-aligns a string inside a width.
func (c *Canvas) TextRight(x, y, width int, text string, style Style) {
	c.Text(x+maxInt(0, width-utilities.Width(text)), y, text, style)
}

// Center centers a string within a width.
func (c *Canvas) Center(x, y, width int, text string, style Style) {
	c.Text(x+maxInt(0, (width-utilities.Width(text))/2), y, text, style)
}

func (c *Canvas) Fill(rect Rect, style Style) {
	for y := rect.Y; y < rect.Y+rect.H; y++ {
		for x := rect.X; x < rect.X+rect.W; x++ {
			c.Set(x, y, ' ', style)
		}
	}
}

func (c *Canvas) HLine(x, y, width int, char rune, style Style) {
	for offset := 0; offset < width; offset++ {
		c.Set(x+offset, y, char, style)
	}
}

func (c *Canvas) VLine(x, y, height int, char rune, style Style) {
	for offset := 0; offset < height; offset++ {
		c.Set(x, y+offset, char, style)
	}
}

// Box draws a single-line frame. A non-empty title is embedded in the top edge
// and truncated with an ellipsis rather than breaking the frame.
func (c *Canvas) Box(rect Rect, style Style, title string) {
	if rect.W < 2 || rect.H < 2 {
		return
	}
	x2 := rect.X + rect.W - 1
	y2 := rect.Y + rect.H - 1
	c.Set(rect.X, rect.Y, '┌', style)
	c.Set(x2, rect.Y, '┐', style)
	c.Set(rect.X, y2, '└', style)
	c.Set(x2, y2, '┘', style)
	c.HLine(rect.X+1, rect.Y, rect.W-2, '─', style)
	c.HLine(rect.X+1, y2, rect.W-2, '─', style)
	c.VLine(rect.X, rect.Y+1, rect.H-2, '│', style)
	c.VLine(x2, rect.Y+1, rect.H-2, '│', style)

	if title == "" || rect.W < 8 {
		return
	}
	label := " " + utilities.Truncate(title, maxInt(1, rect.W-6)) + " "
	c.Text(rect.X+2, rect.Y, label, style)
}

// BoxDouble draws a heavy frame for modal surfaces.
func (c *Canvas) BoxDouble(rect Rect, style Style, title string) {
	if rect.W < 2 || rect.H < 2 {
		return
	}
	x2 := rect.X + rect.W - 1
	y2 := rect.Y + rect.H - 1
	c.Set(rect.X, rect.Y, '╔', style)
	c.Set(x2, rect.Y, '╗', style)
	c.Set(rect.X, y2, '╚', style)
	c.Set(x2, y2, '╝', style)
	c.HLine(rect.X+1, rect.Y, rect.W-2, '═', style)
	c.HLine(rect.X+1, y2, rect.W-2, '═', style)
	c.VLine(rect.X, rect.Y+1, rect.H-2, '║', style)
	c.VLine(x2, rect.Y+1, rect.H-2, '║', style)
	if title == "" || rect.W < 8 {
		return
	}
	label := " " + utilities.Truncate(title, maxInt(1, rect.W-6)) + " "
	// Clear the title gap so double-line glyphs do not mix with text.
	for index := 0; index < utilities.Width(label); index++ {
		c.Set(rect.X+2+index, rect.Y, ' ', style)
	}
	c.Text(rect.X+2, rect.Y, label, style)
}

// Brackets overlays corner ticks, the HUD's cheapest "targeting" cue.
func (c *Canvas) Brackets(rect Rect, style Style, arm int) {
	if rect.W < 4 || rect.H < 4 {
		return
	}
	if arm < 1 {
		arm = 2
	}
	x2 := rect.X + rect.W - 1
	y2 := rect.Y + rect.H - 1
	c.Set(rect.X, rect.Y, '┌', style)
	c.Set(x2, rect.Y, '┐', style)
	c.Set(rect.X, y2, '└', style)
	c.Set(x2, y2, '┘', style)
	c.HLine(rect.X+1, rect.Y, arm, '─', style)
	c.HLine(x2-arm, rect.Y, arm, '─', style)
	c.HLine(rect.X+1, y2, arm, '─', style)
	c.HLine(x2-arm, y2, arm, '─', style)
	c.VLine(rect.X, rect.Y+1, arm, '│', style)
	c.VLine(rect.X, y2-arm, arm, '│', style)
	c.VLine(x2, rect.Y+1, arm, '│', style)
	c.VLine(x2, y2-arm, arm, '│', style)
}

// Reticle draws a target lock around (x, y): four corners plus crosshair ticks.
func (c *Canvas) Reticle(x, y int, style Style, size int) {
	if size < 1 {
		size = 1
	}
	left, right := x-size-1, x+size+1
	top, bottom := y-size-1, y+size+1
	c.Set(left, top, '┌', style)
	c.Set(right, top, '┐', style)
	c.Set(left, bottom, '└', style)
	c.Set(right, bottom, '┘', style)
	for offset := left + 1; offset < right; offset++ {
		c.Set(offset, top, '─', style)
		c.Set(offset, bottom, '─', style)
	}
	for offset := top + 1; offset < bottom; offset++ {
		c.Set(left, offset, '│', style)
		c.Set(right, offset, '│', style)
	}
	// Crosshair ticks beyond the box.
	for offset := 1; offset <= 2; offset++ {
		c.Set(x, top-offset, '│', style)
		c.Set(x, bottom+offset, '│', style)
		c.Set(left-offset, y, '─', style)
		c.Set(right+offset, y, '─', style)
	}
}

// ANSI renders the canvas as one string per row. When colour is disabled the
// result is plain text, which is what snapshots and tests consume.
func (c *Canvas) ANSI(color bool) []string {
	lines := make([]string, 0, c.height)
	for y := 0; y < c.height; y++ {
		var builder strings.Builder
		var current Style
		haveStyle := false

		for x := 0; x < c.width; x++ {
			cell := c.Get(x, y)
			if cell.R == 0 {
				continue
			}
			if color {
				if !haveStyle || cell.Style != current {
					builder.WriteString(sgr(cell.Style))
					current = cell.Style
					haveStyle = true
				}
			} else if cell.R == 0 {
				continue
			}
			if cell.R == 0 {
				continue
			}
			builder.WriteRune(cell.R)
		}

		if color {
			builder.WriteString("\033[0m")
		}
		lines = append(lines, builder.String())
	}
	return lines
}

// Plain strips all styling and trailing spaces. Snapshots in the report and
// CLI `--plain` output use it.
func (c *Canvas) Plain() []string {
	lines := c.ANSI(false)
	for index, line := range lines {
		lines[index] = strings.TrimRight(line, " ")
	}
	return lines
}

func sgr(style Style) string {
	codes := make([]string, 0, 8)
	codes = append(codes, "0")
	if style.Bold {
		codes = append(codes, "1")
	}
	if style.Dim {
		codes = append(codes, "2")
	}
	if style.Italic {
		codes = append(codes, "3")
	}
	if style.Blink {
		codes = append(codes, "5")
	}
	if style.Reverse {
		codes = append(codes, "7")
	}
	if style.Fg != "" {
		if r, g, b, ok := hexRGB(style.Fg); ok {
			codes = append(codes, fmt.Sprintf("38;2;%d;%d;%d", r, g, b))
		}
	}
	if style.Bg != "" {
		if r, g, b, ok := hexRGB(style.Bg); ok {
			codes = append(codes, fmt.Sprintf("48;2;%d;%d;%d", r, g, b))
		}
	}
	return "\033[" + strings.Join(codes, ";") + "m"
}

func hexRGB(value string) (int, int, int, bool) {
	value = strings.TrimPrefix(strings.TrimSpace(value), "#")
	if len(value) != 6 {
		return 0, 0, 0, false
	}
	var r, g, b int
	if _, err := fmt.Sscanf(value, "%02x%02x%02x", &r, &g, &b); err != nil {
		return 0, 0, 0, false
	}
	return r, g, b, true
}

// SortRuns groups same-style cells for the SVG writer.
type svgRun struct {
	X     int
	Text  string
	Style Style
}

func rowRuns(c *Canvas, y int) []svgRun {
	runs := make([]svgRun, 0, 32)
	current := svgRun{X: 0, Style: Style{}}
	var builder strings.Builder

	flush := func() {
		if builder.Len() == 0 {
			return
		}
		current.Text = builder.String()
		runs = append(runs, current)
		builder.Reset()
	}

	for x := 0; x < c.width; x++ {
		cell := c.Get(x, y)
		if cell.R == 0 {
			continue
		}
		if builder.Len() == 0 {
			current = svgRun{X: x, Style: cell.Style}
		} else if cell.Style != current.Style {
			flush()
			current = svgRun{X: x, Style: cell.Style}
		}
		builder.WriteRune(cell.R)
	}
	flush()
	return runs
}

// SVG serialises the canvas with a monospace font. It is the screenshot format
// used by `globe --once --svg`: no GUI, no terminal-specific escape codes, and
// it diffs cleanly in review.
func (c *Canvas) SVG(title string) string {
	const cellWidth = 8.4
	const cellHeight = 16.0
	padding := 16
	width := int(float64(c.width)*cellWidth) + padding*2
	height := int(float64(c.height)*cellHeight) + padding*2

	var builder strings.Builder
	builder.WriteString(fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d">`, width, height, width, height))
	builder.WriteString("\n")
	builder.WriteString(fmt.Sprintf(`<rect width="%d" height="%d" fill="#02070a"/>`, width, height))
	builder.WriteString("\n")

	if title != "" {
		builder.WriteString(fmt.Sprintf(`<text x="%d" y="%d" fill="#5b7d80" font-family="Menlo,monospace" font-size="9">%s</text>`,
			padding, padding-4, escapeXML(title)))
	}

	// Paint backgrounds first so glyphs always sit on top.
	for y := 0; y < c.height; y++ {
		for _, run := range rowRuns(c, y) {
			if run.Style.Bg == "" {
				continue
			}
			builder.WriteString(fmt.Sprintf(`<rect x="%.1f" y="%.1f" width="%.1f" height="%.1f" fill="%s"/>`,
				float64(padding)+float64(run.X)*cellWidth,
				float64(padding)+float64(y)*cellHeight,
				float64(utilities.Width(run.Text))*cellWidth,
				cellHeight,
				run.Style.Bg))
		}
		builder.WriteString("\n")
	}

	for y := 0; y < c.height; y++ {
		for _, run := range rowRuns(c, y) {
			if strings.TrimSpace(run.Text) == "" {
				continue
			}
			fill := run.Style.Fg
			if fill == "" {
				fill = "#c8f4ef"
			}
			weight := "normal"
			if run.Style.Bold {
				weight = "bold"
			}
			opacity := "1"
			if run.Style.Dim {
				opacity = "0.62"
			}
			builder.WriteString(fmt.Sprintf(`<text x="%.1f" y="%.1f" fill="%s" font-family="Menlo,monospace" font-size="13" font-weight="%s" opacity="%s" xml:space="preserve">%s</text>`,
				float64(padding)+float64(run.X)*cellWidth,
				float64(padding)+float64(y+1)*cellHeight-3,
				fill, weight, opacity, escapeXML(run.Text)))
			builder.WriteString("\n")
		}
	}

	builder.WriteString(`<text x="` + fmt.Sprintf("%d", width-padding) + `" y="` + fmt.Sprintf("%d", height-4) + `" fill="#3d5c60" font-family="Menlo,monospace" font-size="8" text-anchor="end">QIANLIYAN // 千里眼</text>`)
	builder.WriteString("\n</svg>\n")
	return builder.String()
}

func escapeXML(text string) string {
	replacer := strings.NewReplacer(
		"&", "&amp;",
		"<", "&lt;",
		">", "&gt;",
		`"`, "&quot;",
		"'", "&apos;",
	)
	return replacer.Replace(text)
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}
