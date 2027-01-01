//go:build phpx

package phpx

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/titpetric/phpx/model"
	"github.com/titpetric/phpx/runner"
)

func init() {
	runner.RegisterArea(`Runtime\PX\Datetime`, registerPhpxDateTime)
}

// DateTimeZone is php's DateTimeZone over a Go location.
type DateTimeZone struct{ loc *time.Location }

// DateTimeImmutable is php's DateTimeImmutable; DateTime shares the type's
// behaviour and mutates in place.
type DateTimeImmutable struct {
	t time.Time
	// fixed holds the calendar fields php keeps beside the timestamp when the
	// year has no time.Time form (php's range reaches -292277022657 and
	// further). A nil fixed is a date Go's own calendar names.
	fixed *phpxCalendar
}

// calendar is the date's calendar fields, the fixed ones when it has them.
func (d *DateTimeImmutable) calendar() phpxCalendar {
	if d.fixed != nil {
		return *d.fixed
	}
	return phpxCalendarOf(d.t)
}

// instant is the moment the date names.
func (d *DateTimeImmutable) instant() time.Time {
	if d.fixed != nil {
		return time.Unix(d.fixed.unix, int64(d.fixed.nsec)).In(d.fixed.loc)
	}
	return d.t
}

// location is the zone the date is read in.
func (d *DateTimeImmutable) location() *time.Location {
	if d.fixed != nil {
		return d.fixed.loc
	}
	return d.t.Location()
}

// phpxNewDate builds a date from calendar fields, keeping the fields fixed
// when the timestamp wraps away from the day they name.
func phpxNewDate(c phpxCalendar) *DateTimeImmutable {
	t := phpxCalendarTime(c)
	actual := phpxCalendarOf(t)
	if phpxSameFields(actual, c) {
		return &DateTimeImmutable{t: t}
	}
	c.unix = t.Unix()
	return &DateTimeImmutable{t: t, fixed: &c}
}

// DateTime is php's DateTime.
type DateTime struct{ DateTimeImmutable }

// DateInterval holds the fields of an ISO 8601 duration.
type DateInterval struct {
	Y, M, D, H, I, S int
	Invert           int
	F                float64
	// Days is the total number of days of an interval diff() made, and false
	// for one built from a spec.
	Days any
}

func registerPhpxDateTime(rt *runner.Runtime) {
	zoneConstants := map[string]int64{
		"AFRICA": 1, "AMERICA": 2, "ANTARCTICA": 4, "ARCTIC": 8, "ASIA": 16,
		"ATLANTIC": 32, "AUSTRALIA": 64, "EUROPE": 128, "INDIAN": 256, "PACIFIC": 512,
		"UTC": 1024, "ALL": 2047, "ALL_WITH_BC": 4095, "PER_COUNTRY": 4096,
	}
	for name, value := range zoneConstants {
		runner.PhpxRegisterHostConst("DateTimeZone", name, value)
	}
	rt.RegisterConstructor("DateTimeZone", func(name string) (*DateTimeZone, error) {
		loc, err := phpxLocation(name)
		if err != nil {
			return nil, &phpxDateError{message: fmt.Sprintf("DateTimeZone::__construct(): Unknown or bad timezone (%s)", name), class: "DateInvalidTimeZoneException"}
		}
		return &DateTimeZone{loc: loc}, nil
	})
	rt.RegisterConstructor("DateInterval", func(spec string) (*DateInterval, error) { return phpxInterval(spec) })
	rt.RegisterConstructor("DateTimeImmutable", func(args ...any) (*DateTimeImmutable, error) {
		t, err := phpxParseDate(args, zoneOf(rt))
		if err != nil {
			return nil, &phpxDateError{message: err.Error()}
		}
		return &DateTimeImmutable{t: t}, nil
	})
	rt.RegisterConstructor("DateTime", func(args ...any) (*DateTime, error) {
		t, err := phpxParseDate(args, zoneOf(rt))
		if err != nil {
			return nil, &phpxDateError{message: err.Error()}
		}
		return &DateTime{DateTimeImmutable{t: t}}, nil
	})
}

