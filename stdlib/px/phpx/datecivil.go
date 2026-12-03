//go:build phpx

package phpx

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// phpxCalendar is a date's calendar fields beside its timestamp, the way php
// keeps them. Go's time.Time names a year only within about ±292 billion; php
// keeps the year it was given and computes the timestamp separately, so a date
// at php's 64-bit edges still formats the day that was written.
type phpxCalendar struct {
	year                       int64
	month, day                 int
	hour, minute, second, nsec int
	loc                        *time.Location
	unix                       int64
}

// phpxCalendarOf reads the calendar fields of an instant in its own zone. The
// fields count from the Unix second, which spans php's whole range, and never
// from Go's internal date.
func phpxCalendarOf(t time.Time) phpxCalendar {
	_, off := t.Zone()
	sec := t.Unix()
	local := sec + int64(off)
	days := phpxFloorDiv(local, 86400)
	rem := local - days*86400
	year, month, day := phpxCivilFromDays(days)
	return phpxCalendar{
		year: year, month: month, day: day,
		hour: int(rem / 3600), minute: int(rem / 60 % 60), second: int(rem % 60),
		nsec: t.Nanosecond(), loc: t.Location(), unix: sec,
	}
}

// phpxCalendarTime is the instant the calendar fields name in their zone. A
// date outside the 64-bit second range wraps the way php's arithmetic does.
func phpxCalendarTime(c phpxCalendar) time.Time {
	days := phpxDaysFromCivil(c.year, c.month, c.day)
	utc := days*86400 + int64(c.hour*3600+c.minute*60+c.second)
	if c.loc == nil {
		return time.Unix(utc, int64(c.nsec)).UTC()
	}
	// The fields are local to the zone, so the instant is the UTC reading less
	// the zone's offset at that moment. A zone whose offset depends on the
	// date gets one refinement.
	t := time.Unix(utc, int64(c.nsec)).In(c.loc)
	_, off := t.Zone()
	sec := utc - int64(off)
	t = time.Unix(sec, int64(c.nsec)).In(c.loc)
	if _, again := t.Zone(); again != off {
		t = time.Unix(utc-int64(again), int64(c.nsec)).In(c.loc)
	}
	return t
}

// phpxCalendarAgrees reports whether Go's own reading of t names the same
// fields: false where Go's calendar has wrapped, which is where php reads the
// civil fields instead.
func phpxCalendarAgrees(t time.Time, c phpxCalendar) bool {
	y, mo, d := t.Date()
	if int64(y) != c.year || int(mo) != c.month || d != c.day {
		return false
	}
	return t.Hour() == c.hour && t.Minute() == c.minute &&
		t.Second() == c.second && t.Nanosecond() == c.nsec
}

// phpxSameFields reports whether two calendars name the same day and time.
func phpxSameFields(a, b phpxCalendar) bool {
	return a.year == b.year && a.month == b.month && a.day == b.day &&
		a.hour == b.hour && a.minute == b.minute && a.second == b.second &&
		a.nsec == b.nsec
}

// phpxFloorDiv divides rounding toward negative infinity.
func phpxFloorDiv(a, b int64) int64 {
	q := a / b
	if a%b != 0 && (a < 0) != (b < 0) {
		q--
	}
	return q
}

// phpxDaysFromCivil counts days since 1970-01-01 in the proleptic Gregorian
// calendar, Howard Hinnant's algorithm with int64 arithmetic.
func phpxDaysFromCivil(year int64, month, day int) int64 {
	y := year
	if month <= 2 {
		y--
	}
	era := phpxFloorDiv(y, 400)
	yoe := y - era*400
	mp := int64(month)
	if month > 2 {
		mp -= 3
	} else {
		mp += 9
	}
	doy := (153*mp+2)/5 + int64(day) - 1
	doe := yoe*365 + yoe/4 - yoe/100 + doy
	return era*146097 + doe - 719468
}

// phpxCivilFromDays is the inverse of phpxDaysFromCivil.
func phpxCivilFromDays(days int64) (int64, int, int) {
	z := days + 719468
	era := phpxFloorDiv(z, 146097)
	doe := z - era*146097
	yoe := (doe - doe/1460 + doe/36524 - doe/146096) / 365
	y := yoe + era*400
	doy := doe - (365*yoe + yoe/4 - yoe/100)
	mp := (5*doy + 2) / 153
	d := doy - (153*mp+2)/5 + 1
	m := mp + 3
	if mp >= 10 {
		m = mp - 9
		y++
	}
	return y, int(m), int(d)
}

