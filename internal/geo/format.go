package geo

import (
	"fmt"
	"strconv"
)

// Numeric formatting helpers kept out of the maths files so importing geo does
// not implicitly pull fmt into hot paths.
func itoa(value int) string { return strconv.Itoa(value) }

func formatFixed(value float64, precision int) string {
	return strconv.FormatFloat(value, 'f', precision, 64)
}

// FormatNumber renders a float with a fixed precision, dropping trailing zeros
// once. Used for magnitudes and altitudes in the inspector.
func FormatNumber(value float64, precision int) string {
	rendered := strconv.FormatFloat(value, 'f', precision, 64)
	for len(rendered) > 0 && rendered[len(rendered)-1] == '0' {
		rendered = rendered[:len(rendered)-1]
	}
	if len(rendered) > 0 && rendered[len(rendered)-1] == '.' {
		rendered = rendered[:len(rendered)-1]
	}
	if rendered == "" {
		return "0"
	}
	return rendered
}

// FormatAltitude renders metres as flight levels / kilometres.
func FormatAltitude(metres float64) string {
	if metres <= 0 {
		return "GND"
	}
	if metres > 3000 {
		return fmt.Sprintf("FL%03d", int(metres*3.28084/100))
	}
	return fmt.Sprintf("%.1f km", metres/1000)
}

// FormatSpeed renders knots with a km/h companion in the inspector.
func FormatSpeed(knots float64) string {
	if knots <= 0 {
		return "0 kt"
	}
	return fmt.Sprintf("%.0f kt", knots)
}
