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
	return RangeLabel(monday, monday.AddDate(0, 0, 6))
}

// RangeLabel names the days between two dates, inclusive.
func RangeLabel(from, to time.Time) string {
	end := to.Format("2 Jan 2006")
	switch {
	case from.Year() != to.Year():
		return from.Format("2 Jan 2006") + " – " + end
	case from.Month() != to.Month():
		return from.Format("2 Jan") + " – " + end
	default:
		return from.Format("2") + "–" + end
	}
}
