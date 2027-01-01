//go:build phpx

package phpx

import (
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/titpetric/phpx/internal/phpval"
	"github.com/titpetric/phpx/model"
	"github.com/titpetric/phpx/runner"
)

// intl_date.go binds php's IntlDateFormatter: the four date and time widths,
// a custom ICU pattern, the time zone argument and parse(). Month and weekday
// names are carried for the languages the consumer apps render; a language
// the table does not carry formats in English.

// IntlDateFormatter is php's locale-aware date formatter handle.
type IntlDateFormatter struct {
	rt       *runner.Runtime
	locale   string
	dateType int64
	timeType int64
	loc      *time.Location
	pattern  string
	calendar int
	lenient  bool
}

func init() {
	runner.RegisterArea(`Runtime\PX\Intl\Date`, registerPhpxIntlDate)
}

const (
	idfFull    = 0
	idfLong    = 1
	idfMedium  = 2
	idfShort   = 3
	idfNone    = -1
	idfPattern = -2
)

var intlDateFormatterConsts = map[string]int64{
	"FULL": idfFull, "LONG": idfLong, "MEDIUM": idfMedium, "SHORT": idfShort,
	"NONE": idfNone, "PATTERN": idfPattern,
	"RELATIVE_FULL": 128, "RELATIVE_LONG": 129, "RELATIVE_MEDIUM": 130,
	"RELATIVE_SHORT": 131, "GREGORIAN": 1, "TRADITIONAL": 0,
}

func registerPhpxIntlDate(rt *runner.Runtime) {
	for name, value := range intlDateFormatterConsts {
		runner.PhpxRegisterHostConst("IntlDateFormatter", name, value)
	}
	constructor := func(args ...any) *IntlDateFormatter {
		return intlDateOpen(rt, args)
	}
	rt.RegisterConstructor("IntlDateFormatter", constructor)
	rt.RegisterFunc("datefmt_create", constructor)
	rt.RegisterFunc("datefmt_format", func(d *IntlDateFormatter, value any) any {
		return d.Format(value)
	})
	rt.RegisterFunc("datefmt_parse", func(d *IntlDateFormatter, value string, rest ...func(any)) any {
		return d.Parse(value, rest...)
	})
	rt.RegisterFunc("datefmt_set_lenient", func(d *IntlDateFormatter, lenient bool) bool {
		return d.SetLenient(lenient)
	})
	rt.RegisterFunc("datefmt_is_lenient", func(d *IntlDateFormatter) bool {
		return d.IsLenient()
	})
	rt.RegisterFunc("datefmt_set_pattern", func(d *IntlDateFormatter, pattern string) bool {
		return d.SetPattern(pattern)
	})
	rt.RegisterFunc("datefmt_get_pattern", func(d *IntlDateFormatter) string { return d.GetPattern() })
	rt.RegisterFunc("datefmt_get_locale", func(d *IntlDateFormatter, rest ...any) string { return d.locale })
	rt.RegisterFunc("datefmt_get_error_code", func(d *IntlDateFormatter) int64 { return 0 })
	rt.RegisterFunc("datefmt_get_error_message", func(d *IntlDateFormatter) string { return "U_ZERO_ERROR" })
	rt.RegisterFunc("IntlDateFormatter::create", func(locale string, dateType, timeType int64, rest ...any) *IntlDateFormatter {
		args := []any{locale, dateType, timeType}
		args = append(args, rest...)
		return intlDateOpen(rt, args)
	})
}

func intlDateOpen(rt *runner.Runtime, args []any) *IntlDateFormatter {
	d := &IntlDateFormatter{
		rt:      rt,
		locale:  intlStateOf(rt).defaultLocale(),
		loc:     zoneOf(rt),
		lenient: true,
	}
	for i, arg := range args {
		switch i {
		case 0:
			if name, ok := arg.(string); ok && name != "" {
				d.calendar, name = intlCalendarOf(name)
				d.locale = intlCanonical(name)
			}
		case 1:
			d.dateType = phpval.Int(arg)
		case 2:
			d.timeType = phpval.Int(arg)
		case 3:
			switch zone := arg.(type) {
			case string:
				if loc, err := phpxLocation(zone); err == nil {
					d.loc = loc
				}
			case *intlTimeZone:
				if loc, err := phpxLocation(zone.id); err == nil {
					d.loc = loc
				}
			}
		case 5:
			if text, ok := arg.(string); ok {
				d.pattern = text
			}
		}
	}
	return d
}