var phpxDayShort = [...]string{"Sun", "Mon", "Tue", "Wed", "Thu", "Fri", "Sat"}
var phpxDayLong = [...]string{"Sunday", "Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday"}
var phpxMonthShort = [...]string{"Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sep", "Oct", "Nov", "Dec"}
var phpxMonthLong = [...]string{"January", "February", "March", "April", "May", "June", "July", "August", "September", "October", "November", "December"}

// phpxWeekday answers php's w: 0 for Sunday through 6.
func phpxWeekday(days int64) int {
	return int(((days+4)%7 + 7) % 7)
}

// phpxLeapYear reports a Gregorian leap year, including year zero.
func phpxLeapYear(y int64) bool { return y%4 == 0 && (y%100 != 0 || y%400 == 0) }

// phpxDaysInMonth answers the length of month in year.
func phpxDaysInMonth(y int64, m int) int {
	switch m {
	case 2:
		if phpxLeapYear(y) {
			return 29
		}
		return 28
	case 4, 6, 9, 11:
		return 30
	}
	return 31
}

// phpxISOWeek answers the ISO year and week the day falls in.
func phpxISOWeek(days int64) (int64, int) {
	wd := phpxWeekday(days)
	iso := wd
	if iso == 0 {
		iso = 7
	}
	thursday := days + int64(4-iso)
	isoYear, _, _ := phpxCivilFromDays(thursday)
	jan4 := phpxDaysFromCivil(isoYear, 1, 4)
	j4 := phpxWeekday(jan4)
	if j4 == 0 {
		j4 = 7
	}
	firstThursday := jan4 + int64(4-j4)
	return isoYear, int((thursday-firstThursday)/7) + 1
}

// phpxFormatCalendar writes a layout from calendar fields, for a date beyond
// the range Go's own formatting can name.
func phpxFormatCalendar(c phpxCalendar, layout string) string {
	var b strings.Builder
	if c.loc == nil {
		c.loc = time.UTC
	}
	t := time.Unix(c.unix, int64(c.nsec)).In(c.loc)
	days := phpxDaysFromCivil(c.year, c.month, c.day)
	wd := phpxWeekday(days)
	for i := 0; i < len(layout); i++ {
		ch := layout[i]
		switch ch {
		case '\\':
			if i+1 < len(layout) {
				i++
				b.WriteByte(layout[i])
			}
		case 'd':
			fmt.Fprintf(&b, "%02d", c.day)
		case 'D':
			b.WriteString(phpxDayShort[wd])
		case 'j':
			b.WriteString(strconv.Itoa(c.day))
		case 'l':
			b.WriteString(phpxDayLong[wd])
		case 'N':
			n := wd
			if n == 0 {
				n = 7
			}
			b.WriteString(strconv.Itoa(n))
		case 'w':
			b.WriteString(strconv.Itoa(wd))
		case 'z':
			b.WriteString(strconv.FormatInt(days-phpxDaysFromCivil(c.year, 1, 1), 10))
		case 'W':
			_, week := phpxISOWeek(days)
			fmt.Fprintf(&b, "%02d", week)
		case 'F':
			b.WriteString(phpxMonthLong[c.month-1])
		case 'm':
			fmt.Fprintf(&b, "%02d", c.month)
		case 'M':
			b.WriteString(phpxMonthShort[c.month-1])
		case 'n':
			b.WriteString(strconv.Itoa(c.month))
		case 't':
			b.WriteString(strconv.Itoa(phpxDaysInMonth(c.year, c.month)))
		case 'L':
			if phpxLeapYear(c.year) {
				b.WriteByte('1')
			} else {
				b.WriteByte('0')
			}
		case 'o':
			isoYear, _ := phpxISOWeek(days)
			b.WriteString(strconv.FormatInt(isoYear, 10))
		case 'Y':
			b.WriteString(phpxFormatYear(c.year))
		case 'y':
			y := c.year % 100
			if y < 0 {
				y = -y
			}
			fmt.Fprintf(&b, "%02d", y)
		case 'a':
			if c.hour < 12 {
				b.WriteString("am")
			} else {
				b.WriteString("pm")
			}
		case 'A':
			if c.hour < 12 {
				b.WriteString("AM")
			} else {
				b.WriteString("PM")
			}
		case 'g':
			h := c.hour % 12
			if h == 0 {
				h = 12
			}
			b.WriteString(strconv.Itoa(h))
		case 'G':
			b.WriteString(strconv.Itoa(c.hour))
		case 'h':
			h := c.hour % 12
			if h == 0 {
				h = 12
			}
			fmt.Fprintf(&b, "%02d", h)
		case 'H':
			fmt.Fprintf(&b, "%02d", c.hour)
		case 'i':
			fmt.Fprintf(&b, "%02d", c.minute)
		case 's':
			fmt.Fprintf(&b, "%02d", c.second)
		case 'u':
			fmt.Fprintf(&b, "%06d", c.nsec/1000)
		case 'v':
			fmt.Fprintf(&b, "%03d", c.nsec/1000000)
		case 'e':
			b.WriteString(c.loc.String())
		case 'I':
			if t.IsDST() {
				b.WriteByte('1')
			} else {
				b.WriteByte('0')
			}
		case 'O':
			_, off := t.Zone()
			b.WriteString(phpxZoneOffset(off, false))
		case 'P':
			_, off := t.Zone()
			b.WriteString(phpxZoneOffset(off, true))
		case 'p':
			if _, off := t.Zone(); off == 0 {
				b.WriteByte('Z')
			} else {
				b.WriteString(phpxZoneOffset(off, true))
			}
		case 'T':
			b.WriteString(t.Format("MST"))
		case 'Z':
			_, off := t.Zone()
			b.WriteString(strconv.Itoa(off))
		case 'c':
			b.WriteString(phpxFormatCalendar(c, "Y-m-d\\TH:i:sP"))
		case 'r':
			b.WriteString(phpxFormatCalendar(c, "D, d M Y H:i:s O"))
		case 'U':
			b.WriteString(strconv.FormatInt(c.unix, 10))
		case 'S':
			b.WriteString(phpxOrdinal(c.day))
		default:
			b.WriteByte(ch)
		}
	}
	return b.String()
}