// phpxDateError is a php date exception, by default the
// DateMalformedStringException a string php cannot read as a date raises.
type phpxDateError struct{ message, class string }

func (e *phpxDateError) Error() string { return e.message }
func (e *phpxDateError) ThrowableClass() string {
	if e.class != "" {
		return e.class
	}
	return "DateMalformedStringException"
}

// phpxWallTime builds the instant php reads for civil fields in loc. A wall
// clock inside a spring-forward gap is read with the pre-transition offset, so
// it lands after the gap; Go's time.Date picks the offset that moves it back.
func phpxWallTime(y int, mo time.Month, d, h, mi, s, ns int, loc *time.Location) time.Time {
	if loc == nil || loc == time.UTC {
		return time.Date(y, mo, d, h, mi, s, ns, loc)
	}
	wall := time.Date(y, mo, d, h, mi, s, ns, time.UTC)
	_, before := wall.Add(-26 * time.Hour).In(loc).Zone()
	_, after := wall.Add(26 * time.Hour).In(loc).Zone()
	if before == after {
		return time.Date(y, mo, d, h, mi, s, ns, loc)
	}
	smallest := before
	if after < smallest {
		smallest = after
	}
	seen := map[int]bool{}
	valid := false
	for _, off := range []int{before, after} {
		if seen[off] {
			continue
		}
		seen[off] = true
		cand := wall.Add(-time.Duration(off) * time.Second)
		if _, actual := cand.In(loc).Zone(); actual == off {
			valid = true
		}
	}
	if valid {
		return time.Date(y, mo, d, h, mi, s, ns, loc)
	}
	return wall.Add(-time.Duration(smallest) * time.Second).In(loc)
}

func phpxLocation(name string) (*time.Location, error) {
	switch strings.ToUpper(name) {
	case "UTC", "Z", "":
		return time.UTC, nil
	}
	if len(name) >= 5 && (name[0] == '+' || name[0] == '-') {
		var h, m int
		if _, err := fmt.Sscanf(strings.ReplaceAll(name[1:], ":", ""), "%02d%02d", &h, &m); err == nil {
			off := h*3600 + m*60
			if name[0] == '-' {
				off = -off
			}
			return time.FixedZone(name, off), nil
		}
	}
	return time.LoadLocation(name)
}

// phpxDateTimeZone answers the zone a constructor or factory was given: a
// DateTimeZone value, or a script subclass such as CarbonTimeZone whose host
// value is the Go DateTimeZone behind it.
func phpxDateTimeZone(v any) (*DateTimeZone, bool) {
	switch z := v.(type) {
	case *DateTimeZone:
		return z, z != nil
	case *model.Object:
		if host, ok := runner.PhpxHostValue(z); ok {
			if dz, ok := host.(*DateTimeZone); ok && dz != nil {
				return dz, true
			}
		}
	}
	return nil, false
}

func phpxParseDate(args []any, defaults ...*time.Location) (time.Time, error) {
	loc := time.UTC
	if len(defaults) > 0 {
		loc = defaults[0]
	}
	spec := "now"
	if len(args) > 0 {
		if s, ok := args[0].(string); ok && s != "" {
			spec = s
		}
	}
	if len(args) > 1 {
		if z, ok := phpxDateTimeZone(args[1]); ok {
			loc = z.loc
		}
	}
	return phpxParseSpec(spec, time.Now().In(loc), loc)
}

var phpxLayouts = []string{
	"2006-01-02T15:04:05.999999999Z07:00", "2006-01-02T15:04:05Z07:00", "2006-01-02 15:04:05.999999999", "2006-01-02 15:04:05",
	"2006-01-02T15:04:05.999999999", "2006-01-02T15:04:05", "2006-01-02 15:04", "2006-01-02", "2006/01/02", "Mon, 02 Jan 2006 15:04:05 -0700",
}

