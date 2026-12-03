//go:build phpx

package phpx

import (
	"math"
	"testing"
	"time"
)

// TestCivilRoundtrip pins the proleptic Gregorian conversion at both ends of
// php's 64-bit timestamp range and across an ordinary span.
func TestCivilRoundtrip(t *testing.T) {
	for _, tc := range []struct {
		year int64
		mon  int
		day  int
		days int64
	}{
		{1970, 1, 1, 0},
		{2000, 3, 1, 11017},
		{1969, 12, 31, -1},
		{-292277022657, 1, 27, -106751991167301},
		{-292277022657, 1, 28, -106751991167300},
	} {
		if got := phpxDaysFromCivil(tc.year, tc.mon, tc.day); got != tc.days {
			t.Errorf("daysFromCivil(%d-%02d-%02d) = %d, want %d", tc.year, tc.mon, tc.day, got, tc.days)
		}
		year, mon, day := phpxCivilFromDays(tc.days)
		if year != tc.year || mon != tc.mon || day != tc.day {
			t.Errorf("civilFromDays(%d) = %d-%02d-%02d, want %d-%02d-%02d", tc.days, year, mon, day, tc.year, tc.mon, tc.day)
		}
	}
	for days := int64(-200000); days <= 200000; days += 997 {
		year, mon, day := phpxCivilFromDays(days)
		if got := phpxDaysFromCivil(year, mon, day); got != days {
			t.Fatalf("round trip of day %d = %d", days, got)
		}
	}
}

// TestCalendarAtPHPIntMin covers php's first timestamp: PHP_INT_MIN seconds is
// -292277022657-01-27 08:29:52, and midnight after it is the first day php's
// date strings read back as themselves.
func TestCalendarAtPHPIntMin(t *testing.T) {
	cal := phpxCalendarOf(time.Unix(math.MinInt64, 0).UTC())
	if cal.year != -292277022657 || cal.month != 1 || cal.day != 27 ||
		cal.hour != 8 || cal.minute != 29 || cal.second != 52 {
		t.Fatalf("PHP_INT_MIN reads %d-%02d-%02d %02d:%02d:%02d", cal.year, cal.month, cal.day, cal.hour, cal.minute, cal.second)
	}
	if got, want := phpxFormatCalendar(cal, "Y-m-d H:i:s"), "-292277022657-01-27 08:29:52"; got != want {
		t.Errorf("format = %q, want %q", got, want)
	}
	if got, want := phpxFormatCalendar(cal, "U"), "-9223372036854775808"; got != want {
		t.Errorf("U = %q, want %q", got, want)
	}

	// The first day whose midnight has a timestamp reads back as itself.
	first := phpxCalendar{year: -292277022657, month: 1, day: 28, loc: time.UTC}
	if got, want := phpxCalendarTime(first).Unix(), int64(-9223372036854720000); got != want {
		t.Errorf("first day timestamp = %d, want %d", got, want)
	}
	// The day before wraps, as php's own parser wraps it.
	before := phpxCalendar{year: -292277022657, month: 1, day: 27, loc: time.UTC}
	if got, want := phpxCalendarTime(before).Unix(), int64(9223372036854745216); got != want {
		t.Errorf("wrapped day timestamp = %d, want %d", got, want)
	}
}

// TestCalendarAgreesOnOrdinaryDates pins the formatter's choice: a date Go's
// calendar names is read from Go, so no ordinary output changes.
func TestCalendarAgreesOnOrdinaryDates(t *testing.T) {
	for _, t0 := range []time.Time{
		time.Date(1, 1, 1, 0, 0, 0, 0, time.UTC),
		time.Date(1969, 12, 31, 23, 59, 59, 0, time.UTC),
		time.Date(2024, 2, 29, 12, 34, 56, 789000000, time.UTC),
		time.Date(9999, 12, 31, 23, 59, 59, 0, time.UTC),
	} {
		if cal := phpxCalendarOf(t0); !phpxCalendarAgrees(t0, cal) {
			t.Errorf("%s: Go's fields and the civil fields disagree: %+v", t0, cal)
		}
		if got, want := phpxFormatCalendar(phpxCalendarOf(t0), "Y-m-d H:i:s"), t0.Format("2006-01-02 15:04:05"); got != want {
			t.Errorf("%s: calendar format = %q, want %q", t0, got, want)
		}
	}
}

// TestCalendarWeekday pins the weekday a calendar field set answers, where
// time.Weekday would have wrapped.
func TestCalendarWeekday(t *testing.T) {
	if got := phpxWeekday(0); got != 4 {
		t.Errorf("1970-01-01 weekday = %d, want Thursday (4)", got)
	}
	cal := phpxCalendar{year: 2024, month: 2, day: 29}
	if got, want := phpxFormatCalendar(cal, "D N w"), "Thu 4 4"; got != want {
		t.Errorf("weekday format = %q, want %q", got, want)
	}
}
