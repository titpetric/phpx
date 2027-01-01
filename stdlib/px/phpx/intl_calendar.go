//go:build phpx

package phpx

import (
	"encoding/base64"
	"strings"
)

// intl_calendar.go converts between the Gregorian calendar and the three
// non-Gregorian calendars IntlDateFormatter names by locale keyword: the
// Persian (Jalali) calendar, the tabular civil Hijri calendar and the
// tabulated Umm al-Qura Hijri calendar. The Persian leap years and the
// Umm al-Qura month lengths come from php 8.4's ICU tables.

const (
	intlCalGregorian = iota
	intlCalPersian
	intlCalIslamicCivil
	intlCalIslamicUmmAlQura
)

const (
	intlPersianMinYear = 1
	intlPersianMaxYear = 9378
	intlPersianEpoch   = int64(1948320)
	intlUmalQuraMin    = 1299
	intlUmalQuraMax    = 1601
	intlUmalQuraEpoch  = int64(2408408)
)

const intlPersianLeapsB64 = "EREhIiIiQkRERISIiIgIERERESIiIiJEREREiIiIiBAREREhIiIiQkRERISIiIgIERERESIiIiJEREREiIiIiBAREREhIiIiQkRE" +
	"RISIiIgIERERESIiIiJEREREiIiIiBAREREhIiIiQkRERISIiIgIERERESIiIiJEREREiIiIiBAREREhIiIiQkRERISIiIgIERER" +
	"ESIiIiJEREREiIiIiBAREREhIiIiQkRERISIiIgIERERESIiIiJEREREiIiIiBAREREhIiIiQkRERISIiIgIERERESIiIiJERERE" +
	"iIiIiBAREREhIiIiQkRERISIiIgIERERESIiIiJEREREiIiIiBAREREhIiIiQkRERISIiIgIERERESIiIiJEREREiIiIiBAREREh" +
	"IiIiQkRERISIiIgIERERESIiIiJEREREiIiIiBAREREhIiIiQkRERISIiIgIERERESIiIiJEREREiIiIiBAREREhIiIiQkRERISI" +
	"iIgIERERESIiIiJEREREiIiIiBAREREhIiIiQkRERISIiIgIERERESIiIiJEREREiIiIiBAREREhIiIiQkRERISIiIgIERERESIi" +
	"IiJEREREiIiIiBAREREhIiIiQkRERISIiIgIERERESIiIiJEREREiIiIiBAREREhIiIiQkRERISIiIgIERERESIiIiJEREREiIiI" +
	"iBAREREhIiIiQkRERISIiIgIERERESIiIiJEREREiIiIiBAREREhIiIiQkRERISIiIgIERERESIiIiJEREREiIiIiBAREREhIiIi" +
	"QkRERISIiIgIERERESIiIiJEREREiIiIiBAREREhIiIiQkRERISIiIgIERERESIiIiJEREREiIiIiBAREREhIiIiQkRERISIiIgI" +
	"ERERESIiIiJEREREiIiIiBAREREhIiIiQkRERISIiIgIERERESIiIiJEREREiIiIiBAREREhIiIiQkRERISIiIgIERERESIiIiJE" +
	"REREiIiIiBAREREhIiIiQkRERISIiIgIERERESIiIiJEREREiIiIiBAREREhIiIiQkRERISIiIgIERERESIiIiJEREREiIiIiBAR" +
	"EREhIiIiQkRERISIiIgIERERESIiIiJEREREiIiIiBAREREhIiIiQkRERISIiIgIERERESIiIiJEREREiIiIiBAREREhIiIiQkRE" +
	"RISIiIgIERERESIiIiJEREREiIiIiBAREREhIiIiQkRERISIiIgIERERESIiIiJEREREiIiIiBAREREhIiIiQkRERISIiIgIERER" +
	"ESIiIiJEREREiIiIiBAREREhIiIiQkRERISIiIgIERERESIiIiJEREREiIiIiBAREREhIiIiQkRERISIiIgIERERESIiIiJERERE" +
	"iIiIiBAREREhIiIiQkRERISIiIgIERERESIiIiJEREREiIiIiBAREREhIiIiQkRERISIiIgIERERESIiIiJEREREiIiIiBAREREh" +
	"IiIiQkRERISIiIgIERERESIiIiJEREREiIiIiBAREREhIiIiQkRERISIiIgIEREB"

var intlPersianLeaps = func() []byte {
	data, err := base64.StdEncoding.DecodeString(intlPersianLeapsB64)
	if err != nil {
		return nil
	}
	return data
}()