// phpxParseSpec reads the formats strtotime-style constructors are given most:
// now, today, tomorrow, @epoch, ISO dates and "+1 day" style relative offsets.
func phpxParseSpec(spec string, now time.Time, loc *time.Location) (time.Time, error) {
	if t, zone, ok := phpxStrtotime(spec, now); ok {
		if zone != nil {
			t = t.In(zone)
		}
		return t, nil
	}
	s := strings.TrimSpace(spec)
	switch strings.ToLower(s) {
	case "now", "":
		return now, nil
	case "today", "midnight":
		return time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc), nil
	case "tomorrow":
		return time.Date(now.Year(), now.Month(), now.Day()+1, 0, 0, 0, 0, loc), nil
	case "yesterday":
		return time.Date(now.Year(), now.Month(), now.Day()-1, 0, 0, 0, 0, loc), nil
	}
	if strings.HasPrefix(s, "@") {
		f, err := strconv.ParseFloat(s[1:], 64)
		if err != nil {
			return now, fmt.Errorf("Failed to parse time string (%s)", spec)
		}
		return time.Unix(int64(f), int64((f-float64(int64(f)))*1e9)).In(time.UTC), nil
	}
	for _, l := range phpxLayouts {
		if t, err := time.ParseInLocation(l, s, loc); err == nil {
			if !strings.Contains(l, "Z07") && !strings.Contains(l, "-0700") {
				if wall, werr := time.Parse(l, s); werr == nil {
					t = phpxWallTime(wall.Year(), wall.Month(), wall.Day(), wall.Hour(), wall.Minute(), wall.Second(), wall.Nanosecond(), loc)
				}
			}
			return t, nil
		}
	}
	// A year php writes may carry a sign, which Go's layouts refuse. A
	// date-only anchor at such a year is read here, into the same civil day.
	if t, ok := phpxParseCivil(s, loc); ok {
		return t, nil
	}
	// A trailing zone name or offset moves the rest into that zone.
	if fields := strings.Fields(s); len(fields) > 1 {
		last := fields[len(fields)-1]
		var zone *time.Location
		switch strings.ToUpper(last) {
		case "UTC", "GMT", "Z":
			zone = time.UTC
		default:
			if z, err := phpxLocation(last); err == nil {
				zone = z
			}
		}
		if zone != nil {
			rest := strings.Join(fields[:len(fields)-1], " ")
			if t, err := phpxParseSpec(rest, now.In(zone), zone); err == nil {
				return t, nil
			}
		}
	}
	if t, ok := phpxRelative(s, now); ok {
		return t, nil
	}
	return now, fmt.Errorf("DateTime::__construct(): Failed to parse time string (%s) at position 0 (%c): The timezone could not be found in the database", spec, s[0])
}

func phpxRelative(s string, base time.Time) (time.Time, bool) {
	fields := strings.Fields(strings.ToLower(s))
	t := base
	ok := false
	for i := 0; i+1 < len(fields); i += 2 {
		n, err := strconv.Atoi(strings.TrimPrefix(fields[i], "+"))
		if err != nil {
			return base, false
		}
		unit := strings.TrimSuffix(fields[i+1], "s")
		switch unit {
		case "sec", "second":
			t = t.Add(time.Duration(n) * time.Second)
		case "min", "minute":
			t = t.Add(time.Duration(n) * time.Minute)
		case "hour":
			t = t.Add(time.Duration(n) * time.Hour)
		case "day":
			t = t.AddDate(0, 0, n)
		case "week":
			t = t.AddDate(0, 0, 7*n)
		case "month":
			t = t.AddDate(0, n, 0)
		case "year":
			t = t.AddDate(n, 0, 0)
		default:
			return base, false
		}
		ok = true
	}
	return t, ok
}

