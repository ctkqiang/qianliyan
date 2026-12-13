package functions

import (
	"fmt"
	"strconv"
)

// parseSeverity keeps severity validation consistent across watch, brief and
// feeds. Levels are the same 1..5 scale the HUD draws.
func parseSeverity(raw string) (int, error) {
	level, err := strconv.Atoi(raw)
	if err != nil || level < 1 || level > 5 {
		return 0, fmt.Errorf("severity must be between 1 and 5")
	}
	return level, nil
}
