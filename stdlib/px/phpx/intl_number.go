//go:build phpx

package phpx

import (
	"math"
	"strconv"
	"strings"

	"github.com/titpetric/phpx/internal/phpval"
	"github.com/titpetric/phpx/runner"
)

// intl_number.go binds php's NumberFormatter: the numeric styles, the
// attributes and symbols Laravel's Number facade and moneyphp set, and
// parse(). The locale data is the sub-set of CLDR the consumer apps use;
// an unknown locale formats as en_US. Rounding reads the shortest decimal
// spelling of a double and rounds that half-even, which is what ICU does:
// 2.675 to two places is 2.68, where rounding the binary value gives 2.67.

// NumberFormatter is php's numeric formatter handle.
type NumberFormatter struct {
	rt        *runner.Runtime
	locale    string
	style     int64
	pattern   string
	attrs     map[int64]int64
	symbols   map[int64]string
	textAttrs map[int64]string
}

func init() {
	runner.RegisterArea(`Runtime\PX\Intl\Number`, registerPhpxNumber)
}

// NumberFormatter attribute and style ids, as php numbers them.
const (
	nfPatternDecimal   = 0
	nfDecimal          = 1
	nfCurrency         = 2
	nfPercent          = 3
	nfScientific       = 4
	nfSpellout         = 5
	nfOrdinal          = 6
	nfDuration         = 7
	nfCurrencyAccount  = 12
	nfGroupingUsed     = 1
	nfMaxIntegerDigits = 3
	nfMinIntegerDigits = 4
	nfMaxFraction      = 6
	nfMinFraction      = 7
	nfFractionDigits   = 8
	nfMultiplier       = 9
	nfGroupingSize     = 10
	nfRoundingMode     = 11
	nfFormatWidth      = 13
	nfSignificantUsed  = 16
	nfMinSignificant   = 17
	nfMaxSignificant   = 18
	nfLenientParse     = 19
	nfDecimalSeparator = 0
	nfGroupSeparator   = 1
	nfPercentSymbol    = 3
	nfMinusSymbol      = 6
	nfPlusSymbol       = 7
	nfCurrencySymbol   = 8
	nfIntlCurrency     = 9
	nfMonetarySep      = 10
	nfNaN              = 15
	nfInfinity         = 14
	nfRoundHalfEven    = 4
	nfRoundHalfUp      = 6
	nfRoundHalfDown    = 5
	nfRoundUp          = 3
	nfRoundDown        = 2
	nfRoundCeiling     = 0
	nfRoundFloor       = 1
)

var numberFormatterConsts = map[string]int64{
	"PATTERN_DECIMAL": nfPatternDecimal, "DECIMAL": nfDecimal, "CURRENCY": nfCurrency,
	"PERCENT": nfPercent, "SCIENTIFIC": nfScientific, "SPELLOUT": nfSpellout,
	"ORDINAL": nfOrdinal, "DURATION": nfDuration, "PATTERN_RULEBASED": 9,
	"IGNORE": 0, "CURRENCY_ACCOUNTING": nfCurrencyAccount, "DEFAULT_STYLE": nfDecimal,
	"ROUND_CEILING": 0, "ROUND_FLOOR": 1, "ROUND_DOWN": 2, "ROUND_UP": 3,
	"ROUND_TOWARD_ZERO": 2, "ROUND_AWAY_FROM_ZERO": 3, "ROUND_HALFEVEN": 4,
	"ROUND_HALFODD": 8, "ROUND_HALFDOWN": 5, "ROUND_HALFUP": 6,
	"PAD_BEFORE_PREFIX": 0, "PAD_AFTER_PREFIX": 1, "PAD_BEFORE_SUFFIX": 2,
	"PAD_AFTER_SUFFIX": 3, "PARSE_INT_ONLY": 0, "GROUPING_USED": nfGroupingUsed,
	"DECIMAL_ALWAYS_SHOWN": 2, "MAX_INTEGER_DIGITS": nfMaxIntegerDigits,
	"MIN_INTEGER_DIGITS": nfMinIntegerDigits, "INTEGER_DIGITS": 5,
	"MAX_FRACTION_DIGITS": nfMaxFraction, "MIN_FRACTION_DIGITS": nfMinFraction,
	"FRACTION_DIGITS": nfFractionDigits, "MULTIPLIER": nfMultiplier,
	"GROUPING_SIZE": nfGroupingSize, "ROUNDING_MODE": nfRoundingMode,
	"ROUNDING_INCREMENT": 12, "FORMAT_WIDTH": nfFormatWidth,
	"PADDING_POSITION": 14, "SECONDARY_GROUPING_SIZE": 15,
	"SIGNIFICANT_DIGITS_USED": nfSignificantUsed, "MIN_SIGNIFICANT_DIGITS": nfMinSignificant,
	"MAX_SIGNIFICANT_DIGITS": nfMaxSignificant, "LENIENT_PARSE": nfLenientParse,
	"POSITIVE_PREFIX": 0, "POSITIVE_SUFFIX": 1, "NEGATIVE_PREFIX": 2,
	"NEGATIVE_SUFFIX": 3, "PADDING_CHARACTER": 4, "CURRENCY_CODE": 5,
	"DEFAULT_RULESET": 6, "PUBLIC_RULESETS": 7,
	"DECIMAL_SEPARATOR_SYMBOL": nfDecimalSeparator, "GROUPING_SEPARATOR_SYMBOL": nfGroupSeparator,
	"PATTERN_SEPARATOR_SYMBOL": 2, "PERCENT_SYMBOL": nfPercentSymbol,
	"ZERO_DIGIT_SYMBOL": 4, "DIGIT_SYMBOL": 5, "MINUS_SIGN_SYMBOL": nfMinusSymbol,
	"PLUS_SIGN_SYMBOL": nfPlusSymbol, "CURRENCY_SYMBOL": nfCurrencySymbol,
	"INTL_CURRENCY_SYMBOL": nfIntlCurrency, "MONETARY_SEPARATOR_SYMBOL": nfMonetarySep,
	"EXPONENTIAL_SYMBOL": 11, "PERMILL_SYMBOL": 12, "PAD_ESCAPE_SYMBOL": 13,
	"INFINITY_SYMBOL": nfInfinity, "NAN_SYMBOL": nfNaN, "SIGNIFICANT_DIGIT_SYMBOL": 16,
	"MONETARY_GROUPING_SEPARATOR_SYMBOL": 17,
	"TYPE_DEFAULT":                       0, "TYPE_INT32": 1, "TYPE_INT64": 2, "TYPE_DOUBLE": 3, "TYPE_CURRENCY": 4,
}

