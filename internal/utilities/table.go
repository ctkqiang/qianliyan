package utilities

import (
	"fmt"
	"strings"

	"github.com/ctkqiang/qianliyan/internal/constants"
)

// Output primitives: heading, rule, key/value block, table.
//
// Three shapes must remain readable: wide split panes, an 80-column terminal,
// and a 40-column Termux portrait. The table renderer degrades to a stacked
// layout instead of producing horizontal scroll.

// Heading prints a section marker: cyan bar + bold title + dim note.
func Heading(title string, note string) {
	Println()
	bar := Paint("│", constants.ColorCyan)
	label := Bold(title)
	if note != "" && SizeNow() == SizeCompact {
		Printf("%s %s\n", bar, label)
		Printf("  %s\n", Dim(note))
		return
	}
	if note == "" {
		Printf("%s %s\n", bar, label)
		return
	}
	Printf("%s %s %s\n", bar, label, Dim(note))
}

// Rule prints a dim separator capped at 100 columns.
func Rule() {
	width := LayoutWidth()
	if width > 100 {
		width = 100
	}
	if width < 20 {
		width = 20
	}
	Println(Dim(strings.Repeat("─", width)))
}

type KeyValue struct {
	Key   string
	Value string
}

// Block prints aligned "label : value" pairs, wrapping values with a hanging
// indent. Compact terminals stack the value under its label.
func Block(pairs []KeyValue, indent int) {
	if len(pairs) == 0 {
		return
	}
	prefix := strings.Repeat(" ", indent)
	labelWidth := 0
	for _, pair := range pairs {
		if width := Width(pair.Key); width > labelWidth {
			labelWidth = width
		}
	}

	contentWidth := ContentWidth()
	compact := SizeNow() == SizeCompact

	for _, pair := range pairs {
		value := pair.Value
		if value == "" {
			value = "—"
		}
		if compact {
			Printf("%s%s\n", prefix, Dim(pair.Key))
			Printf("%s  %s\n", prefix, value)
			continue
		}

		padding := strings.Repeat(" ", labelWidth-Width(pair.Key))
		valueBudget := 0
		if contentWidth > 0 {
			valueBudget = contentWidth - indent - labelWidth - 3
		}

		if valueBudget > 0 && Width(value) > valueBudget {
			lines := Wrap(value, valueBudget)
			Printf("%s%s%s : %s\n", prefix, Dim(pair.Key), padding, lines[0])
			valueIndent := prefix + strings.Repeat(" ", labelWidth+3)
			for _, line := range lines[1:] {
				Printf("%s%s\n", valueIndent, line)
			}
			continue
		}
		Printf("%s%s%s : %s\n", prefix, Dim(pair.Key), padding, value)
	}
}

func KeyValues(pairs []KeyValue) { Block(pairs, 2) }

// Table renders a titled table. Empty rows print an explicit "(no data)"
// instead of silently producing a header with nothing beneath it.
func Table(title string, headers []string, rows [][]string) {
	renderTable(title, headers, rows, nil)
}

// ColoredTable adds per-column colorizers (nil means plain).
func ColoredTable(title string, headers []string, colorizers []func(string) string, rows [][]string) {
	renderTable(title, headers, rows, colorizers)
}

func renderTable(title string, headers []string, rows [][]string, colorizers []func(string) string) {
	if title != "" {
		Heading(title, "")
	}
	if len(rows) == 0 {
		Println("  " + Dim("(no data)"))
		return
	}

	compact := SizeNow() == SizeCompact
	if compact {
		renderStacked(headers, rows)
		return
	}

	widths := make([]int, len(headers))
	for index, header := range headers {
		widths[index] = Width(header)
	}
	for _, row := range rows {
		for index := range headers {
			if index < len(row) {
				if width := Width(row[index]); width > widths[index] {
					widths[index] = width
				}
			}
		}
	}

	// Shrink the widest columns until the table fits. Minimum column width is
	// the header length capped at 12, so the result stays identifiable.
	if budget := ContentWidth(); budget > 0 {
		for {
			total := 2
			for _, width := range widths {
				total += width + 2
			}
			if total <= budget {
				break
			}
			widest := 0
			for index := 1; index < len(widths); index++ {
				if widths[index] > widths[widest] {
					widest = index
				}
			}
			floor := Width(headers[widest])
			if floor > 12 {
				floor = 12
			}
			if floor < 6 {
				floor = 6
			}
			if widths[widest] <= floor {
				break
			}
			widths[widest]--
		}
	}

	headerCells := make([]string, len(headers))
	for index, header := range headers {
		headerCells[index] = PadRight(Ellipsis(header, widths[index]), widths[index])
	}
	Println("  " + Bold(strings.Join(headerCells, "  ")))

	for _, row := range rows {
		cells := make([]string, len(headers))
		for index := range headers {
			value := ""
			if index < len(row) {
				value = row[index]
			}
			value = Ellipsis(value, widths[index])
			if colorizers != nil && index < len(colorizers) && colorizers[index] != nil {
				value = colorizers[index](value)
			}
			cells[index] = PadRight(value, widths[index]+(Width(value)-Width(StripANSI(value))))
		}
		Println("  " + strings.TrimRight(strings.Join(cells, "  "), " "))
	}
}

func renderStacked(headers []string, rows [][]string) {
	for index, row := range rows {
		if index > 0 {
			Println()
		}
		if len(row) == 0 {
			continue
		}
		Printf("  %s\n", Bold(row[0]))
		for column := 1; column < len(row) && column < len(headers); column++ {
			value := row[column]
			if value == "" {
				value = "—"
			}
			Printf("    %s %s\n", Dim(headers[column]+":"), value)
		}
	}
}

// Section is a convenience for a heading followed by a key/value block.
func Section(title string, pairs []KeyValue) {
	Heading(title, "")
	KeyValues(pairs)
}

// Bullet prints one indented list item.
func Bullet(text string) { Printf("  %s %s\n", Dim("•"), text) }

// Code prints a command example with a dim prefix.
func Code(command string) { Printf("    %s\n", Paint(command, constants.ColorCyan)) }

// ErrorLine prints a red error without the log prefix, for usage failures.
func ErrorLine(format string, args ...any) {
	Println(Red(fmt.Sprintf(format, args...)))
}