// phpxParseCivil reads a signed year and an optional time of day, the form
// Go's layouts refuse once the year carries a sign. A zone suffix is not read
// here; the layouts and the zone split above take those.
func phpxParseCivil(s string, loc *time.Location) (time.Time, bool) {
	datePart, timePart := s, ""
	if i := strings.IndexAny(s, "T "); i > 0 {
		datePart, timePart = s[:i], strings.TrimSpace(s[i+1:])
	}
	year, rest, signed, ok := phpxSignedYear(datePart)
	if !ok {
		return time.Time{}, false
	}
	parts := strings.Split(rest, "-")
	if len(parts) != 2 {
		return time.Time{}, false
	}
	month, err := strconv.Atoi(parts[0])
	if err != nil {
		return time.Time{}, false
	}
	day, err := strconv.Atoi(parts[1])
	if err != nil {
		return time.Time{}, false
	}
	hour, minute, second, nsec := 0, 0, 0, 0
	if timePart != "" {
		var ok bool
		if hour, minute, second, nsec, ok = phpxClock(timePart); !ok {
			return time.Time{}, false
		}
	}
	// php reads a leading unsigned run of five digits as HHMM and a one-digit
	// year: a valid time leaves a second time specification when the string
	// carries a time too, and an invalid one falls back to the date reading
	// with the digit as the year (`99999-06-15` is `2009-06-15`).
	digits := datePart
	if len(digits) > 0 && (digits[0] == '-' || digits[0] == '+') {
		digits = digits[1:]
	}
	digits = digits[:strings.IndexByte(digits+"-", '-')]
	if !signed && len(digits) == 5 {
		hh, mm := int(year/1000), int(year/10%100)
		digit := int(year % 10)
		if hh < 24 && mm < 60 {
			if timePart != "" {
				return time.Time{}, false
			}
			hour, minute, second = hh, mm, 0
		}
		year = 2000 + int64(digit)
	}
	return phpxCalendarTime(phpxCalendar{
		year: year, month: month, day: day,
		hour: hour, minute: minute, second: second, nsec: nsec, loc: loc,
	}), true
}

// phpxSignedYear splits a leading signed or plain year from `-MM-DD`.
func phpxSignedYear(s string) (int64, string, bool, bool) {
	sign := 1
	signed := false
	if len(s) > 0 && (s[0] == '-' || s[0] == '+') {
		signed = true
		if s[0] == '-' {
			sign = -1
		}
		s = s[1:]
	}
	dash := strings.IndexByte(s, '-')
	if dash <= 0 {
		return 0, "", signed, false
	}
	year, err := strconv.ParseInt(s[:dash], 10, 64)
	if err != nil {
		return 0, "", signed, false
	}
	return int64(sign) * year, s[dash+1:], signed, true
}

// phpxClock reads `HH:MM[:SS[.fffffffff]]`.
func phpxClock(s string) (hour, minute, second, nsec int, ok bool) {
	dot := ""
	if i := strings.IndexByte(s, '.'); i >= 0 {
		s, dot = s[:i], s[i+1:]
	}
	parts := strings.Split(s, ":")
	if len(parts) < 2 || len(parts) > 3 {
		return 0, 0, 0, 0, false
	}
	var err error
	if hour, err = strconv.Atoi(parts[0]); err != nil {
		return 0, 0, 0, 0, false
	}
	if minute, err = strconv.Atoi(parts[1]); err != nil {
		return 0, 0, 0, 0, false
	}
	if len(parts) == 3 {
		if second, err = strconv.Atoi(parts[2]); err != nil {
			return 0, 0, 0, 0, false
		}
	}
	if dot != "" {
		frac := (dot + "00000000")[:9]
		n, err := strconv.Atoi(frac)
		if err != nil {
			return 0, 0, 0, 0, false
		}
		nsec = n
	}
	return hour, minute, second, nsec, true
}