func registerPhpxNumber(rt *runner.Runtime) {
	for name, value := range numberFormatterConsts {
		runner.PhpxRegisterHostConst("NumberFormatter", name, value)
	}
	constructor := func(args ...any) *NumberFormatter {
		locale, style, pattern := nfOpenArgs(rt, args)
		return &NumberFormatter{
			rt: rt, locale: locale, style: style, pattern: pattern,
			attrs: map[int64]int64{}, symbols: map[int64]string{}, textAttrs: map[int64]string{},
		}
	}
	rt.RegisterConstructor("NumberFormatter", constructor)
	rt.RegisterFunc("numfmt_create", constructor)
	rt.RegisterFunc("numfmt_open", constructor)
	rt.RegisterFunc("numfmt_format", func(f *NumberFormatter, value any, rest ...any) any {
		return f.Format(value, rest...)
	})
	rt.RegisterFunc("numfmt_format_currency", func(f *NumberFormatter, value any, currency string) any {
		return f.FormatCurrency(value, currency)
	})
	rt.RegisterFunc("numfmt_parse", func(f *NumberFormatter, value string, rest ...any) any {
		return f.Parse(value, rest...)
	})
	rt.RegisterFunc("numfmt_set_attribute", func(f *NumberFormatter, attr int64, value int64) bool {
		return f.SetAttribute(attr, value)
	})
	rt.RegisterFunc("numfmt_get_attribute", func(f *NumberFormatter, attr int64) any {
		return f.GetAttribute(attr)
	})
	rt.RegisterFunc("numfmt_set_text_attribute", func(f *NumberFormatter, attr int64, value string) bool {
		return f.SetTextAttribute(attr, value)
	})
	rt.RegisterFunc("numfmt_get_text_attribute", func(f *NumberFormatter, attr int64) any {
		return f.GetTextAttribute(attr)
	})
	rt.RegisterFunc("numfmt_set_symbol", func(f *NumberFormatter, symbol int64, value string) bool {
		return f.SetSymbol(symbol, value)
	})
	rt.RegisterFunc("numfmt_get_symbol", func(f *NumberFormatter, symbol int64) any {
		return f.GetSymbol(symbol)
	})
	rt.RegisterFunc("numfmt_set_pattern", func(f *NumberFormatter, pattern string) bool {
		return f.SetPattern(pattern)
	})
	rt.RegisterFunc("numfmt_get_pattern", func(f *NumberFormatter) string { return f.GetPattern() })
	rt.RegisterFunc("numfmt_get_locale", func(f *NumberFormatter, rest ...any) string { return f.locale })
	rt.RegisterFunc("numfmt_get_error_code", func(f *NumberFormatter) int64 { return 0 })
	rt.RegisterFunc("numfmt_get_error_message", func(f *NumberFormatter) string { return "U_ZERO_ERROR" })
	rt.RegisterFunc("NumberFormatter::create", func(locale string, style int64, rest ...any) *NumberFormatter {
		args := []any{locale, style}
		args = append(args, rest...)
		return constructor(args...)
	})
}

func nfOpenArgs(rt *runner.Runtime, args []any) (locale string, style int64, pattern string) {
	locale = intlStateOf(rt).defaultLocale()
	style = nfDecimal
	for i, arg := range args {
		switch i {
		case 0:
			if name, ok := arg.(string); ok && name != "" {
				locale = intlCanonical(name)
			}
		case 1:
			style = phpval.Int(arg)
		case 2:
			if text, ok := arg.(string); ok {
				pattern = text
			}
		}
	}
	return locale, style, pattern
}

// Format answers NumberFormatter::format().
func (f *NumberFormatter) Format(value any, rest ...any) any {
	style := f.style
	if len(rest) > 0 {
		if kind := phpval.Int(rest[0]); kind > 0 {
			style = kind
		}
	}
	return f.render(value, style, "")
}

// FormatCurrency answers NumberFormatter::formatCurrency().
func (f *NumberFormatter) FormatCurrency(value any, currency string) any {
	return f.render(value, nfCurrency, strings.ToUpper(currency))
}