// phpxFormatYear writes Y: a negative year keeps its sign, and a year of
// fewer than four digits is zero-padded.
func phpxFormatYear(year int64) string {
	s := strconv.FormatInt(year, 10)
	digits := s
	if year < 0 {
		digits = s[1:]
	}
	for len(digits) < 4 {
		digits = "0" + digits
	}
	if year < 0 {
		return "-" + digits
	}
	return digits
}

// phpxZoneOffset writes +hhmm or +hh:mm.
func phpxZoneOffset(off int, colon bool) string {
	sign := '+'
	if off < 0 {
		sign = '-'
		off = -off
	}
	if colon {
		return fmt.Sprintf("%c%02d:%02d", sign, off/3600, off/60%60)
	}
	return fmt.Sprintf("%c%02d%02d", sign, off/3600, off/60%60)
}

// phpxOrdinal writes the English suffix of a day of the month.
func phpxOrdinal(day int) string {
	suf := "th"
	if day%100 < 11 || day%100 > 13 {
		switch day % 10 {
		case 1:
			suf = "st"
		case 2:
			suf = "nd"
		case 3:
			suf = "rd"
		}
	}
	return suf
}

// phpxRelativeCalendar applies a relative spec to calendar fields, for a date
// whose timestamp has no calendar form in Go. Only the units php keeps as
// calendar fields move the day; seconds and minutes change the time of day.
func phpxRelativeCalendar(spec string, c phpxCalendar) (phpxCalendar, bool) {
	fields := strings.Fields(strings.ToLower(spec))
	days := phpxDaysFromCivil(c.year, c.month, c.day)
	hour, minute, second := c.hour, c.minute, c.second
	ok := false
	for i := 0; i+1 < len(fields); i += 2 {
		n, err := strconv.Atoi(strings.TrimPrefix(fields[i], "+"))
		if err != nil {
			return c, false
		}
		switch strings.TrimSuffix(fields[i+1], "s") {
		case "sec", "second":
			second += n
		case "min", "minute":
			minute += n
		case "hour":
			hour += n
		case "day":
			days += int64(n)
		case "week":
			days += int64(7 * n)
		case "month":
			month := int(c.month) + n
			year := c.year + int64((month-1)/12)
			month = (month-1)%12 + 1
			if month <= 0 {
				month += 12
				year--
			}
			days = phpxDaysFromCivil(year, month, c.day)
		case "year":
			days = phpxDaysFromCivil(c.year+int64(n), c.month, c.day)
		default:
			return c, false
		}
		ok = true
	}
	if !ok {
		return c, false
	}
	// Carry the time of day into whole days.
	for second < 0 {
		second += 60
		minute--
	}
	for second >= 60 {
		second -= 60
		minute++
	}
	for minute < 0 {
		minute += 60
		hour--
	}
	for minute >= 60 {
		minute -= 60
		hour++
	}
	for hour < 0 {
		hour += 24
		days--
	}
	for hour >= 24 {
		hour -= 24
		days++
	}
	year, month, day := phpxCivilFromDays(days)
	return phpxCalendar{
		year: year, month: month, day: day, hour: hour, minute: minute,
		second: second, nsec: c.nsec, loc: c.loc,
	}, true
}