// Format answers IntlDateFormatter::format().
func (d *IntlDateFormatter) Format(value any) any {
	timestamp, ok := intlTimestamp(value, d.loc)
	if !ok {
		return false
	}
	when := time.Unix(timestamp, 0).In(d.loc)
	if d.calendar != intlCalGregorian {
		year, month, day, conv := intlCalendarFromGregorian(d.calendar, when.Year(), int(when.Month()), when.Day())
		if !conv {
			return false
		}
		when = time.Date(year, time.Month(month), day, when.Hour(), when.Minute(), when.Second(), when.Nanosecond(), d.loc)
	}
	return intlFormatPattern(d.GetPattern(), when, d.loc, intlDateLanguage(d.locale))
}

// Parse answers IntlDateFormatter::parse().
func (d *IntlDateFormatter) Parse(value string, position ...func(any)) any {
	when, ok := intlParsePattern(d.GetPattern(), value, d.loc)
	if !ok {
		return false
	}
	if d.calendar != intlCalGregorian {
		year, month, day, conv := intlCalendarToGregorian(d.calendar, when.Year(), int(when.Month()), when.Day())
		if !conv {
			return false
		}
		when = time.Date(year, time.Month(month), day, 0, 0, 0, 0, d.loc)
	}
	if len(position) > 0 && position[0] != nil {
		position[0](int64(len(value)))
	}
	return when.Unix()
}

// SetLenient answers IntlDateFormatter::setLenient().
func (d *IntlDateFormatter) SetLenient(lenient bool) bool {
	d.lenient = lenient
	return true
}

// IsLenient answers IntlDateFormatter::isLenient().
func (d *IntlDateFormatter) IsLenient() bool { return d.lenient }

// SetPattern answers IntlDateFormatter::setPattern().
func (d *IntlDateFormatter) SetPattern(pattern string) bool {
	d.pattern = pattern
	return true
}

// GetPattern answers IntlDateFormatter::getPattern(), the ICU pattern the
// widths resolve to.
func (d *IntlDateFormatter) GetPattern() string {
	if d.pattern != "" {
		return d.pattern
	}
	lang := intlDateLanguage(d.locale)
	date := ""
	clock := ""
	if d.dateType != idfNone && d.dateType != idfPattern {
		date = intlDatePattern(lang, d.dateType)
	}
	if d.timeType != idfNone && d.timeType != idfPattern {
		clock = intlTimePattern(lang, intlDateClock(d.locale), d.timeType)
	}
	pattern := date
	if date != "" && clock != "" {
		pattern += intlDateJoin(lang, d.dateType, d.timeType)
	}
	return pattern + clock
}

// SetTimeZone answers IntlDateFormatter::setTimeZone().
func (d *IntlDateFormatter) SetTimeZone(zone any) bool {
	switch z := zone.(type) {
	case string:
		if loc, err := phpxLocation(z); err == nil {
			d.loc = loc
			return true
		}
	case *intlTimeZone:
		if loc, err := phpxLocation(z.id); err == nil {
			d.loc = loc
			return true
		}
	}
	return false
}

// GetTimeZone answers IntlDateFormatter::getTimeZone().
func (d *IntlDateFormatter) GetTimeZone() *intlTimeZone {
	return &intlTimeZone{rt: d.rt, id: d.loc.String()}
}

// GetLocale answers IntlDateFormatter::getLocale().
func (d *IntlDateFormatter) GetLocale(rest ...any) string { return d.locale }

// GetErrorCode answers IntlDateFormatter::getErrorCode().
func (d *IntlDateFormatter) GetErrorCode() int64 { return 0 }

// GetErrorMessage answers IntlDateFormatter::getErrorMessage().
func (d *IntlDateFormatter) GetErrorMessage() string { return "U_ZERO_ERROR" }

func intlTimestamp(value any, loc *time.Location) (int64, bool) {
	switch v := value.(type) {
	case int:
		return int64(v), true
	case int64:
		return v, true
	case float64:
		return int64(v), true
	case *DateTimeImmutable:
		return v.GetTimestamp(), true
	case *DateTime:
		return v.GetTimestamp(), true
	case *model.Object:
		if host, ok := runner.PhpxHostValue(v); ok {
			return intlTimestamp(host, loc)
		}
	}
	return 0, false
}