func phpxInterval(spec string) (*DateInterval, error) {
	if !strings.HasPrefix(spec, "P") {
		return nil, fmt.Errorf("DateInterval::__construct(): Unknown or bad format (%s)", spec)
	}
	d := &DateInterval{Days: false}
	inTime, num := false, ""
	for _, r := range spec[1:] {
		switch {
		case r == 'T':
			inTime = true
		case r >= '0' && r <= '9':
			num += string(r)
		default:
			n, _ := strconv.Atoi(num)
			num = ""
			switch {
			case r == 'Y':
				d.Y = n
			case r == 'M' && !inTime:
				d.M = n
			case r == 'W':
				d.D += 7 * n
			case r == 'D':
				d.D += n
			case r == 'H':
				d.H = n
			case r == 'M':
				d.I = n
			case r == 'S':
				d.S = n
			default:
				return nil, fmt.Errorf("DateInterval::__construct(): Unknown or bad format (%s)", spec)
			}
		}
	}
	return d, nil
}

// GetName is the zone's name.
func (z *DateTimeZone) GetName() string { return z.loc.String() }

// GetOffset is the zone's offset from UTC in seconds at the given moment.
func (z *DateTimeZone) GetOffset(at *DateTimeImmutable) int64 {
	_, off := at.t.In(z.loc).Zone()
	return int64(off)
}

// GetTransitions returns the zone's offset changes from $begin to $end, php's
// DateTimeZone::getTransitions(): each entry carries ts, time, offset, isdst
// and abbr, with an entry for the state at $begin first. dragonmantank's
// cron-expression asks for a year either side of a date to find the DST change
// a scheduled hour lands in.
func (z *DateTimeZone) GetTransitions(args ...any) *model.Array {
	begin := int64(-62135596800) // 0001-01-01
	end := int64(253402300799)   // 9999-12-31
	if len(args) > 0 && args[0] != nil {
		begin = toInt(args[0])
	}
	if len(args) > 1 && args[1] != nil {
		end = toInt(args[1])
	}
	out := model.NewArray()
	if end < begin {
		return out
	}
	appendEntry := func(ts int64) {
		local := time.Unix(ts, 0).In(z.loc)
		abbr, offset := local.Zone()
		_, dst := local.Zone()
		// time.Time.Zone reports dst as the third value through ZoneBounds
		// only on some zones; IsDST is not exposed, so ask whether the zone's
		// standard offset differs from this one.
		_ = dst
		isdst := z.isDST(ts)
		entry := model.NewArray()
		entry.Set("ts", ts)
		entry.Set("time", time.Unix(ts, 0).UTC().Format("2006-01-02T15:04:05+00:00"))
		entry.Set("offset", int64(offset))
		entry.Set("isdst", isdst)
		entry.Set("abbr", abbr)
		out.Append(entry)
	}
	appendEntry(begin)
	cur := time.Unix(begin, 0).In(z.loc)
	for cur.Unix() <= end {
		_, zoneEnd := cur.ZoneBounds()
		if zoneEnd.IsZero() || zoneEnd.Unix() > end || zoneEnd.Unix() <= cur.Unix() {
			break
		}
		appendEntry(zoneEnd.Unix())
		cur = zoneEnd.In(z.loc)
	}
	return out
}

// isDST reports whether the zone at ts is in daylight saving time: its offset
// differs from the zone's standard offset, which is the larger of its January
// and July offsets in the northern or southern hemisphere.
func (z *DateTimeZone) isDST(ts int64) bool {
	_, off := time.Unix(ts, 0).In(z.loc).Zone()
	_, jan := time.Date(1970, 1, 1, 0, 0, 0, 0, z.loc).Zone()
	_, jul := time.Date(1970, 7, 1, 0, 0, 0, 0, z.loc).Zone()
	std := jan
	if jul < std {
		std = jul
	}
	return off != std
}

