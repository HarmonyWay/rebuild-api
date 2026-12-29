// Package checkins records daily habit check-ins and counts streaks.
package checkins

import (
	"errors"
	"time"
)

const dateLayout = "2006-01-02"

var ErrInvalidDate = errors.New("date must be YYYY-MM-DD")

// ParseDate reads a calendar date. Dates are kept as midnight UTC.
func ParseDate(s string) (time.Time, error) {
	d, err := time.Parse(dateLayout, s)
	if err != nil {
		return time.Time{}, ErrInvalidDate
	}
	return d, nil
}

// FormatDate writes a calendar date as YYYY-MM-DD.
func FormatDate(d time.Time) string { return d.Format(dateLayout) }

// LocalDate is the calendar date at moment t in loc, kept as midnight UTC
// like every date in this package.
func LocalDate(t time.Time, loc *time.Location) time.Time {
	y, m, d := t.In(loc).Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}