var intlUmalQuraMasks = [...]uint16{
	// years 1299..1601
	0x555, 0x555, 0x2ab, 0x937, 0x2b6, 0x576, 0x36c, 0xb55, 0xaaa, 0x956, 0x49e, 0x95d,
	0x2ba, 0x5b5, 0x3aa, 0xb4b, 0xa96, 0x52e, 0x2ad, 0x56d, 0xb5a, 0x752, 0xf25, 0xe8a,
	0xd16, 0xa56, 0xab5, 0x6b4, 0xda9, 0xb92, 0xb25, 0x64b, 0xa9b, 0x35a, 0x6d9, 0x5d4,
	0xda5, 0xd4a, 0xa95, 0x536, 0x975, 0x2f4, 0x6e9, 0x6d4, 0x6a9, 0x535, 0x25d, 0x4bd,
	0x9ba, 0x3b4, 0xb69, 0xb2a, 0xa55, 0x4ad, 0xa5d, 0x2da, 0x6d9, 0xeaa, 0xe94, 0xd2a,
	0xc56, 0x4ae, 0xa6d, 0x56a, 0xd55, 0xd4a, 0xa93, 0x52b, 0xa5b, 0x53a, 0x6b5, 0xea9,
	0xd52, 0xd29, 0xa55, 0x4ad, 0x56d, 0xaea, 0x6e4, 0xed1, 0xda2, 0xaaa, 0x95a, 0x2da,
	0x5b9, 0xbb2, 0x764, 0x6c9, 0x555, 0x2ab, 0x4db, 0xaba, 0x5b4, 0xda9, 0xd52, 0xaa5,
	0x92d, 0x26d, 0x8ed, 0x2da, 0xad5, 0xaa5, 0xa4b, 0x497, 0x937, 0x2b6, 0x975, 0xd69,
	0xd52, 0xc95, 0x92b, 0x25b, 0x4db, 0x9d5, 0x5d2, 0xda5, 0xd4a, 0xa95, 0x54d, 0xaad,
	0x3aa, 0xbd2, 0xbc4, 0xb89, 0xa95, 0x52d, 0x5ad, 0xb6a, 0x6d4, 0xdc9, 0xd92, 0xaa6,
	0x956, 0x2ae, 0x56d, 0x36a, 0xb55, 0xaaa, 0x94d, 0x49d, 0x95d, 0x2ba, 0x5b5, 0x5aa,
	0xd55, 0xa9a, 0x92e, 0x26e, 0x55d, 0xada, 0x6d4, 0x6a5, 0xb27, 0xa4d, 0x4ad, 0x56d,
	0xb5a, 0x754, 0xf49, 0xe92, 0xd26, 0xa56, 0x356, 0x6b5, 0xbaa, 0xb92, 0xb25, 0x68b,
	0xa9b, 0x55a, 0xada, 0x5b4, 0xda9, 0xb52, 0xa9a, 0x536, 0x276, 0x575, 0xaf2, 0x6d4,
	0x6a9, 0x555, 0x2ad, 0x4bd, 0x9ba, 0x574, 0xb69, 0xb52, 0xa95, 0x52d, 0xa5d, 0x4da,
	0xad9, 0x6b2, 0xe95, 0xe2a, 0xc96, 0x92e, 0xaad, 0x56a, 0xd65, 0xd4a, 0xd15, 0x62b,
	0xc5b, 0x53a, 0x6b5, 0xdb2, 0xd64, 0xd29, 0xa55, 0x4ad, 0x96d, 0xaea, 0x6e8, 0xed1,
	0xda4, 0xd4a, 0xa6a, 0x2da, 0x5b9, 0xb72, 0xb68, 0x6d1, 0x655, 0x4ab, 0x95b, 0x2ba,
	0x5b5, 0xda9, 0xd52, 0xca6, 0x94e, 0x46e, 0x95d, 0x4da, 0xad5, 0xaaa, 0xa4d, 0x49b,
	0x937, 0x4b6, 0x975, 0xd6a, 0xd52, 0xaa5, 0x94b, 0x2ab, 0x55b, 0xad9, 0x5d2, 0xdc5,
	0xd92, 0xb25, 0x555, 0xab5, 0x5b4, 0xba9, 0x7a2, 0x745, 0x593, 0xaab, 0x4d6, 0x9d6,
	0x5d2, 0xba5, 0xb4a, 0xa95, 0x4ad, 0x15d, 0x2dd, 0x9da, 0x5b4, 0x5a9, 0x52d, 0x25b,
	0x8b7, 0x176, 0x56d, 0xb6a, 0xaca, 0xa96, 0x52b, 0x15b, 0x2bb, 0x5b6, 0xdaa, 0xb94,
	0xd46, 0xa8d, 0x52d, 0xa9d, 0x55a, 0x755, 0x749, 0xf13, 0xe4a, 0xa96, 0x556, 0x6b5,
	0xbaa, 0xb94, 0x555,
}

