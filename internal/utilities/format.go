package utilities

import (
	"fmt"
	"strings"
	"time"
)

// FormatAgePair is a small helper for layer rails: "12s" plus a staleness word.
func FormatAgePair(age time.Duration) (string, string) {
	if age <= 0 {
		return "never", "STALE"
	}
	label := FormatAge(age)
	switch {
	case age < 2*time.Minute:
		return label, "FRESH"
	case age < 15*time.Minute:
		return label, "AGING"
	default:
		return label, "STALE"
	}
}

// JoinNonEmpty joins non-empty strings with sep. The layer rail uses it to
// avoid double separators when a source name is missing.
func JoinNonEmpty(sep string, values ...string) string {
	kept := make([]string, 0, len(values))
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			kept = append(kept, value)
		}
	}
	return strings.Join(kept, sep)
}

// Plural picks the singular/plural word for a count.
func Plural(count int, singular, plural string) string {
	if count == 1 {
		return fmt.Sprintf("%d %s", count, singular)
	}
	return fmt.Sprintf("%d %s", count, plural)
}

// FormatHeadlineTime is the news wire's compact timestamp: HH:MM for today,
// "Jan02" for older items. Without the date, yesterday's 12:00 looks newer than
// today's 11:33.
func FormatHeadlineTime(at time.Time) string {
	if at.IsZero() {
		return "—"
	}
	at = at.UTC()
	now := time.Now().UTC()
	if at.Year() == now.Year() && at.YearDay() == now.YearDay() {
		return at.Format("15:04")
	}
	return at.Format("Jan02")
}
