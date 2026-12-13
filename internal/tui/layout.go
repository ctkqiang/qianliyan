package tui

// Layout is the responsive box model for the console. It is computed every
// frame from the real terminal size, so a resize (or an SSH client changing
// window size) never leaves panels overlapping.
type Layout struct {
	Width  int
	Height int

	Header Rect
	Footer Rect
	Main   Rect

	Left      Rect
	Globe     Rect
	Right     Rect
	ShowLeft  bool
	ShowRight bool
	ShowKeys  bool

	LeftInner  Rect
	GlobeInner Rect
	RightInner Rect
	FooterKeys Rect
	Ticker     Rect
	NewsTicker Rect
	ShowNews   bool
}

// ComputeLayout picks the widest useful three-pane arrangement, degrading to a
// globe-only console below 72 columns. The thresholds are driven by the actual
// content minimums, not by device names.
func ComputeLayout(width, height int) Layout {
	layout := Layout{Width: width, Height: height}
	if width < 2 || height < 2 {
		return layout
	}

	headerHeight := 2
	footerHeight := 2
	if height >= 30 {
		footerHeight = 3
	}
	if height < 22 {
		headerHeight = 1
	}
	if height < 20 {
		footerHeight = 2
	}
	if height < 16 {
		headerHeight = 1
		footerHeight = 1
	}

	layout.Header = Rect{X: 1, Y: 1, W: width - 2, H: headerHeight}
	layout.Footer = Rect{X: 1, Y: height - 1 - footerHeight, W: width - 2, H: footerHeight}
	mainY := 1 + headerHeight
	mainH := height - 2 - headerHeight - footerHeight
	if mainH < 3 {
		mainH = 3
	}
	layout.Main = Rect{X: 1, Y: mainY, W: width - 2, H: mainH}

	switch {
	case width >= 132:
		layout.Left = Rect{X: 1, Y: mainY, W: 28, H: mainH}
		layout.Right = Rect{X: width - 1 - 36, Y: mainY, W: 36, H: mainH}
	case width >= 112:
		layout.Left = Rect{X: 1, Y: mainY, W: 26, H: mainH}
		layout.Right = Rect{X: width - 1 - 30, Y: mainY, W: 30, H: mainH}
	case width >= 96:
		layout.Left = Rect{X: 1, Y: mainY, W: 23, H: mainH}
		layout.Right = Rect{X: width - 1 - 27, Y: mainY, W: 27, H: mainH}
	case width >= 78:
		layout.Left = Rect{X: 1, Y: mainY, W: 21, H: mainH}
	case width >= 64:
		layout.Left = Rect{X: 1, Y: mainY, W: 19, H: mainH}
	}

	layout.ShowLeft = !layout.Left.Empty() && height >= 18
	layout.ShowRight = !layout.Right.Empty() && height >= 24

	globeX := layout.Main.X
	globeW := layout.Main.W
	if layout.ShowLeft {
		globeX = layout.Left.X + layout.Left.W + 1
		globeW = layout.Main.X + layout.Main.W - globeX
	}
	if layout.ShowRight {
		globeW = layout.Right.X - 1 - globeX
	}
	if globeW < 10 {
		layout.ShowLeft = false
		layout.ShowRight = false
		globeX = layout.Main.X
		globeW = layout.Main.W
	}
	layout.Globe = Rect{X: globeX, Y: mainY, W: globeW, H: mainH}

	if layout.ShowLeft {
		layout.LeftInner = Rect{X: 1, Y: 1, W: layout.Left.W - 2, H: layout.Left.H - 2}
	}
	layout.GlobeInner = Rect{X: 1, Y: 1, W: layout.Globe.W - 2, H: layout.Globe.H - 2}
	if layout.ShowRight {
		layout.RightInner = Rect{X: 1, Y: 1, W: layout.Right.W - 2, H: layout.Right.H - 2}
	}

	layout.ShowKeys = footerHeight >= 2
	layout.FooterKeys = Rect{X: layout.Footer.X + 1, Y: layout.Footer.Y, W: layout.Footer.W - 2, H: 1}
	layout.Ticker = Rect{X: layout.Footer.X + 1, Y: layout.Footer.Y + 1, W: layout.Footer.W - 2, H: 1}
	if footerHeight == 1 {
		layout.Ticker = Rect{X: layout.Footer.X + 1, Y: layout.Footer.Y, W: layout.Footer.W - 2, H: 1}
	}
	if footerHeight >= 3 {
		layout.ShowNews = true
		layout.NewsTicker = Rect{X: layout.Footer.X + 1, Y: layout.Footer.Y + 2, W: layout.Footer.W - 2, H: 1}
	}
	return layout
}