// Parse answers NumberFormatter::parse().
func (f *NumberFormatter) Parse(value string, rest ...any) any {
	style := f.style
	if len(rest) > 0 {
		if kind := phpval.Int(rest[0]); kind > 0 {
			style = kind
		}
	}
	data := intlNumberLocaleOf(f.locale)
	text := strings.TrimSpace(value)
	sign := 1.0
	if strings.HasPrefix(text, "-") {
		sign = -1
		text = text[1:]
	} else if strings.HasPrefix(text, "+") {
		text = text[1:]
	}
	if strings.HasSuffix(text, "-") {
		sign = -1
		text = strings.TrimSuffix(text, "-")
	}
	if style == nfCurrency {
		text = strings.ReplaceAll(text, f.symbol(nfCurrencySymbol, data.currencySymbol(data.currency)), "")
		text = strings.TrimSpace(text)
	}
	text = strings.ReplaceAll(text, f.symbol(nfPercentSymbol, data.percent), "")
	text = strings.NewReplacer(" ", "", "\u00a0", "", "\u202f", "").Replace(text)
	// A lenient parse reads a prefix: digits, one decimal marker, and a group
	// separator before the decimal. php's en_US answers 1.234 for "1.234,56"
	// and de_DE 1234.56 for the same text, so the marker's position decides.
	decimal := f.symbol(nfDecimalSeparator, data.decimal)
	var number strings.Builder
	seenDecimal := false
	for _, r := range text {
		if r >= '0' && r <= '9' {
			number.WriteRune(r)
			continue
		}
		spelling := string(r)
		if !seenDecimal && spelling == decimal {
			number.WriteByte('.')
			seenDecimal = true
			continue
		}
		if !seenDecimal && (spelling == "." || spelling == "," || spelling == data.group || spelling == data.moneyGroup) {
			continue
		}
		if number.Len() > 0 {
			break
		}
	}
	if number.Len() == 0 {
		return false
	}
	parsed, err := strconv.ParseFloat(number.String(), 64)
	if err != nil {
		return false
	}
	return sign * parsed
}

// SetAttribute answers NumberFormatter::setAttribute().
func (f *NumberFormatter) SetAttribute(attr, value int64) bool {
	switch attr {
	case nfFractionDigits:
		f.attrs[nfMinFraction] = value
		f.attrs[nfMaxFraction] = value
	default:
		f.attrs[attr] = value
	}
	return true
}

// SetTextAttribute answers NumberFormatter::setTextAttribute().
func (f *NumberFormatter) SetTextAttribute(attr int64, value string) bool {
	f.textAttrs[attr] = value
	return true
}

// GetTextAttribute answers NumberFormatter::getTextAttribute().
func (f *NumberFormatter) GetTextAttribute(attr int64) any {
	if value, ok := f.textAttrs[attr]; ok {
		return value
	}
	data := intlNumberLocaleOf(f.locale)
	code := data.currency
	if set, ok := f.textAttrs[5]; ok && set != "" {
		code = set
	}
	symbol := ""
	if f.style == nfCurrency || f.style == nfCurrencyAccount {
		symbol = f.symbol(nfCurrencySymbol, data.currencySymbol(code))
		if data.currencyAfter {
			symbol = ""
		}
	}
	switch attr {
	case 0:
		return symbol
	case 1, 3, 6, 7:
		return ""
	case 2:
		return "-" + symbol
	case 4:
		return " "
	case 5:
		return code
	}
	return ""
}

// GetAttribute answers NumberFormatter::getAttribute().
func (f *NumberFormatter) GetAttribute(attr int64) any {
	if value, ok := f.attrs[attr]; ok {
		return value
	}
	data := intlNumberLocaleOf(f.locale)
	switch attr {
	case nfGroupingUsed:
		if data.noGrouping {
			return int64(0)
		}
		return int64(1)
	case nfMaxFraction:
		return int64(f.defaultMaxFraction())
	case nfMinFraction:
		return int64(f.defaultMinFraction())
	case nfMaxIntegerDigits:
		return int64(2000000000)
	case nfMinIntegerDigits:
		return int64(1)
	case nfMultiplier:
		return int64(f.defaultMultiplier())
	case nfGroupingSize:
		return int64(data.groupSize[0])
	case nfRoundingMode:
		return int64(nfRoundHalfEven)
	case nfMinSignificant, nfMaxSignificant, nfFormatWidth, nfSignificantUsed, nfLenientParse:
		return int64(0)
	}
	return int64(0)
}

// SetSymbol answers NumberFormatter::setSymbol().
func (f *NumberFormatter) SetSymbol(symbol int64, value string) bool {
	f.symbols[symbol] = value
	return true
}

// GetSymbol answers NumberFormatter::getSymbol().
func (f *NumberFormatter) GetSymbol(symbol int64) any {
	if value, ok := f.symbols[symbol]; ok {
		return value
	}
	data := intlNumberLocaleOf(f.locale)
	switch symbol {
	case nfDecimalSeparator:
		return data.decimal
	case nfGroupSeparator:
		return data.group
	case nfPercentSymbol:
		return data.percent
	case nfMinusSymbol:
		return "-"
	case nfPlusSymbol:
		return "+"
	case nfCurrencySymbol:
		return data.currencySymbol(data.currency)
	case nfNaN:
		return "NaN"
	case nfInfinity:
		return "∞"
	}
	return ""
}

// GetPattern answers NumberFormatter::getPattern().
func (f *NumberFormatter) GetPattern() string {
	if f.pattern != "" {
		return f.pattern
	}
	if f.style == nfCurrency {
		return "¤#,##0.00"
	}
	return "0.###"
}