func intlDateLanguage(locale string) string {
	lang, _, _, _ := intlLocaleParts(locale)
	if _, ok := intlDateNameTables[lang]; ok {
		return lang
	}
	return "en"
}

func intlDateClock(locale string) string {
	lang, _, region, _ := intlLocaleParts(locale)
	switch {
	case lang == "en" && region != "GB" && region != "AU" && region != "IN" && region != "IE":
		return "12"
	case lang == "ja" || lang == "zh" || lang == "ko":
		return "12"
	}
	return "24"
}

// intlDateNames carries the month and weekday names of a language: the full
// name, the form a three-letter month field prints, and the two case forms.
type intlDateNames struct {
	months   [12]string
	monthsAb [12]string
	weekdays [7]string
	weekAb   [7]string
	am, pm   string
}

var intlDateNameTables = map[string]intlDateNames{
	"en": {
		months: [12]string{"January", "February", "March", "April", "May", "June",
			"July", "August", "September", "October", "November", "December"},
		monthsAb: [12]string{"Jan", "Feb", "Mar", "Apr", "May", "Jun",
			"Jul", "Aug", "Sep", "Oct", "Nov", "Dec"},
		weekdays: [7]string{"Sunday", "Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday"},
		weekAb:   [7]string{"Sun", "Mon", "Tue", "Wed", "Thu", "Fri", "Sat"},
		am:       "AM", pm: "PM",
	},
	"de": {
		months: [12]string{"Januar", "Februar", "März", "April", "Mai", "Juni",
			"Juli", "August", "September", "Oktober", "November", "Dezember"},
		monthsAb: [12]string{"Jan", "Feb", "März", "Apr", "Mai", "Juni",
			"Juli", "Aug", "Sept", "Okt", "Nov", "Dez"},
		weekdays: [7]string{"Sonntag", "Montag", "Dienstag", "Mittwoch", "Donnerstag", "Freitag", "Samstag"},
		weekAb:   [7]string{"So", "Mo", "Di", "Mi", "Do", "Fr", "Sa"},
		am:       "vorm.", pm: "nachm.",
	},
	"fr": {
		months: [12]string{"janvier", "février", "mars", "avril", "mai", "juin",
			"juillet", "août", "septembre", "octobre", "novembre", "décembre"},
		monthsAb: [12]string{"janv.", "févr.", "mars", "avr.", "mai", "juin",
			"juil.", "août", "sept.", "oct.", "nov.", "déc."},
		weekdays: [7]string{"dimanche", "lundi", "mardi", "mercredi", "jeudi", "vendredi", "samedi"},
		weekAb:   [7]string{"dim.", "lun.", "mar.", "mer.", "jeu.", "ven.", "sam."},
		am:       "AM", pm: "PM",
	},
	"es": {
		months: [12]string{"enero", "febrero", "marzo", "abril", "mayo", "junio",
			"julio", "agosto", "septiembre", "octubre", "noviembre", "diciembre"},
		monthsAb: [12]string{"ene", "feb", "mar", "abr", "may", "jun",
			"jul", "ago", "sept", "oct", "nov", "dic"},
		weekdays: [7]string{"domingo", "lunes", "martes", "miércoles", "jueves", "viernes", "sábado"},
		weekAb:   [7]string{"dom", "lun", "mar", "mié", "jue", "vie", "sáb"},
		am:       "a. m.", pm: "p. m.",
	},
	"it": {
		months: [12]string{"gennaio", "febbraio", "marzo", "aprile", "maggio", "giugno",
			"luglio", "agosto", "settembre", "ottobre", "novembre", "dicembre"},
		monthsAb: [12]string{"gen", "feb", "mar", "apr", "mag", "giu",
			"lug", "ago", "set", "ott", "nov", "dic"},
		weekdays: [7]string{"domenica", "lunedì", "martedì", "mercoledì", "giovedì", "venerdì", "sabato"},
		weekAb:   [7]string{"dom", "lun", "mar", "mer", "gio", "ven", "sab"},
		am:       "AM", pm: "PM",
	},
	"pt": {
		months: [12]string{"janeiro", "fevereiro", "março", "abril", "maio", "junho",
			"julho", "agosto", "setembro", "outubro", "novembro", "dezembro"},
		monthsAb: [12]string{"jan", "fev", "mar", "abr", "mai", "jun",
			"jul", "ago", "set", "out", "nov", "dez"},
		weekdays: [7]string{"domingo", "segunda-feira", "terça-feira", "quarta-feira", "quinta-feira", "sexta-feira", "sábado"},
		weekAb:   [7]string{"dom", "seg", "ter", "qua", "qui", "sex", "sáb"},
		am:       "AM", pm: "PM",
	},
	"nl": {
		months: [12]string{"januari", "februari", "maart", "april", "mei", "juni",
			"juli", "augustus", "september", "oktober", "november", "december"},
		monthsAb: [12]string{"jan", "feb", "mrt", "apr", "mei", "jun",
			"jul", "aug", "sep", "okt", "nov", "dec"},
		weekdays: [7]string{"zondag", "maandag", "dinsdag", "woensdag", "donderdag", "vrijdag", "zaterdag"},
		weekAb:   [7]string{"zo", "ma", "di", "wo", "do", "vr", "za"},
		am:       "a.m.", pm: "p.m.",
	},
}