// Format writes the moment as php's date() does. A date Go's calendar reads
// differently from the fields php kept formats from those fields.
func (d *DateTimeImmutable) Format(layout string) string {
	if d.fixed != nil {
		return phpxFormatCalendar(*d.fixed, layout)
	}
	c := phpxCalendarOf(d.t)
	if !phpxCalendarAgrees(d.t, c) {
		return phpxFormatCalendar(c, layout)
	}
	return phpxFormat(d.t, layout)
}

// GetTimestamp is the Unix time in seconds.
func (d *DateTimeImmutable) GetTimestamp() int64 {
	if d.fixed != nil {
		return d.fixed.unix
	}
	return d.t.Unix()
}

// GetTimezone is the moment's zone.
func (d *DateTimeImmutable) GetTimezone() *DateTimeZone {
	return &DateTimeZone{loc: d.location()}
}

// GetOffset is the offset from UTC in seconds.
func (d *DateTimeImmutable) GetOffset() int64 { _, o := d.instant().Zone(); return int64(o) }

// SetTimezone moves the moment to a zone, returning a new value.
func (d *DateTimeImmutable) SetTimezone(z *DateTimeZone) *DateTimeImmutable {
	t := d.instant().In(z.loc)
	out := &DateTimeImmutable{t: t}
	c := phpxCalendarOf(t)
	if !phpxCalendarAgrees(t, c) {
		out.fixed = &c
	}
	return out
}

// SetTimestamp returns the moment at a Unix time.
func (d *DateTimeImmutable) SetTimestamp(ts int64) *DateTimeImmutable {
	t := time.Unix(ts, 0).In(d.location())
	out := &DateTimeImmutable{t: t}
	c := phpxCalendarOf(t)
	if !phpxCalendarAgrees(t, c) {
		out.fixed = &c
	}
	return out
}

// phpxSafeYear reports a year time.Date names without wrapping. php's range
// reaches far beyond it, and those dates keep their fields instead.
func phpxSafeYear(year int64) bool {
	return year >= -1000000 && year <= 1000000
}

// SetDate replaces the date.
func (d *DateTimeImmutable) SetDate(y, m, day int64) *DateTimeImmutable {
	c := d.calendar()
	if d.fixed == nil && phpxSafeYear(y) && phpxSafeYear(c.year) {
		return &DateTimeImmutable{t: time.Date(int(y), time.Month(m), int(day), d.t.Hour(), d.t.Minute(), d.t.Second(), d.t.Nanosecond(), d.t.Location())}
	}
	c.year, c.month, c.day = y, int(m), int(day)
	return phpxNewDate(c)
}

// SetTime replaces the time of day.
func (d *DateTimeImmutable) SetTime(h, i int64, rest ...int64) *DateTimeImmutable {
	var s, us int64
	if len(rest) > 0 {
		s = rest[0]
	}
	if len(rest) > 1 {
		us = rest[1]
	}
	c := d.calendar()
	if d.fixed == nil && phpxSafeYear(c.year) && phpxCalendarAgrees(d.t, c) {
		return &DateTimeImmutable{t: time.Date(d.t.Year(), d.t.Month(), d.t.Day(), int(h), int(i), int(s), int(us)*1000, d.t.Location())}
	}
	c.hour, c.minute, c.second, c.nsec = int(h), int(i), int(s), int(us)*1000
	return phpxNewDate(c)
}

// Modify applies a relative or absolute change.
func (d *DateTimeImmutable) Modify(spec string) (*DateTimeImmutable, error) {
	c := d.calendar()
	if d.fixed != nil || !phpxCalendarAgrees(d.t, c) {
		next, ok := phpxRelativeCalendar(spec, c)
		if !ok {
			return d, fmt.Errorf("DateTime::modify(): Failed to parse time string (%s)", spec)
		}
		return phpxNewDate(next), nil
	}
	t, err := phpxParseSpec(spec, d.t, d.t.Location())
	if err != nil {
		return &DateTimeImmutable{t: t}, err
	}
	out := &DateTimeImmutable{t: t}
	cal := phpxCalendarOf(t)
	if !phpxCalendarAgrees(t, cal) {
		out.fixed = &cal
	}
	return out, nil
}

