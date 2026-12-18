//go:build phpx

package phpx

import (
	"sort"
	"strconv"

	"github.com/titpetric/phpx/model"
	"github.com/titpetric/phpx/runner"
	"golang.org/x/text/collate"
	"golang.org/x/text/unicode/norm"
)

// intl_collate.go binds php's Collator and Normalizer. A collation comes from
// Go's CLDR tables, which is the same data ICU reads for the locales they
// share; an attribute a caller sets that Go has no option for is kept and
// answered back, so a framework's round trip sees what it wrote.

// Collator is php's locale-aware string comparator.
type Collator struct {
	rt     *runner.Runtime
	locale string
	attrs  map[int64]int64
}

func init() {
	runner.RegisterArea(`Runtime\PX\Intl\Collate`, registerPhpxCollate)
}

var collatorConsts = map[string]int64{
	"DEFAULT_VALUE": -1, "PRIMARY": 0, "SECONDARY": 1, "TERTIARY": 2,
	"DEFAULT_STRENGTH": 2, "QUATERNARY": 3, "IDENTICAL": 15, "OFF": 16, "ON": 17,
	"SHIFTED": 20, "NON_IGNORABLE": 21, "LOWER_FIRST": 24, "UPPER_FIRST": 25,
	"FRENCH_COLLATION": 0, "ALTERNATE_HANDLING": 1, "CASE_FIRST": 2,
	"CASE_LEVEL": 3, "NORMALIZATION_MODE": 4, "STRENGTH": 5,
	"HIRAGANA_QUATERNARY_MODE": 6, "NUMERIC_COLLATION": 7,
	"SORT_REGULAR": 0, "SORT_STRING": 1, "SORT_NUMERIC": 2,
}

var normalizerConsts = map[string]int64{
	"FORM_D": 4, "NFD": 4, "FORM_KD": 8, "NFKD": 8, "FORM_C": 16,
	"NFC": 16, "FORM_KC": 32, "NFKC": 32, "FORM_KC_CF": 48, "NFKC_CF": 48,
}

func registerPhpxCollate(rt *runner.Runtime) {
	for name, value := range collatorConsts {
		runner.PhpxRegisterHostConst("Collator", name, value)
	}
	for name, value := range normalizerConsts {
		runner.PhpxRegisterHostConst("Normalizer", name, value)
	}
	constructor := func(args ...any) *Collator {
		locale := intlStateOf(rt).defaultLocale()
		for _, arg := range args {
			if name, ok := arg.(string); ok && name != "" {
				locale = intlCanonical(name)
				break
			}
		}
		return &Collator{rt: rt, locale: locale, attrs: map[int64]int64{}}
	}
	rt.RegisterConstructor("Collator", constructor)
	rt.RegisterFunc("collator_create", constructor)
	rt.RegisterFunc("collator_compare", func(c *Collator, a, b string) int64 {
		return c.Compare(a, b)
	})
	rt.RegisterFunc("collator_sort", func(c *Collator, array any, rest ...any) bool {
		return c.Sort(array, rest...)
	})
	rt.RegisterFunc("collator_asort", func(c *Collator, array any, rest ...any) bool {
		return c.Asort(array, rest...)
	})
	rt.RegisterFunc("collator_get_sort_key", func(c *Collator, value string) string {
		return c.GetSortKey(value)
	})
	rt.RegisterFunc("collator_get_error_code", func(c *Collator) int64 { return 0 })
	rt.RegisterFunc("collator_get_error_message", func(c *Collator) string { return "U_ZERO_ERROR" })
	rt.RegisterFunc("Collator::create", func(locale string) *Collator { return constructor(locale) })
	rt.RegisterConstructor("Normalizer", func() *intlNormalizer { return &intlNormalizer{rt: rt} })
	rt.RegisterFunc("normalizer_normalize", func(value string, form ...any) any {
		return intlNormalize(value, form)
	})
	rt.RegisterFunc("normalizer_is_normalized", func(value string, form ...any) bool {
		normalized, ok := intlNormalize(value, form).(string)
		return ok && normalized == value
	})
	rt.RegisterFunc("Normalizer::normalize", func(value string, form ...any) any {
		return intlNormalize(value, form)
	})
	rt.RegisterFunc("Normalizer::isNormalized", func(value string, form ...any) bool {
		normalized, ok := intlNormalize(value, form).(string)
		return ok && normalized == value
	})
	rt.RegisterFunc("transliterator_transliterate", func(id, subject string, rest ...any) any {
		return subject
	})
}

// Compare answers Collator::compare(): less than, equal or greater than zero.
func (c *Collator) Compare(a, b string) int64 {
	result := c.collator().CompareString(a, b)
	switch {
	case result < 0:
		return -1
	case result > 0:
		return 1
	}
	return 0
}

func (c *Collator) collator() *collate.Collator {
	tag := intlTag(c.locale)
	options := []collate.Option{collate.OptionsFromTag(tag)}
	if c.attribute(collatorNumeric) == collatorOn {
		options = append(options, collate.Numeric)
	}
	switch c.attribute(collatorStrength) {
	case 0:
		options = append(options, collate.IgnoreDiacritics, collate.IgnoreCase)
	case 1:
		options = append(options, collate.IgnoreCase)
	}
	return collate.New(tag, options...)
}