func intlDateNamesOf(lang string) intlDateNames {
	if names, ok := intlDateNameTables[lang]; ok {
		return names
	}
	return intlDateNameTables["en"]
}

func intlDatePattern(lang string, width int64) string {
	switch lang {
	case "de":
		switch width {
		case idfFull:
			return "EEEE, d. MMMM y"
		case idfLong:
			return "d. MMMM y"
		case idfMedium:
			return "dd.MM.y"
		case idfShort:
			return "dd.MM.yy"
		}
	case "fr":
		switch width {
		case idfFull:
			return "EEEE d MMMM y"
		case idfLong:
			return "d MMMM y"
		case idfMedium:
			return "d MMM y"
		case idfShort:
			return "dd/MM/y"
		}
	case "es":
		switch width {
		case idfFull:
			return "EEEE, d 'de' MMMM 'de' y"
		case idfLong:
			return "d 'de' MMMM 'de' y"
		case idfMedium:
			return "d MMM y"
		case idfShort:
			return "d/M/yy"
		}
	case "it":
		switch width {
		case idfFull:
			return "EEEE d MMMM y"
		case idfLong:
			return "d MMMM y"
		case idfMedium:
			return "d MMM y"
		case idfShort:
			return "dd/MM/yy"
		}
	case "pt":
		switch width {
		case idfFull:
			return "EEEE, d 'de' MMMM 'de' y"
		case idfLong:
			return "d 'de' MMMM 'de' y"
		case idfMedium:
			return "dd/MM/y"
		case idfShort:
			return "dd/MM/yy"
		}
	case "nl":
		switch width {
		case idfFull:
			return "EEEE d MMMM y"
		case idfLong:
			return "d MMMM y"
		case idfMedium:
			return "d MMM y"
		case idfShort:
			return "dd-MM-yy"
		}
	}
	switch width {
	case idfFull:
		return "EEEE, MMMM d, y"
	case idfLong:
		return "MMMM d, y"
	case idfMedium:
		return "MMM d, y"
	case idfShort:
		return "M/d/yy"
	}
	return ""
}

func intlDateJoin(lang string, dateType, timeType int64) string {
	word := ", "
	switch lang {
	case "en":
		word = " 'at' "
	case "de":
		word = " 'um' "
	case "fr":
		word = " 'à' "
	}
	if dateType == idfFull || dateType == idfLong {
		return word
	}
	if lang == "fr" && dateType == idfShort && timeType == idfShort {
		return " "
	}
	return ", "
}

func intlTimePattern(lang, clock string, width int64) string {
	if clock == "12" {
		switch width {
		case idfFull:
			return "h:mm:ss\u202fa zzzz"
		case idfLong:
			return "h:mm:ss\u202fa z"
		case idfMedium:
			return "h:mm:ss\u202fa"
		case idfShort:
			return "h:mm\u202fa"
		}
		return ""
	}
	switch width {
	case idfFull:
		return "HH:mm:ss zzzz"
	case idfLong:
		return "HH:mm:ss z"
	case idfMedium:
		return "HH:mm:ss"
	case idfShort:
		return "HH:mm"
	}
	return ""
}