// SetPattern answers NumberFormatter::setPattern() and reads only the digits it
// carries, which is what a currency or decimal pattern spells.
func (f *NumberFormatter) SetPattern(pattern string) bool {
	f.pattern = pattern
	if dot := strings.IndexByte(pattern, '.'); dot >= 0 {
		fraction := 0
		for _, c := range pattern[dot+1:] {
			if c != '0' && c != '#' {
				break
			}
			fraction++
		}
		f.attrs[nfMaxFraction] = int64(fraction)
		min := 0
		for _, c := range pattern[dot+1:] {
			if c != '0' {
				break
			}
			min++
		}
		f.attrs[nfMinFraction] = int64(min)
	}
	return true
}

// GetLocale answers NumberFormatter::getLocale().
func (f *NumberFormatter) GetLocale(rest ...any) string { return f.locale }

// GetErrorCode answers NumberFormatter::getErrorCode().
func (f *NumberFormatter) GetErrorCode() int64 { return 0 }

// GetErrorMessage answers NumberFormatter::getErrorMessage().
func (f *NumberFormatter) GetErrorMessage() string { return "U_ZERO_ERROR" }

func (f *NumberFormatter) defaultMultiplier() int64 {
	switch f.style {
	case nfPercent:
		return 100
	case nfDuration:
		return 1
	}
	return 1
}

func (f *NumberFormatter) defaultMaxFraction() int {
	if value, ok := f.attrs[nfMaxFraction]; ok {
		return int(value)
	}
	switch f.style {
	case nfCurrency:
		return intlCurrencyDigits(intlNumberLocaleOf(f.locale).currency)
	case nfPercent:
		return 0
	}
	return 3
}

func (f *NumberFormatter) defaultMinFraction() int {
	if value, ok := f.attrs[nfMinFraction]; ok {
		return int(value)
	}
	if f.style == nfCurrency {
		return intlCurrencyDigits(intlNumberLocaleOf(f.locale).currency)
	}
	return 0
}

func (f *NumberFormatter) defaultMaxFractionDigits() int { return f.defaultMaxFraction() }

func (f *NumberFormatter) symbol(symbol int64, fallback string) string {
	if value, ok := f.symbols[symbol]; ok && value != "" {
		return value
	}
	return fallback
}

func (f *NumberFormatter) render(value any, style int64, currency string) any {
	switch style {
	case nfSpellout:
		return intlSpellout(value)
	case nfOrdinal:
		return intlOrdinal(value)
	case nfScientific:
		return intlScientific(value)
	case nfCurrency, nfCurrencyAccount, nfPercent, nfDuration, nfDecimal, nfPatternDecimal:
	default:
		style = nfDecimal
	}
	F := f
	data := intlNumberLocaleOf(F.locale)
	if currency == "" {
		currency = data.currency
		if code, ok := F.textAttrs[5]; ok && code != "" {
			currency = code
		}
	}
	negative, digits, special := nfDecimalValue(value)
	if special != "" {
		switch special {
		case "NaN":
			return F.symbol(nfNaN, "NaN")
		case "INF":
			if negative {
				return F.symbol(nfMinusSymbol, "-") + F.symbol(nfInfinity, "∞")
			}
			return F.symbol(nfInfinity, "∞")
		}
		return false
	}
	multiplier := F.defaultMultiplier()
	if value, ok := F.attrs[nfMultiplier]; ok && value > 0 {
		multiplier = value
	}
	if multiplier != 1 {
		digits = nfMultiply(digits, multiplier)
	}
	maxFraction := F.defaultMaxFractionDigits()
	minFraction := F.defaultMinFraction()
	if style == nfCurrency && currency != "" {
		if _, set := F.attrs[nfMaxFraction]; !set {
			maxFraction = intlCurrencyDigits(currency)
		}
		if _, set := F.attrs[nfMinFraction]; !set {
			minFraction = intlCurrencyDigits(currency)
		}
	}
	digits = nfRound(digits, maxFraction, F.roundingMode())
	integer, fraction := nfSplit(digits)
	if len(fraction) < minFraction {
		fraction += strings.Repeat("0", minFraction-len(fraction))
	}
	fraction = strings.TrimRight(fraction, "0")
	if len(fraction) < minFraction {
		fraction += strings.Repeat("0", minFraction-len(fraction))
	}
	if value, ok := F.attrs[nfMinIntegerDigits]; ok && int(value) > len(integer) {
		integer = strings.Repeat("0", int(value)-len(integer)) + integer
	}
	grouped := integer
	groupSep := data.group
	if style == nfCurrency && data.moneyGroup != "" {
		groupSep = data.moneyGroup
	}
	if F.groupingUsed(data) {
		grouped = nfGroupDigits(integer, data.groupSize, F.symbol(nfGroupSeparator, groupSep))
	}
	separator := data.decimal
	if style == nfCurrency && data.moneyDecimal != "" {
		separator = data.moneyDecimal
	}
	decimal := ""
	if fraction != "" {
		decimal = F.symbol(nfDecimalSeparator, separator) + fraction
	}
	number := grouped + decimal
	if style == nfCurrency {
		symbol := F.symbol(nfCurrencySymbol, data.currencySymbol(currency))
		gap := data.currencyGap
		if !data.currencyAfter && gap == "" && intlLettersOnly(symbol) {
			// ICU separates a multi-letter code from the digits it precedes.
			gap = " "
		}
		if data.currencyAfter {
			number = number + gap + symbol
		} else if negative && data.signAfterCurrency {
			number = symbol + F.symbol(nfMinusSymbol, "-") + number
			negative = false
		} else {
			number = symbol + gap + number
		}
	}
	if style == nfPercent {
		number += data.percentGap + F.symbol(nfPercentSymbol, data.percent)
	}
	if negative {
		number = F.symbol(nfMinusSymbol, "-") + number
	}
	return number
}