func (d *DateTimeImmutable) shift(i *DateInterval, sign int) *DateTimeImmutable {
	if i.Invert == 1 {
		sign = -sign
	}
	// A date whose year Go's calendar wraps is moved on the fields php kept.
	c := d.calendar()
	if d.fixed != nil || !phpxCalendarAgrees(d.t, c) {
		days := phpxDaysFromCivil(c.year, c.month, c.day)
		months := int(c.month) + sign*i.M
		year := c.year + int64(sign*i.Y) + int64((months-1)/12)
		months = (months-1)%12 + 1
		if months <= 0 {
			months += 12
			year--
		}
		days = phpxDaysFromCivil(year, months, c.day) + int64(sign*i.D)
		sec := int64(c.hour*3600+c.minute*60+c.second) +
			int64(sign)*(int64(i.H)*3600+int64(i.I)*60+int64(i.S))
		carry := phpxFloorDiv(sec, 86400)
		days += carry
		rem := sec - carry*86400
		c.year, c.month, c.day = phpxCivilFromDays(days)
		c.hour, c.minute, c.second = int(rem/3600), int(rem/60%60), int(rem%60)
		return phpxNewDate(c)
	}
	t := d.t.AddDate(sign*i.Y, sign*i.M, sign*i.D)
	t = t.Add(time.Duration(sign) * (time.Duration(i.H)*time.Hour + time.Duration(i.I)*time.Minute + time.Duration(i.S)*time.Second))
	return &DateTimeImmutable{t: t}
}

// Add returns the moment plus an interval.
func (d *DateTimeImmutable) Add(i *DateInterval) *DateTimeImmutable { return d.shift(i, 1) }

// Sub returns the moment minus an interval.
func (d *DateTimeImmutable) Sub(i *DateInterval) *DateTimeImmutable { return d.shift(i, -1) }

// Format on a DateTime, which mutates in place for the setters below.
func (d *DateTime) Format(layout string) string { return d.DateTimeImmutable.Format(layout) }

// SetTimezone moves this DateTime to a zone and returns it.
func (d *DateTime) SetTimezone(z *DateTimeZone) *DateTime {
	d.DateTimeImmutable = *d.DateTimeImmutable.SetTimezone(z)
	return d
}

// SetTimestamp sets this DateTime to a Unix time and returns it.
func (d *DateTime) SetTimestamp(ts int64) *DateTime {
	d.DateTimeImmutable = *d.DateTimeImmutable.SetTimestamp(ts)
	return d
}

// Modify changes this DateTime and returns it.
func (d *DateTime) Modify(spec string) (*DateTime, error) {
	out, err := d.DateTimeImmutable.Modify(spec)
	d.DateTimeImmutable = *out
	return d, err
}

// Add adds an interval in place.
func (d *DateTime) Add(i *DateInterval) *DateTime {
	d.DateTimeImmutable = *d.shift(i, 1)
	return d
}

// Sub subtracts an interval in place.
func (d *DateTime) Sub(i *DateInterval) *DateTime {
	d.DateTimeImmutable = *d.shift(i, -1)
	return d
}