func intlFormatPattern(pattern string, when time.Time, loc *time.Location, lang string) string {
	names := intlDateNamesOf(lang)
	var b strings.Builder
	for i := 0; i < len(pattern); {
		c := pattern[i]
		if c == '\'' {
			if i+1 < len(pattern) && pattern[i+1] == '\'' {
				b.WriteByte('\'')
				i += 2
				continue
			}
			j := i + 1
			for j < len(pattern) {
				if pattern[j] == '\'' {
					if j+1 < len(pattern) && pattern[j+1] == '\'' {
						b.WriteString(pattern[i+1 : j+1])
						j += 2
						continue
					}
					break
				}
				j++
			}
			if j < len(pattern) {
				b.WriteString(pattern[i+1 : j])
				i = j + 1
			} else {
				b.WriteString(pattern[i+1:])
				i = len(pattern)
			}
			continue
		}
		if !intlPatternLetter(c) {
			b.WriteByte(c)
			i++
			continue
		}
		j := i
		for j < len(pattern) && pattern[j] == c {
			j++
		}
		b.WriteString(intlFormatField(pattern[i:j], when, loc, lang, names))
		i = j
	}
	return b.String()
}

func intlPatternLetter(c byte) bool {
	return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
}

func intlFormatField(field string, when time.Time, loc *time.Location, lang string, names intlDateNames) string {
	width := len(field)
	pad := func(n, digits int) string {
		text := strconv.Itoa(n)
		for len(text) < digits {
			text = "0" + text
		}
		return text
	}
	switch field[0] {
	case 'y':
		if width == 2 {
			return pad(when.Year()%100, 2)
		}
		if width == 1 {
			return strconv.Itoa(when.Year())
		}
		year := strconv.Itoa(when.Year())
		for len(year) < width {
			year = "0" + year
		}
		return year
	case 'M', 'L':
		month := int(when.Month())
		switch {
		case width >= 4:
			return names.months[month-1]
		case width == 3:
			return names.monthsAb[month-1]
		case width == 5:
			return names.months[month-1][:1]
		}
		return pad(month, width)
	case 'd':
		return pad(when.Day(), width)
	case 'E':
		switch {
		case width >= 4:
			return names.weekdays[int(when.Weekday())]
		case width == 5:
			return names.weekdays[int(when.Weekday())][:1]
		}
		return names.weekAb[int(when.Weekday())]
	case 'H':
		return pad(when.Hour(), width)
	case 'h':
		hour := when.Hour() % 12
		if hour == 0 {
			hour = 12
		}
		return pad(hour, width)
	case 'K':
		return pad(when.Hour()%12, width)
	case 'k':
		hour := when.Hour()
		if hour == 0 {
			hour = 24
		}
		return pad(hour, width)
	case 'm':
		return pad(when.Minute(), width)
	case 's':
		return pad(when.Second(), width)
	case 'S':
		fraction := strconv.Itoa(when.Nanosecond())
		for len(fraction) < 9 {
			fraction = "0" + fraction
		}
		if width > 9 {
			width = 9
		}
		return fraction[:width]
	case 'a':
		if when.Hour() < 12 {
			return names.am
		}
		return names.pm
	case 'z':
		if width >= 4 {
			return intlZoneName(when, loc, lang)
		}
		name, _ := when.Zone()
		return name
	case 'Z':
		if width >= 4 {
			return "GMT" + intlZoneOffset(when)
		}
		return intlZoneOffset(when)
	case 'X':
		offset := intlZoneOffset(when)
		if offset == "+0000" {
			if width >= 2 {
				return "Z"
			}
			return "Z"
		}
		if width == 1 {
			return offset[:3]
		}
		return offset[:3] + ":" + offset[3:]
	case 'G':
		return "AD"
	case 'Q', 'q':
		quarter := (int(when.Month())-1)/3 + 1
		return pad(quarter, width)
	case 'D':
		return pad(when.YearDay(), width)
	case 'w':
		_, week := when.ISOWeek()
		return pad(week, width)
	}
	return ""
}

func intlZoneOffset(when time.Time) string {
	_, offset := when.Zone()
	sign := "+"
	if offset < 0 {
		sign = "-"
		offset = -offset
	}
	hours := offset / 3600
	minutes := (offset % 3600) / 60
	return sign + pad2(hours) + pad2(minutes)
}

func pad2(n int) string {
	if n < 10 {
		return "0" + strconv.Itoa(n)
	}
	return strconv.Itoa(n)
}

func intlZoneName(when time.Time, loc *time.Location, lang string) string {
	name := loc.String()
	_, offset := when.Zone()
	if name != "UTC" && name != "Etc/UTC" && offset != 0 {
		return name
	}
	switch lang {
	case "de":
		return "Koordinierte Weltzeit"
	case "fr":
		return "temps universel coordonné"
	}
	return "Coordinated Universal Time"
}