func (f *NumberFormatter) groupingUsed(data intlNumberLocale) bool {
	if value, ok := f.attrs[nfGroupingUsed]; ok {
		return value != 0
	}
	return !data.noGrouping
}

func (f *NumberFormatter) roundingMode() int64 {
	if value, ok := f.attrs[nfRoundingMode]; ok {
		return value
	}
	return nfRoundHalfEven
}

// intlNumberLocale is the CLDR data one locale formats with.
type intlNumberLocale struct {
	locale        string
	decimal       string
	group         string
	groupSize     []int
	percent       string
	percentGap    string
	currency      string
	currencyAfter bool
	currencyGap   string
	noGrouping    bool
	usd           string
	moneyDecimal  string
	moneyGroup    string
	// signAfterCurrency puts the minus between the currency symbol and the
	// digits, as php's de_CH currency pattern does.
	signAfterCurrency bool
}

var intlNumberLocales = map[string]intlNumberLocale{
	"en_us":       intlNumberLocale{locale: "en_us", decimal: ".", group: ",", groupSize: []int{3}, percent: "%", currency: "USD"},
	"en_us_posix": intlNumberLocale{locale: "en_us_posix", decimal: ".", group: ",", groupSize: []int{3}, percent: "%", currency: "USD", currencyGap: " ", noGrouping: true},
	"en_gb":       intlNumberLocale{locale: "en_gb", decimal: ".", group: ",", groupSize: []int{3}, percent: "%", currency: "GBP", usd: "US$"},
	"en_in":       intlNumberLocale{locale: "en_in", decimal: ".", group: ",", groupSize: []int{3, 2}, percent: "%", currency: "INR"},
	"en_au":       intlNumberLocale{locale: "en_au", decimal: ".", group: ",", groupSize: []int{3}, percent: "%", currency: "AUD"},
	"en_ca":       intlNumberLocale{locale: "en_ca", decimal: ".", group: ",", groupSize: []int{3}, percent: "%", currency: "CAD"},
	"en_nz":       intlNumberLocale{locale: "en_nz", decimal: ".", group: ",", groupSize: []int{3}, percent: "%", currency: "NZD"},
	"en_za":       intlNumberLocale{locale: "en_za", decimal: ".", group: ",", groupSize: []int{3}, percent: "%", currency: "ZAR"},
	"en_sg":       intlNumberLocale{locale: "en_sg", decimal: ".", group: ",", groupSize: []int{3}, percent: "%", currency: "SGD"},
	"en_ph":       intlNumberLocale{locale: "en_ph", decimal: ".", group: ",", groupSize: []int{3}, percent: "%", currency: "PHP"},
	"de_de":       intlNumberLocale{locale: "de_de", decimal: ",", group: ".", groupSize: []int{3}, percent: "%", percentGap: " ", currency: "EUR", currencyAfter: true, currencyGap: " "},
	"de_at":       intlNumberLocale{locale: "de_at", decimal: ",", group: " ", moneyGroup: ".", groupSize: []int{3}, percent: "%", percentGap: " ", currency: "EUR", currencyGap: " "},
	"de_ch":       intlNumberLocale{locale: "de_ch", signAfterCurrency: true, decimal: ".", group: "’", groupSize: []int{3}, percent: "%", currency: "CHF", currencyGap: " "},
	"fr_fr":       intlNumberLocale{locale: "fr_fr", decimal: ",", group: " ", groupSize: []int{3}, percent: "%", percentGap: " ", currency: "EUR", currencyAfter: true, currencyGap: " ", usd: "$US"},
	"fr_ch":       intlNumberLocale{locale: "fr_ch", decimal: ",", moneyDecimal: ".", group: " ", groupSize: []int{3}, percent: "%", currency: "CHF", currencyAfter: true, currencyGap: " ", usd: "$US"},
	"fr_ca":       intlNumberLocale{locale: "fr_ca", decimal: ",", group: " ", groupSize: []int{3}, percent: "%", percentGap: " ", currency: "CAD", currencyAfter: true, currencyGap: " ", usd: "$ US"},
	"fr_be":       intlNumberLocale{locale: "fr_be", decimal: ",", group: " ", groupSize: []int{3}, percent: "%", percentGap: " ", currency: "EUR", currencyAfter: true, currencyGap: " "},
	"es_es":       intlNumberLocale{locale: "es_es", decimal: ",", group: ".", groupSize: []int{3}, percent: "%", percentGap: " ", currency: "EUR", currencyAfter: true, currencyGap: " ", usd: "US$"},
	"it_it":       intlNumberLocale{locale: "it_it", decimal: ",", group: ".", groupSize: []int{3}, percent: "%", currency: "EUR", currencyAfter: true, currencyGap: " "},
	"nl_nl":       intlNumberLocale{locale: "nl_nl", decimal: ",", group: ".", groupSize: []int{3}, percent: "%", currency: "EUR", currencyGap: " ", usd: "US$"},
	"pt_br":       intlNumberLocale{locale: "pt_br", decimal: ",", group: ".", groupSize: []int{3}, percent: "%", currency: "BRL", currencyGap: " ", usd: "US$"},
	"pt_pt":       intlNumberLocale{locale: "pt_pt", decimal: ",", group: ".", groupSize: []int{3}, percent: "%", percentGap: " ", currency: "EUR", currencyAfter: true, currencyGap: " "},
	"sv_se":       intlNumberLocale{locale: "sv_se", decimal: ",", group: " ", groupSize: []int{3}, percent: "%", percentGap: " ", currency: "SEK", currencyAfter: true, currencyGap: " ", usd: "US$"},
	"pl_pl":       intlNumberLocale{locale: "pl_pl", decimal: ",", group: " ", groupSize: []int{3}, percent: "%", currency: "PLN", currencyAfter: true, currencyGap: " "},
	"ru_ru":       intlNumberLocale{locale: "ru_ru", decimal: ",", group: " ", groupSize: []int{3}, percent: "%", percentGap: " ", currency: "RUB", currencyAfter: true, currencyGap: " "},
	"ja_jp":       intlNumberLocale{locale: "ja_jp", decimal: ".", group: ",", groupSize: []int{3}, percent: "%", currency: "JPY", currencyGap: ""},
	"ko_kr":       intlNumberLocale{locale: "ko_kr", decimal: ".", group: ",", groupSize: []int{3}, percent: "%", currency: "KRW"},
	"zh_cn":       intlNumberLocale{locale: "zh_cn", decimal: ".", group: ",", groupSize: []int{3}, percent: "%", currency: "CNY"},
	"xh_za":       intlNumberLocale{locale: "xh_za", decimal: ".", group: " ", groupSize: []int{3}, percent: "%", currency: "ZAR"},
}