func phpxFormat(t time.Time, layout string) string {
	var b strings.Builder
	for i := 0; i < len(layout); i++ {
		c := layout[i]
		switch c {
		case '\\':
			if i+1 < len(layout) {
				i++
				b.WriteByte(layout[i])
			}
		case 'd':
			b.WriteString(t.Format("02"))
		case 'D':
			b.WriteString(t.Format("Mon"))
		case 'j':
			b.WriteString(strconv.Itoa(t.Day()))
		case 'l':
			b.WriteString(t.Format("Monday"))
		case 'N':
			w := int(t.Weekday())
			if w == 0 {
				w = 7
			}
			b.WriteString(strconv.Itoa(w))
		case 'w':
			b.WriteString(strconv.Itoa(int(t.Weekday())))
		case 'z':
			b.WriteString(strconv.Itoa(t.YearDay() - 1))
		case 'W':
			_, w := t.ISOWeek()
			fmt.Fprintf(&b, "%02d", w)
		case 'F':
			b.WriteString(t.Format("January"))
		case 'm':
			b.WriteString(t.Format("01"))
		case 'M':
			b.WriteString(t.Format("Jan"))
		case 'n':
			b.WriteString(strconv.Itoa(int(t.Month())))
		case 't':
			b.WriteString(strconv.Itoa(time.Date(t.Year(), t.Month()+1, 0, 0, 0, 0, 0, time.UTC).Day()))
		case 'L':
			if y := t.Year(); y%4 == 0 && (y%100 != 0 || y%400 == 0) {
				b.WriteByte('1')
			} else {
				b.WriteByte('0')
			}
		case 'o':
			y, _ := t.ISOWeek()
			b.WriteString(strconv.Itoa(y))
		case 'Y':
			year := t.Year()
			if year < 0 {
				b.WriteByte('-')
				year = -year
			}
			fmt.Fprintf(&b, "%04d", year)
		case 'y':
			b.WriteString(t.Format("06"))
		case 'a':
			b.WriteString(t.Format("pm"))
		case 'A':
			b.WriteString(t.Format("PM"))
		case 'g':
			b.WriteString(t.Format("3"))
		case 'G':
			b.WriteString(strconv.Itoa(t.Hour()))
		case 'h':
			b.WriteString(t.Format("03"))
		case 'H':
			b.WriteString(t.Format("15"))
		case 'i':
			b.WriteString(t.Format("04"))
		case 's':
			b.WriteString(t.Format("05"))
		case 'u':
			fmt.Fprintf(&b, "%06d", t.Nanosecond()/1000)
		case 'v':
			fmt.Fprintf(&b, "%03d", t.Nanosecond()/1000000)
		case 'e':
			b.WriteString(t.Location().String())
		case 'I':
			if t.IsDST() {
				b.WriteByte('1')
			} else {
				b.WriteByte('0')
			}
		case 'O':
			b.WriteString(t.Format("-0700"))
		case 'P':
			b.WriteString(t.Format("-07:00"))
		case 'p':
			if _, off := t.Zone(); off == 0 {
				b.WriteByte('Z')
			} else {
				b.WriteString(t.Format("-07:00"))
			}
		case 'T':
			b.WriteString(t.Format("MST"))
		case 'Z':
			_, off := t.Zone()
			b.WriteString(strconv.Itoa(off))
		case 'c':
			b.WriteString(t.Format("2006-01-02T15:04:05-07:00"))
		case 'r':
			b.WriteString(t.Format("Mon, 02 Jan 2006 15:04:05 -0700"))
		case 'U':
			b.WriteString(strconv.FormatInt(t.Unix(), 10))
		case 'S':
			d := t.Day()
			suf := "th"
			if d%100 < 11 || d%100 > 13 {
				switch d % 10 {
				case 1:
					suf = "st"
				case 2:
					suf = "nd"
				case 3:
					suf = "rd"
				}
			}
			b.WriteString(suf)
		default:
			b.WriteByte(c)
		}
	}
	return b.String()
}

// PhpxCompare orders two dates by the moment they name, as php's `<` and `==` do.
func (d *DateTimeImmutable) PhpxCompare(other any) (int, bool) {
	var o time.Time
	switch v := other.(type) {
	case *DateTimeImmutable:
		o = v.t
	case *DateTime:
		o = v.t
	case *model.Object:
		// A script class extending a date class (Carbon) is the date its host
		// value holds, and php orders the two by moment.
		host, ok := runner.PhpxHostValue(v)
		if !ok {
			return 0, false
		}
		return d.PhpxCompare(host)
	default:
		return 0, false
	}
	return d.t.Compare(o), true
}
