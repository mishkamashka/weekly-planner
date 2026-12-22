// Package week has helpers for Monday–Sunday calendar weeks.
package week

import "time"

// DayIndex returns 0 for Monday through 6 for Sunday.
func DayIndex(date time.Time) int {
	return (int(date.Weekday()) + 6) % 7
}

// Monday returns the first day of the date's week.
func Monday(date time.Time) time.Time {
	return date.AddDate(0, 0, -DayIndex(date))
}

// Label names the week of the date, e.g. "2–8 Mar 2026".
func Label(date time.Time) string {
	monday := Monday(date)
	sunday := monday.AddDate(0, 0, 6)
	end := sunday.Format("2 Jan 2006")
	switch {
	case monday.Year() != sunday.Year():
		return monday.Format("2 Jan 2006") + " – " + end
	case monday.Month() != sunday.Month():
		return monday.Format("2 Jan") + " – " + end
	default:
		return monday.Format("2") + "–" + end
	}
}