func intlCalendarOf(locale string) (int, string) {
	base := locale
	keywords := ""
	if i := strings.IndexByte(locale, '@'); i >= 0 {
		base = locale[:i]
		keywords = locale[i+1:]
	}
	calendar := intlCalGregorian
	for _, part := range strings.Split(keywords, ";") {
		key, value, ok := strings.Cut(part, "=")
		if !ok || !strings.EqualFold(strings.TrimSpace(key), "calendar") {
			continue
		}
		switch strings.ToLower(strings.TrimSpace(value)) {
		case "persian":
			calendar = intlCalPersian
		case "islamic-civil":
			calendar = intlCalIslamicCivil
		case "islamic-umalqura":
			calendar = intlCalIslamicUmmAlQura
		case "gregorian", "gregory":
			calendar = intlCalGregorian
		}
	}
	return calendar, base
}

func intlGregorianToJDN(year, month, day int) int64 {
	a := int64((14 - month) / 12)
	y := int64(year) + 4800 - a
	m := int64(month) + 12*a - 3
	return int64(day) + (153*m+2)/5 + 365*y + y/4 - y/100 + y/400 - 32045
}

func intlJDNToGregorian(jdn int64) (int, int, int) {
	a := jdn + 32044
	b := (4*a + 3) / 146097
	c := a - (146097*b)/4
	d := (4*c + 3) / 1461
	e := c - (1461*d)/4
	m := (5*e + 2) / 153
	day := e - (153*m+2)/5 + 1
	month := m + 3 - 12*(m/10)
	year := 100*b + d - 4800 + m/10
	return int(year), int(month), int(day)
}

func intlPersianLeap(year int) bool {
	if year < intlPersianMinYear || year > intlPersianMaxYear || len(intlPersianLeaps) == 0 {
		return false
	}
	n := year - 1
	return intlPersianLeaps[n/8]&(1<<uint(n%8)) != 0
}

func intlPersianLeapsBefore(year int) int {
	count := 0
	for y := intlPersianMinYear; y <= year; y++ {
		if intlPersianLeap(y) {
			count++
		}
	}
	return count
}

func intlPersianYearStart(year int) int64 {
	return intlPersianEpoch + int64(year-1)*365 + int64(intlPersianLeapsBefore(year-1))
}

func intlPersianMonthLength(year, month int) int {
	switch {
	case month < 1 || month > 12:
		return 0
	case month <= 6:
		return 31
	case month <= 11:
		return 30
	case intlPersianLeap(year):
		return 30
	default:
		return 29
	}
}

func intlPersianFromJDN(jdn int64) (int, int, int, bool) {
	if jdn < intlPersianYearStart(intlPersianMinYear) || jdn >= intlPersianYearStart(intlPersianMaxYear)+365 {
		return 0, 0, 0, false
	}
	year := int((jdn-intlPersianEpoch)/365) + 1
	if year < intlPersianMinYear {
		year = intlPersianMinYear
	}
	if year > intlPersianMaxYear {
		year = intlPersianMaxYear
	}
	for year > intlPersianMinYear && intlPersianYearStart(year) > jdn {
		year--
	}
	for year < intlPersianMaxYear && intlPersianYearStart(year+1) <= jdn {
		year++
	}
	dayOfYear := int(jdn - intlPersianYearStart(year))
	month := 1
	for month <= 12 {
		length := intlPersianMonthLength(year, month)
		if dayOfYear < length {
			return year, month, dayOfYear + 1, true
		}
		dayOfYear -= length
		month++
	}
	return 0, 0, 0, false
}

func intlPersianToJDN(year, month, day int) (int64, bool) {
	if year < intlPersianMinYear || year > intlPersianMaxYear || month < 1 || month > 12 {
		return 0, false
	}
	if day < 1 || day > intlPersianMonthLength(year, month) {
		return 0, false
	}
	offset := day - 1
	for m := 1; m < month; m++ {
		offset += intlPersianMonthLength(year, m)
	}
	return intlPersianYearStart(year) + int64(offset), true
}

