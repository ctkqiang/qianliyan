package utilities

// CharWidth exposes the wcwidth approximation so the TUI canvas can advance the
// cursor correctly for CJK labels and symbols.
func CharWidth(char rune) int { return runeWidth(char) }