func intlParsePattern(pattern, value string, loc *time.Location) (time.Time, bool) {
	expression, fields := intlPatternRegex(pattern)
	re, err := regexp.Compile(expression)
	if err != nil {
		return time.Time{}, false
	}
	match := re.FindStringSubmatch(strings.TrimSpace(value))
	if match == nil {
		return time.Time{}, false
	}
	parts := map[string]string{}
	for i, field := range fields {
		if i+1 < len(match) {
			parts[field] = match[i+1]
		}
	}
	year, month, day := 1970, 1, 1
	hour, minute, second := 0, 0, 0
	if text, ok := parts["y"]; ok {
		year, _ = strconv.Atoi(text)
		if len(text) == 2 {
			year += 2000
		}
	}
	if text, ok := parts["M"]; ok {
		if n, err := strconv.Atoi(text); err == nil {
			month = n
		} else {
			month = intlMonthIndex(text)
		}
	}
	if text, ok := parts["L"]; ok && month == 1 {
		if n, err := strconv.Atoi(text); err == nil {
			month = n
		} else {
			month = intlMonthIndex(text)
		}
	}
	if text, ok := parts["d"]; ok {
		day, _ = strconv.Atoi(text)
	}
	if text, ok := parts["H"]; ok {
		hour, _ = strconv.Atoi(text)
	}
	if text, ok := parts["h"]; ok {
		hour, _ = strconv.Atoi(text)
		if hour == 12 {
			hour = 0
		}
	}
	if text, ok := parts["m"]; ok {
		minute, _ = strconv.Atoi(text)
	}
	if text, ok := parts["s"]; ok {
		second, _ = strconv.Atoi(text)
	}
	if parts["a"] == "PM" && hour < 12 {
		hour += 12
	}
	if month < 1 || month > 12 || day < 1 || day > 31 {
		return time.Time{}, false
	}
	return time.Date(year, time.Month(month), day, hour, minute, second, 0, loc), true
}

func intlMonthIndex(name string) int {
	lower := strings.ToLower(strings.TrimSuffix(name, "."))
	for _, names := range intlDateNameTables {
		for i, month := range names.months {
			if strings.EqualFold(month, name) || strings.EqualFold(strings.TrimSuffix(month, "."), lower) {
				return i + 1
			}
		}
		for i, month := range names.monthsAb {
			if strings.EqualFold(strings.TrimSuffix(month, "."), lower) {
				return i + 1
			}
		}
	}
	return 1
}

func intlPatternRegex(pattern string) (string, []string) {
	var b strings.Builder
	var fields []string
	b.WriteString("^")
	for i := 0; i < len(pattern); {
		c := pattern[i]
		if c == '\'' {
			j := i + 1
			for j < len(pattern) && pattern[j] != '\'' {
				j++
			}
			b.WriteString(regexp.QuoteMeta(pattern[i+1 : j]))
			if j < len(pattern) {
				i = j + 1
			} else {
				i = len(pattern)
			}
			continue
		}
		if !intlPatternLetter(c) {
			b.WriteString(regexp.QuoteMeta(string(c)))
			i++
			continue
		}
		j := i
		for j < len(pattern) && pattern[j] == c {
			j++
		}
		width := j - i
		switch c {
		case 'y':
			b.WriteString(`(\d{1,4})`)
		case 'M', 'L':
			if width >= 3 {
				b.WriteString(`([[:alpha:]\.]+)`)
			} else {
				b.WriteString(`(\d{1,2})`)
			}
		case 'd':
			b.WriteString(`(\d{1,2})`)
		case 'H', 'h', 'K', 'k':
			b.WriteString(`(\d{1,2})`)
		case 'm', 's':
			b.WriteString(`(\d{1,2})`)
		case 'a':
			b.WriteString(`([[:alpha:]\. ]+)`)
		case 'z', 'Z':
			b.WriteString(`([[:alpha:]+\-:0-9/ ]*)`)
		case 'E':
			b.WriteString(`[[:alpha:]\.]+`)
			i = j
			continue
		default:
			b.WriteString(`[[:alpha:]]*`)
			i = j
			continue
		}
		fields = append(fields, string(c))
		i = j
	}
	b.WriteString("$")
	return b.String(), fields
}