const (
	collatorFrench      = 0
	collatorAlternate   = 1
	collatorCaseFirst   = 2
	collatorCaseLevel   = 3
	collatorNormalize   = 4
	collatorStrength    = 5
	collatorHiragana    = 6
	collatorNumeric     = 7
	collatorOn          = 17
	collatorDefault     = -1
	collatorDefaultCase = 16
)

func (c *Collator) attribute(id int64) int64 {
	if value, ok := c.attrs[id]; ok {
		return value
	}
	switch id {
	case collatorStrength:
		return 2
	case collatorAlternate:
		return 21
	case collatorCaseFirst:
		return 24
	case collatorFrench, collatorCaseLevel, collatorNormalize, collatorHiragana, collatorNumeric:
		return collatorDefaultCase
	}
	return collatorDefault
}

// GetAttribute answers Collator::getAttribute().
func (c *Collator) GetAttribute(id int64) any {
	if value, ok := c.attrs[id]; ok {
		return value
	}
	value := c.attribute(id)
	if value == collatorDefault {
		return int64(collatorDefault)
	}
	return value
}

// SetAttribute answers Collator::setAttribute().
func (c *Collator) SetAttribute(id, value int64) bool {
	c.attrs[id] = value
	return true
}

// Sort answers Collator::sort(), ordering values and renumbering their keys.
func (c *Collator) Sort(array any, rest ...any) bool {
	target, ok := array.(*model.Array)
	if !ok || target == nil {
		return false
	}
	values := make([]any, 0, target.Len())
	target.Range(func(_, value any) bool {
		values = append(values, value)
		return true
	})
	coll := c.collator()
	sort.SliceStable(values, func(i, j int) bool {
		return coll.CompareString(intlString(values[i]), intlString(values[j])) < 0
	})
	target.Clear()
	for _, value := range values {
		target.Append(value)
	}
	return true
}

// Asort answers Collator::asort(), ordering values and keeping their keys.
func (c *Collator) Asort(array any, rest ...any) bool {
	target, ok := array.(*model.Array)
	if !ok || target == nil {
		return false
	}
	type entry struct{ key, value any }
	entries := make([]entry, 0, target.Len())
	target.Range(func(key, value any) bool {
		entries = append(entries, entry{key: key, value: value})
		return true
	})
	coll := c.collator()
	sort.SliceStable(entries, func(i, j int) bool {
		return coll.CompareString(intlString(entries[i].value), intlString(entries[j].value)) < 0
	})
	target.Clear()
	for _, item := range entries {
		target.Set(item.key, item.value)
	}
	return true
}

// GetSortKey answers Collator::getSortKey().
func (c *Collator) GetSortKey(value string) string {
	var buffer collate.Buffer
	return string(c.collator().KeyFromString(&buffer, value))
}

// GetLocale answers Collator::getLocale().
func (c *Collator) GetLocale(rest ...any) string { return c.locale }

// GetErrorCode answers Collator::getErrorCode().
func (c *Collator) GetErrorCode() int64 { return 0 }

// GetErrorMessage answers Collator::getErrorMessage().
func (c *Collator) GetErrorMessage() string { return "U_ZERO_ERROR" }

// GetStrength answers Collator::getStrength().
func (c *Collator) GetStrength() int64 { return c.attribute(collatorStrength) }

// SetStrength answers Collator::setStrength().
func (c *Collator) SetStrength(strength int64) bool {
	c.attrs[collatorStrength] = strength
	return true
}

func intlString(value any) string {
	switch v := value.(type) {
	case string:
		return v
	case int64:
		return intlIntText(v)
	case float64:
		return strconv.FormatFloat(v, 'f', -1, 64)
	}
	return ""
}

func intlIntText(v int64) string {
	if v == 0 {
		return "0"
	}
	negative := v < 0
	if negative {
		v = -v
	}
	var digits [20]byte
	i := len(digits)
	for v > 0 {
		i--
		digits[i] = byte('0' + v%10)
		v /= 10
	}
	if negative {
		i--
		digits[i] = '-'
	}
	return string(digits[i:])
}

// intlNormalizer is php's Normalizer class handle.
type intlNormalizer struct{ rt *runner.Runtime }

// Normalize answers Normalizer::normalize().
func (n *intlNormalizer) Normalize(value string, form ...any) any {
	return intlNormalize(value, form)
}

// IsNormalized answers Normalizer::isNormalized().
func (n *intlNormalizer) IsNormalized(value string, form ...any) bool {
	normalized, ok := intlNormalize(value, form).(string)
	return ok && normalized == value
}

// GetErrorCode answers Normalizer::getErrorCode().
func (n *intlNormalizer) GetErrorCode() int64 { return 0 }

// GetErrorMessage answers Normalizer::getErrorMessage().
func (n *intlNormalizer) GetErrorMessage() string { return "U_ZERO_ERROR" }

func intlNormalize(value string, form []any) any {
	mode := int64(16)
	if len(form) > 0 {
		if n, ok := form[0].(int64); ok && n != 0 {
			mode = n
		}
	}
	switch mode {
	case 4:
		return norm.NFD.String(value)
	case 8:
		return norm.NFKD.String(value)
	case 32, 48:
		return norm.NFKC.String(value)
	}
	return norm.NFC.String(value)
}