func intlNumberLocaleOf(locale string) intlNumberLocale {
	name := strings.ToLower(intlCanonical(locale))
	if data, ok := intlNumberLocales[name]; ok {
		return data
	}
	if i := strings.IndexByte(name, '_'); i > 0 {
		if data, ok := intlNumberLocales[name[:i]]; ok {
			return data
		}
		if len(name) > i+2 {
			if data, ok := intlNumberLocales[name[:i]+"_"+name[i+1:i+3]]; ok {
				return data
			}
		}
	}
	if data, ok := intlNumberLocales[name]; ok {
		return data
	}
	return intlNumberLocales["en_us"]
}

var intlCurrencySymbols = map[string]string{
	"USD": "$", "EUR": "€", "GBP": "£", "INR": "₹", "JPY": "¥",
	"CNY": "CN¥", "CHF": "CHF", "ZAR": "ZAR", "BRL": "R$", "MXN": "$",
	"CAD": "CA$", "AUD": "A$", "NZD": "NZ$", "SEK": "kr", "NOK": "kr",
	"DKK": "kr", "PLN": "zł", "RUB": "₽", "TRY": "₺", "KRW": "₩",
	"SGD": "SGD", "HKD": "HK$", "NGN": "₦", "KES": "Ksh", "GHS": "GH₵",
	"PHP": "₱", "THB": "฿", "VND": "₫", "IDR": "Rp", "MYR": "RM",
	"ILS": "₪", "AED": "AED", "SAR": "SAR", "CZK": "Kč", "HUF": "Ft",
}

// intlCurrencySymbolLocale overrides the global symbol map where ICU uses the
// currency code or a different narrow symbol, keyed by the locale the table
// names. The values are php 8.4.28's for the currencies its consumers format.
var intlCurrencySymbolLocale = map[string]map[string]string{
	"en_us": {"CHF": "CHF", "RUB": "RUB", "SEK": "SEK", "PLN": "PLN", "ZAR": "ZAR", "SGD": "SGD"},
	"en_gb": {"CHF": "CHF", "RUB": "RUB", "SEK": "SEK", "PLN": "PLN", "ZAR": "ZAR", "SGD": "SGD", "JPY": "JP¥"},
	"en_in": {"CHF": "CHF", "RUB": "RUB", "SEK": "SEK", "PLN": "PLN", "ZAR": "ZAR", "SGD": "SGD", "JPY": "JP¥"},
	"de_de": {"RUB": "RUB", "SEK": "SEK", "PLN": "PLN", "ZAR": "ZAR", "SGD": "SGD", "PHP": "PHP", "AUD": "AU$"},
	"de_at": {"RUB": "RUB", "SEK": "SEK", "PLN": "PLN", "ZAR": "ZAR", "SGD": "SGD", "PHP": "PHP", "AUD": "AU$"},
	"de_ch": {"EUR": "EUR", "RUB": "RUB", "SEK": "SEK", "PLN": "PLN", "ZAR": "ZAR", "SGD": "SGD", "JPY": "¥", "INR": "₹", "GBP": "£", "BRL": "R$", "CNY": "CN¥", "CAD": "CA$", "AUD": "AU$", "NZD": "NZ$", "PHP": "PHP"},
	"fr_fr": {"JPY": "JPY", "GBP": "£GB", "CAD": "$CA", "AUD": "$AU", "NZD": "$NZ", "SGD": "$SG", "CNY": "CNY", "RUB": "RUB", "SEK": "SEK", "PLN": "PLN", "PHP": "PHP"},
	"fr_ch": {"JPY": "JPY", "GBP": "£GB", "CAD": "$CA", "AUD": "$AU", "NZD": "$NZ", "SGD": "$SG", "CNY": "CNY", "RUB": "RUB", "SEK": "SEK", "PLN": "PLN", "PHP": "PHP"},
	"fr_be": {"USD": "$US", "JPY": "JPY", "GBP": "£GB", "CAD": "$CA", "AUD": "$AU", "NZD": "$NZ", "SGD": "$SG", "CNY": "CNY", "RUB": "RUB", "SEK": "SEK", "PLN": "PLN", "PHP": "PHP"},
	"es_es": {"CHF": "CHF", "JPY": "JPY", "INR": "INR", "GBP": "GBP", "BRL": "BRL", "CNY": "CNY", "RUB": "RUB", "SEK": "SEK", "PLN": "PLN", "ZAR": "ZAR", "CAD": "CAD", "AUD": "AUD", "NZD": "NZD", "SGD": "SGD", "PHP": "PHP"},
	"it_it": {"USD": "USD", "CHF": "CHF", "JPY": "JPY", "INR": "INR", "BRL": "BRL", "RUB": "RUB", "SEK": "SEK", "PLN": "PLN", "ZAR": "ZAR", "SGD": "SGD", "CNY": "CN¥", "CAD": "CA$", "AUD": "A$", "NZD": "NZ$"},
	"fr_ca": {"USD": "$\u00a0US", "INR": "INR", "CAD": "$", "AUD": "$\u00a0AU", "NZD": "$\u00a0NZ", "SGD": "$\u00a0SG", "CNY": "CN¥", "RUB": "RUB", "SEK": "SEK", "PLN": "PLN", "PHP": "PHP"},
}