func intlIslamicCivilFromJDN(jdn int64) (int, int, int) {
	l := jdn - 1948440 + 10632
	n := (l - 1) / 10631
	l = l - 10631*n + 354
	j := ((10985-l)/5316)*((50*l)/17719) + (l/5670)*((43*l)/15238)
	l = l - ((30-j)/15)*((17719*j)/50) - (j/16)*((15238*j)/43) + 29
	month := (24 * l) / 709
	day := l - (709*month)/24
	year := 30*n + j - 30
	return int(year), int(month), int(day)
}

func intlIslamicCivilToJDN(year, month, day int) (int64, bool) {
	if year < 1 || month < 1 || month > 12 || day < 1 {
		return 0, false
	}
	if day > intlIslamicMonthLength(year, month) {
		return 0, false
	}
	return int64(day) + int64((29*(month-1) + month/2)) + int64((year-1)*354) + int64((3+11*year)/30) + 1948440 - 1, true
}

func intlIslamicCivilLeap(year int) bool {
	return (14+11*year)%30 < 11
}

func intlIslamicMonthLength(year, month int) int {
	if month%2 == 1 || month == 12 && intlIslamicCivilLeap(year) {
		return 30
	}
	return 29
}

func intlUmalQuraYearIndex(year int) (int, bool) {
	if year < intlUmalQuraMin || year > intlUmalQuraMax {
		return 0, false
	}
	return year - intlUmalQuraMin, true
}

func intlUmalQuraMonthLength(year, month int) int {
	index, ok := intlUmalQuraYearIndex(year)
	if !ok || month < 1 || month > 12 || index >= len(intlUmalQuraMasks) {
		return 0
	}
	if intlUmalQuraMasks[index]&(1<<uint(month-1)) != 0 {
		return 30
	}
	return 29
}

func intlUmalQuraYearStart(year int) int64 {
	start := intlUmalQuraEpoch
	for y := intlUmalQuraMin; y < year; y++ {
		for m := 1; m <= 12; m++ {
			start += int64(intlUmalQuraMonthLength(y, m))
		}
	}
	return start
}

func intlUmalQuraFromJDN(jdn int64) (int, int, int) {
	if jdn < intlUmalQuraEpoch || jdn >= intlUmalQuraYearStart(intlUmalQuraMax+1) {
		return intlIslamicCivilFromJDN(jdn)
	}
	year := intlUmalQuraMin
	for year < intlUmalQuraMax {
		next := intlUmalQuraYearStart(year + 1)
		if jdn < next {
			break
		}
		year++
	}
	dayOfYear := int(jdn - intlUmalQuraYearStart(year))
	for month := 1; month <= 12; month++ {
		length := intlUmalQuraMonthLength(year, month)
		if dayOfYear < length {
			return year, month, dayOfYear + 1
		}
		dayOfYear -= length
	}
	return year, 12, 29
}

func intlUmalQuraToJDN(year, month, day int) (int64, bool) {
	if _, ok := intlUmalQuraYearIndex(year); !ok {
		return intlIslamicCivilToJDN(year, month, day)
	}
	if month < 1 || month > 12 {
		return 0, false
	}
	length := intlUmalQuraMonthLength(year, month)
	if length == 0 || day < 1 || day > length {
		return 0, false
	}
	offset := day - 1
	for m := 1; m < month; m++ {
		offset += intlUmalQuraMonthLength(year, m)
	}
	return intlUmalQuraYearStart(year) + int64(offset), true
}

func intlCalendarFromGregorian(calendar, year, month, day int) (int, int, int, bool) {
	jdn := intlGregorianToJDN(year, month, day)
	switch calendar {
	case intlCalPersian:
		return intlPersianFromJDN(jdn)
	case intlCalIslamicCivil:
		y, m, d := intlIslamicCivilFromJDN(jdn)
		return y, m, d, true
	case intlCalIslamicUmmAlQura:
		y, m, d := intlUmalQuraFromJDN(jdn)
		return y, m, d, true
	}
	return year, month, day, true
}

func intlCalendarToGregorian(calendar, year, month, day int) (int, int, int, bool) {
	var jdn int64
	var ok bool
	switch calendar {
	case intlCalPersian:
		jdn, ok = intlPersianToJDN(year, month, day)
	case intlCalIslamicCivil:
		jdn, ok = intlIslamicCivilToJDN(year, month, day)
	case intlCalIslamicUmmAlQura:
		jdn, ok = intlUmalQuraToJDN(year, month, day)
	default:
		if month < 1 || month > 12 || day < 1 || day > 31 {
			return 0, 0, 0, false
		}
		jdn = intlGregorianToJDN(year, month, day)
		ok = true
	}
	if !ok {
		return 0, 0, 0, false
	}
	y, m, d := intlJDNToGregorian(jdn)
	return y, m, d, true
}