func (data intlNumberLocale) currencySymbol(code string) string {
	if code == "" {
		code = data.currency
	}
	if symbols := intlCurrencySymbolLocale[data.locale]; symbols != nil {
		if symbol, ok := symbols[code]; ok {
			return symbol
		}
	}
	if code == "JPY" && data.currency == "JPY" && data.decimal == "." && data.group == "," && data.currencyGap == "" {
		return "￥"
	}
	switch code {
	case "USD":
		if data.usd != "" {
			return data.usd
		}
	case "ZAR":
		if data.currency == "ZAR" && data.group == " " {
			return "R"
		}
	}
	if symbol, ok := intlCurrencySymbols[code]; ok {
		return symbol
	}
	return code
}

// intlLettersOnly reports a symbol made of letters alone, the currency code
// ICU separates from a number with a space.
func intlLettersOnly(symbol string) bool {
	if symbol == "" {
		return false
	}
	for _, r := range symbol {
		if (r < 'A' || r > 'Z') && (r < 'a' || r > 'z') {
			return false
		}
	}
	return true
}

func intlCurrencyDigits(code string) int {
	switch code {
	case "JPY", "KRW", "VND", "CLP", "ISK", "XOF", "XAF", "XPF", "PYG", "UGX", "RWF":
		return 0
	case "BHD", "KWD", "OMR", "TND", "JOD", "LYD", "IQD":
		return 3
	}
	return 2
}

func nfDecimalValue(value any) (negative bool, digits, special string) {
	switch v := value.(type) {
	case int:
		return nfIntValue(int64(v))
	case int64:
		return nfIntValue(v)
	case float64:
		switch {
		case math.IsNaN(v):
			return false, "", "NaN"
		case math.IsInf(v, 1):
			return false, "", "INF"
		case math.IsInf(v, -1):
			return true, "", "INF"
		}
		text := strconv.FormatFloat(math.Abs(v), 'f', -1, 64)
		if v < 0 || strings.HasPrefix(text, "-") {
			negative = true
			text = strings.TrimPrefix(text, "-")
		}
		return negative, text, ""
	case uint64:
		return nfIntValue(int64(v))
	}
	return false, "", "NaN"
}

func nfIntValue(v int64) (bool, string, string) {
	if v < 0 {
		return true, strconv.FormatInt(-v, 10), ""
	}
	return false, strconv.FormatInt(v, 10), ""
}

func nfSplit(digits string) (integer, fraction string) {
	if dot := strings.IndexByte(digits, '.'); dot >= 0 {
		return digits[:dot], digits[dot+1:]
	}
	return digits, ""
}

func nfMultiply(digits string, multiplier int64) string {
	value := multiplier
	places := 0
	for value > 1 && value%10 == 0 {
		value /= 10
		places++
	}
	if value == 1 {
		return nfShiftDecimal(digits, places)
	}
	number, err := strconv.ParseFloat(digits, 64)
	if err != nil {
		return digits
	}
	return strconv.FormatFloat(number*float64(multiplier), 'f', -1, 64)
}

func nfShiftDecimal(digits string, places int) string {
	integer, fraction := nfSplit(digits)
	combined := integer + fraction
	if places >= len(fraction) {
		combined += strings.Repeat("0", places-len(fraction))
		integer, fraction = combined, ""
	} else {
		integer, fraction = combined[:len(integer)+places], combined[len(integer)+places:]
	}
	integer = strings.TrimLeft(integer, "0")
	if integer == "" {
		integer = "0"
	}
	fraction = strings.TrimRight(fraction, "0")
	if fraction == "" {
		return integer
	}
	return integer + "." + fraction
}

func nfRound(digits string, fraction int, mode int64) string {
	integer, frac := nfSplit(digits)
	if len(frac) <= fraction {
		if fraction == 0 {
			return integer
		}
		return integer + "." + frac + strings.Repeat("0", fraction-len(frac))
	}
	keep := frac[:fraction]
	dropped := frac[fraction:]
	restNonZero := strings.Trim(dropped[1:], "0") != ""
	first := dropped[0]
	up := false
	switch mode {
	case nfRoundDown:
		up = false
	case nfRoundUp:
		up = true
	case nfRoundCeiling, nfRoundFloor:
		up = true
	default:
		switch {
		case first > '5':
			up = true
		case first == '5':
			switch {
			case restNonZero:
				up = true
			case mode == nfRoundHalfUp:
				up = true
			case mode == nfRoundHalfDown:
				up = false
			default:
				last := byte('0')
				if len(keep) > 0 {
					last = keep[len(keep)-1]
				}
				up = (last-'0')%2 == 1
			}
		}
	}
	if up {
		integer, keep = nfIncrement(integer, keep)
	}
	if fraction == 0 {
		return integer
	}
	return integer + "." + keep
}

func nfIncrement(integer, fraction string) (string, string) {
	digits := []byte(fraction)
	for i := len(digits) - 1; i >= 0; i-- {
		if digits[i] < '9' {
			digits[i]++
			return integer, string(digits)
		}
		digits[i] = '0'
	}
	carried := []byte(integer)
	for i := len(carried) - 1; i >= 0; i-- {
		if carried[i] < '9' {
			carried[i]++
			return string(carried), string(digits)
		}
		carried[i] = '0'
	}
	return "1" + string(carried), string(digits)
}

func nfGroupDigits(integer string, sizes []int, separator string) string {
	if len(sizes) == 0 || separator == "" {
		return integer
	}
	var groups []string
	remaining := integer
	size := sizes[0]
	for len(remaining) > size {
		groups = append([]string{remaining[len(remaining)-size:]}, groups...)
		remaining = remaining[:len(remaining)-size]
		if len(sizes) > 1 {
			if sizes[1] == 0 {
				return integer
			}
			size = sizes[1]
		}
	}
	if remaining != "" {
		groups = append([]string{remaining}, groups...)
	}
	return strings.Join(groups, separator)
}

func intlScientific(value any) any {
	negative, digits, special := nfDecimalValue(value)
	if special != "" {
		return special
	}
	number, err := strconv.ParseFloat(digits, 64)
	if err != nil {
		return false
	}
	if number == 0 {
		return "0E0"
	}
	text := strconv.FormatFloat(number, 'e', -1, 64)
	parts := strings.SplitN(text, "e", 2)
	if len(parts) != 2 {
		return text
	}
	exponent := strings.TrimLeft(parts[1], "+")
	sign := ""
	if strings.HasPrefix(exponent, "-") {
		sign = "-"
		exponent = exponent[1:]
	}
	exponent = strings.TrimLeft(exponent, "0")
	if exponent == "" {
		exponent = "0"
	}
	exponent = sign + exponent
	mantissa := strings.TrimSuffix(parts[0], ".0")
	out := mantissa + "E" + exponent
	if negative {
		out = "-" + out
	}
	return out
}

var intlSpellSmall = []string{
	"zero", "one", "two", "three", "four", "five", "six", "seven", "eight", "nine",
	"ten", "eleven", "twelve", "thirteen", "fourteen", "fifteen", "sixteen",
	"seventeen", "eighteen", "nineteen",
}

var intlSpellTens = []string{"", "", "twenty", "thirty", "forty", "fifty", "sixty", "seventy", "eighty", "ninety"}

var intlSpellScale = []struct {
	value int64
	name  string
}{
	{1000000000000, "trillion"}, {1000000000, "billion"},
	{1000000, "million"}, {1000, "thousand"}, {100, "hundred"},
}

func intlSpellout(value any) any {
	negative, digits, special := nfDecimalValue(value)
	if special != "" {
		return special
	}
	integer, fraction := nfSplit(digits)
	number, err := strconv.ParseInt(integer, 10, 64)
	if err != nil {
		return false
	}
	words := intlSpellInt(number)
	if fraction != "" {
		words += " point"
		for _, c := range fraction {
			words += " " + intlSpellSmall[int(c-'0')]
		}
	}
	if negative {
		words = "minus " + words
	}
	return words
}

func intlSpellInt(number int64) string {
	if number == 0 {
		return "zero"
	}
	parts := []string{}
	for _, scale := range intlSpellScale {
		if number >= scale.value {
			count := number / scale.value
			number %= scale.value
			part := intlSpellInt(count)
			parts = append(parts, part+" "+scale.name)
		}
	}
	if number > 0 {
		if number < 20 {
			parts = append(parts, intlSpellSmall[number])
		} else {
			tens := intlSpellTens[number/10]
			if rest := number % 10; rest > 0 {
				tens += "-" + intlSpellSmall[rest]
			}
			parts = append(parts, tens)
		}
	}
	return strings.Join(parts, " ")
}

func intlOrdinal(value any) any {
	negative, digits, special := nfDecimalValue(value)
	if special != "" {
		return special
	}
	integer, _ := nfSplit(digits)
	number, err := strconv.ParseInt(integer, 10, 64)
	if err != nil {
		return false
	}
	suffix := "th"
	if number%100 < 11 || number%100 > 13 {
		switch number % 10 {
		case 1:
			suffix = "st"
		case 2:
			suffix = "nd"
		case 3:
			suffix = "rd"
		}
	}
	out := integer + suffix
	if negative {
		out = "-" + out
	}
	return out
}
