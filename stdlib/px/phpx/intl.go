//go:build phpx

package phpx

import (
	"fmt"
	"strings"
	"sync"

	"strconv"
	"time"

	"github.com/titpetric/phpx/internal/phpval"
	"github.com/titpetric/phpx/model"
	"github.com/titpetric/phpx/runner"
	"golang.org/x/net/idna"
	"golang.org/x/text/language"
)

// intl.go binds php's intl entry points that are not a formatter: Locale,
// the intl error state, the IDN functions and the ICU version constants.
// NumberFormatter, IntlDateFormatter, Collator and Normalizer live beside it
// in intl_number.go, intl_date.go and intl_collate.go.
//
// The binding answers CLDR data for the locales the consumer apps use and
// falls back to en_US for anything else, where ICU falls back to the root
// locale. A locale the table does not carry answers a working formatter with
// English data rather than php's IntlException.

func init() {
	runner.RegisterArea(`Runtime\PX\Intl`, registerPhpxIntl)
}

type intlState struct {
	mu     sync.Mutex
	locale string
	code   int64
	msg    string
}

var intlStates sync.Map

func intlStateOf(rt *runner.Runtime) *intlState {
	v, _ := intlStates.LoadOrStore(rt, &intlState{locale: "en_US_POSIX"})
	return v.(*intlState)
}

func (s *intlState) errorf(code int64, msg string) {
	s.mu.Lock()
	s.code = code
	s.msg = msg
	s.mu.Unlock()
}

func (s *intlState) lastError() (int64, string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.code, s.msg
}

func (s *intlState) defaultLocale() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.locale
}

func (s *intlState) setDefaultLocale(locale string) {
	s.mu.Lock()
	s.locale = locale
	s.mu.Unlock()
}

func registerPhpxIntl(rt *runner.Runtime) {
	state := intlStateOf(rt)
	registerPhpxIntlChar(rt)
	for name, value := range map[string]any{
		"INTL_ICU_VERSION":                "76.1",
		"INTL_ICU_DATA_VERSION":           "76.1",
		"INTL_IDNA_VARIANT_2003":          int64(0),
		"INTL_IDNA_VARIANT_UTS46":         int64(1),
		"IDNA_DEFAULT":                    int64(0),
		"IDNA_ALLOW_UNASSIGNED":           int64(1),
		"IDNA_USE_STD3_RULES":             int64(2),
		"IDNA_CHECK_BIDI":                 int64(4),
		"IDNA_CHECK_CONTEXTJ":             int64(8),
		"IDNA_NONTRANSITIONAL_TO_ASCII":   int64(16),
		"IDNA_NONTRANSITIONAL_TO_UNICODE": int64(32),
		"GRAPHEME_EXTR_COUNT":             int64(0),
		"GRAPHEME_EXTR_MAXBYTES":          int64(1),
		"GRAPHEME_EXTR_MAXCHARS":          int64(2),
	} {
		rt.SetConst(name, value)
	}
	rt.RegisterConstructor("IntlException", func() *intlException { return &intlException{} })
	rt.RegisterConstructor("IntlTimeZone", intlTimeZoneConstructor(rt))
	for name, value := range intlTimeZoneConsts {
		runner.PhpxRegisterHostConst("IntlTimeZone", name, value)
	}
	rt.RegisterFunc("intl_get_error_code", func() int64 {
		code, _ := state.lastError()
		return code
	})
	rt.RegisterFunc("intl_get_error_message", func() string {
		_, msg := state.lastError()
		if msg == "" {
			return "U_ZERO_ERROR"
		}
		return msg
	})
	rt.RegisterFunc("intl_is_failure", func(code int64) bool { return code > 0 })
	rt.RegisterFunc("intl_error_name", func(code int64) string { return intlErrorName(code) })
	rt.RegisterFunc("locale_get_default", func() string { return state.defaultLocale() })
	rt.RegisterFunc("locale_set_default", func(locale string) bool {
		state.setDefaultLocale(intlCanonical(locale))
		return true
	})
	rt.RegisterFunc("idn_to_ascii", func(domain string, rest ...any) any {
		return intlIDN(domain, true)
	})
	rt.RegisterFunc("idn_to_utf8", func(domain string, rest ...any) any {
		return intlIDN(domain, false)
	})
	registerPhpxLocale(rt, state)
	registerPhpxLocaleClass(rt, state)
	registerPhpxResourceBundle(rt)
}

// intlException is php's IntlException, an Exception a formatter raises.
type intlException struct{ message string }

func (e *intlException) Error() string {
	if e.message == "" {
		return "IntlException"
	}
	return e.message
}

// intlErrorName maps an intl error code to php's U_* name.
func intlErrorName(code int64) string {
	switch code {
	case 0:
		return "U_ZERO_ERROR"
	case 1:
		return "U_ILLEGAL_ARGUMENT_ERROR"
	case 2:
		return "U_MISSING_RESOURCE_ERROR"
	case 3:
		return "U_INVALID_FORMAT_ERROR"
	case 4:
		return "U_FILE_ACCESS_ERROR"
	case 5:
		return "U_INTERNAL_PROGRAM_ERROR"
	case 6:
		return "U_MESSAGE_PARSE_ERROR"
	case 7:
		return "U_MEMORY_ALLOCATION_ERROR"
	case 8:
		return "U_INDEX_OUTOFBOUNDS_ERROR"
	case 9:
		return "U_PARSE_ERROR"
	case 10:
		return "U_INVALID_CHAR_FOUND"
	case 11:
		return "U_TRUNCATED_CHAR_FOUND"
	case 12:
		return "U_ILLEGAL_CHAR_FOUND"
	case 13:
		return "U_INVALID_TABLE_FORMAT"
	case 14:
		return "U_INVALID_TABLE_FILE"
	case 15:
		return "U_BUFFER_OVERFLOW_ERROR"
	case 16:
		return "U_UNSUPPORTED_ERROR"
	case 17:
		return "U_RESOURCE_TYPE_MISMATCH"
	case 18:
		return "U_ILLEGAL_ESCAPE_SEQUENCE"
	case 19:
		return "U_UNSUPPORTED_ESCAPE_SEQUENCE"
	case 20:
		return "U_NO_SPACE_AVAILABLE"
	}
	return "U_UNKNOWN_ERROR"
}

var intlErrorNames = map[string]int64{
	"U_ZERO_ERROR":                  0,
	"U_ILLEGAL_ARGUMENT_ERROR":      1,
	"U_MISSING_RESOURCE_ERROR":      2,
	"U_INVALID_FORMAT_ERROR":        3,
	"U_FILE_ACCESS_ERROR":           4,
	"U_INTERNAL_PROGRAM_ERROR":      5,
	"U_MESSAGE_PARSE_ERROR":         6,
	"U_MEMORY_ALLOCATION_ERROR":     7,
	"U_INDEX_OUTOFBOUNDS_ERROR":     8,
	"U_PARSE_ERROR":                 9,
	"U_INVALID_CHAR_FOUND":          10,
	"U_TRUNCATED_CHAR_FOUND":        11,
	"U_ILLEGAL_CHAR_FOUND":          12,
	"U_INVALID_TABLE_FORMAT":        13,
	"U_INVALID_TABLE_FILE":          14,
	"U_BUFFER_OVERFLOW_ERROR":       15,
	"U_UNSUPPORTED_ERROR":           16,
	"U_RESOURCE_TYPE_MISMATCH":      17,
	"U_ILLEGAL_ESCAPE_SEQUENCE":     18,
	"U_UNSUPPORTED_ESCAPE_SEQUENCE": 19,
	"U_NO_SPACE_AVAILABLE":          20,
}

var intlTimeZoneConsts = map[string]int64{
	"DISPLAY_SHORT": 1, "DISPLAY_LONG": 2,
	"TYPE_ANY": 0, "TYPE_CANONICAL": 1,
}

// intlCanonical rewrites a locale identifier to php's spelling: language
// lower case, region upper case, script title case, with any .codeset or
// @modifier suffix removed.
func intlCanonical(locale string) string {
	if i := strings.IndexAny(locale, ".@"); i >= 0 {
		locale = locale[:i]
	}
	locale = strings.ReplaceAll(locale, "-", "_")
	parts := strings.Split(locale, "_")
	for i, part := range parts {
		switch {
		case i == 0:
			parts[i] = strings.ToLower(part)
		case len(part) == 4:
			parts[i] = strings.ToUpper(part[:1]) + strings.ToLower(part[1:])
		case len(part) == 2 || len(part) == 3:
			parts[i] = strings.ToUpper(part)
		default:
			parts[i] = strings.ToUpper(part)
		}
	}
	return strings.Join(parts, "_")
}

func intlTag(locale string) language.Tag {
	tag, err := language.Parse(strings.ReplaceAll(intlCanonical(locale), "_", "-"))
	if err != nil {
		return language.AmericanEnglish
	}
	return tag
}

func intlIDN(domain string, toASCII bool) any {
	profile := idna.New(
		idna.MapForLookup(),
		idna.Transitional(false),
		idna.StrictDomainName(false),
	)
	var (
		out string
		err error
	)
	if toASCII {
		out, err = profile.ToASCII(domain)
	} else {
		out, err = profile.ToUnicode(domain)
	}
	if err != nil {
		return false
	}
	return out
}

// intlTimeZone is php's IntlTimeZone over a zone name.
type intlTimeZone struct {
	rt *runner.Runtime
	id string
}

func intlTimeZoneConstructor(rt *runner.Runtime) func(...any) *intlTimeZone {
	return func(args ...any) *intlTimeZone {
		id := "UTC"
		if len(args) > 0 {
			if name, ok := args[0].(string); ok && name != "" {
				id = name
			}
		}
		return &intlTimeZone{rt: rt, id: id}
	}
}

// GetID answers IntlTimeZone::getID().
func (z *intlTimeZone) GetID() string { return z.id }

// GetName answers IntlTimeZone::getName(), the identifier for both display types.
func (z *intlTimeZone) GetName(rest ...any) string { return z.id }

// GetRawOffset answers IntlTimeZone::getRawOffset() in milliseconds.
func (z *intlTimeZone) GetRawOffset() int64 {
	loc, err := phpxLocation(z.id)
	if err != nil {
		return 0
	}
	_, offset := time.Now().In(loc).Zone()
	return int64(offset) * 1000
}

// GetOffset answers IntlTimeZone::getOffset() for a millisecond timestamp.
func (z *intlTimeZone) GetOffset(millis int64, rest ...any) int64 {
	loc, err := phpxLocation(z.id)
	if err != nil {
		return 0
	}
	_, offset := time.UnixMilli(millis).In(loc).Zone()
	return int64(offset) * 1000
}

// ToDateTimeZone answers IntlTimeZone::toDateTimeZone().
func (z *intlTimeZone) ToDateTimeZone() *DateTimeZone {
	loc, err := phpxLocation(z.id)
	if err != nil {
		return &DateTimeZone{loc: zoneOf(z.rt)}
	}
	return &DateTimeZone{loc: loc}
}

func registerPhpxLocale(rt *runner.Runtime, state *intlState) {
	for name, value := range map[string]string{
		"ACTUAL_LOCALE": "actual_locale", "VALID_LOCALE": "valid_locale",
		"DEFAULT_LOCALE": "", "LANG_TAG": "language", "EXTLANG_TAG": "extlang",
		"SCRIPT_TAG": "script", "REGION_TAG": "region", "VARIANT_TAG": "variant",
		"GRANDFATHERED_LANG_TAG": "grandfathered", "PRIVATE_TAG": "private",
	} {
		runner.PhpxRegisterHostConst("Locale", name, value)
	}
	rt.RegisterFunc("locale_get_primary_language", func(locale string) any {
		return intlLocalePart(locale, "language")
	})
	rt.RegisterFunc("locale_get_script", func(locale string) any {
		return intlLocalePart(locale, "script")
	})
	rt.RegisterFunc("locale_get_region", func(locale string) any {
		return intlLocalePart(locale, "region")
	})
	rt.RegisterFunc("locale_get_all_variants", func(locale string) any {
		return intlLocaleVariants(locale)
	})
	rt.RegisterFunc("locale_canonicalize", func(locale string) any {
		if strings.TrimSpace(locale) == "" {
			return nil
		}
		return intlCanonical(locale)
	})
	rt.RegisterFunc("locale_parse", func(locale string) any {
		return intlLocaleParse(locale)
	})
	rt.RegisterFunc("locale_compose", func(parts any) any {
		return intlLocaleCompose(parts)
	})
	rt.RegisterFunc("locale_accept_from_http", func(header string) any {
		return intlAcceptLanguage(header)
	})
	rt.RegisterFunc("locale_get_display_name", func(locale string, rest ...any) any {
		return intlDisplayName(locale)
	})
	rt.RegisterFunc("locale_get_display_language", func(locale string, rest ...any) any {
		return intlDisplayLanguage(intlLocalePart(locale, "language"))
	})
	rt.RegisterFunc("locale_get_display_region", func(locale string, rest ...any) any {
		return intlDisplayRegion(intlLocalePart(locale, "region"))
	})
	rt.RegisterFunc("locale_filter_matches", func(_ string, _ string, _ ...any) bool { return false })
	rt.RegisterFunc("Locale::getDefault", func() string { return state.defaultLocale() })
	rt.RegisterFunc("Locale::setDefault", func(locale string) bool {
		state.setDefaultLocale(intlCanonical(locale))
		return true
	})
	rt.RegisterFunc("Locale::getPrimaryLanguage", func(locale string) any {
		return intlLocalePart(locale, "language")
	})
	rt.RegisterFunc("Locale::getScript", func(locale string) any { return intlLocalePart(locale, "script") })
	rt.RegisterFunc("Locale::getRegion", func(locale string) any { return intlLocalePart(locale, "region") })
	rt.RegisterFunc("Locale::getAllVariants", func(locale string) any { return intlLocaleVariants(locale) })
	rt.RegisterFunc("Locale::canonicalize", func(locale string) any {
		if strings.TrimSpace(locale) == "" {
			return nil
		}
		return intlCanonical(locale)
	})
	rt.RegisterFunc("Locale::parseLocale", func(locale string) any { return intlLocaleParse(locale) })
	rt.RegisterFunc("Locale::composeLocale", func(parts any) any { return intlLocaleCompose(parts) })
	rt.RegisterFunc("Locale::acceptFromHttp", func(header string) any { return intlAcceptLanguage(header) })
	rt.RegisterFunc("Locale::getDisplayName", func(locale string, rest ...any) any {
		return intlDisplayName(locale)
	})
	rt.RegisterFunc("Locale::getDisplayLanguage", func(locale string, rest ...any) any {
		return intlDisplayLanguage(intlLocalePart(locale, "language"))
	})
	rt.RegisterFunc("Locale::getDisplayRegion", func(locale string, rest ...any) any {
		return intlDisplayRegion(intlLocalePart(locale, "region"))
	})
	rt.RegisterFunc("IntlTimeZone::createTimeZone", intlTimeZoneConstructor(rt))
	rt.RegisterFunc("IntlTimeZone::fromDateTimeZone", func(zone *DateTimeZone) *intlTimeZone {
		if zone == nil || zone.loc == nil {
			return &intlTimeZone{rt: rt, id: "UTC"}
		}
		return &intlTimeZone{rt: rt, id: zone.loc.String()}
	})
}

// intlLocale is the one name formatter that answers through a class, Locale.
type intlLocale struct{ rt *runner.Runtime }

func registerPhpxLocaleClass(rt *runner.Runtime, state *intlState) {
	rt.RegisterConstructor("Locale", func() *intlLocale { return &intlLocale{rt: rt} })
}

// GetDefault answers Locale::getDefault().
func (l *intlLocale) GetDefault() string { return intlStateOf(l.rt).defaultLocale() }

// SetDefault answers Locale::setDefault().
func (l *intlLocale) SetDefault(locale string) bool {
	intlStateOf(l.rt).setDefaultLocale(intlCanonical(locale))
	return true
}

// GetPrimaryLanguage answers Locale::getPrimaryLanguage().
func (l *intlLocale) GetPrimaryLanguage(locale string) any {
	return intlLocalePart(locale, "language")
}

// GetScript answers Locale::getScript().
func (l *intlLocale) GetScript(locale string) any { return intlLocalePart(locale, "script") }

// GetRegion answers Locale::getRegion().
func (l *intlLocale) GetRegion(locale string) any { return intlLocalePart(locale, "region") }

// GetAllVariants answers Locale::getAllVariants().
func (l *intlLocale) GetAllVariants(locale string) any { return intlLocaleVariants(locale) }

// Canonicalize answers Locale::canonicalize().
func (l *intlLocale) Canonicalize(locale string) any {
	if strings.TrimSpace(locale) == "" {
		return nil
	}
	return intlCanonical(locale)
}

// GetDisplayName answers Locale::getDisplayName().
func (l *intlLocale) GetDisplayName(locale string, rest ...any) any {
	return intlDisplayName(locale)
}

// GetDisplayLanguage answers Locale::getDisplayLanguage().
func (l *intlLocale) GetDisplayLanguage(locale string, rest ...any) any {
	return intlDisplayLanguage(intlLocalePart(locale, "language"))
}

// GetDisplayRegion answers Locale::getDisplayRegion().
func (l *intlLocale) GetDisplayRegion(locale string, rest ...any) any {
	return intlDisplayRegion(intlLocalePart(locale, "region"))
}

// AcceptFromHttp answers Locale::acceptFromHttp().
func (l *intlLocale) AcceptFromHttp(header string) any { return intlAcceptLanguage(header) }

// ParseLocale answers Locale::parseLocale().
func (l *intlLocale) ParseLocale(locale string) any { return intlLocaleParse(locale) }

// ComposeLocale answers Locale::composeLocale().
func (l *intlLocale) ComposeLocale(parts any) any { return intlLocaleCompose(parts) }

func intlLocaleParts(locale string) (lang, script, region string, variants []string) {
	parts := strings.Split(intlCanonical(locale), "_")
	if len(parts) == 0 || parts[0] == "" {
		return "", "", "", nil
	}
	lang = parts[0]
	for _, part := range parts[1:] {
		switch {
		case len(part) == 4:
			script = part
		case len(part) == 2 || len(part) == 3:
			region = part
		default:
			variants = append(variants, part)
		}
	}
	return lang, script, region, variants
}

func intlLocalePart(locale, kind string) any {
	lang, script, region, _ := intlLocaleParts(locale)
	switch kind {
	case "language":
		if lang == "" {
			return nil
		}
		return lang
	case "script":
		if script == "" {
			return nil
		}
		return script
	case "region":
		if region == "" {
			return nil
		}
		return region
	}
	return nil
}

func intlLocaleVariants(locale string) any {
	_, _, _, variants := intlLocaleParts(locale)
	out := model.NewArray()
	for i, v := range variants {
		out.Set(int64(i), v)
	}
	return out
}

func intlLocaleParse(locale string) any {
	lang, script, region, variants := intlLocaleParts(locale)
	if lang == "" {
		return false
	}
	out := model.NewArray()
	out.Set("language", lang)
	if script != "" {
		out.Set("script", script)
	}
	if region != "" {
		out.Set("region", region)
	}
	for i, v := range variants {
		out.Set("variant"+strconv.Itoa(i), v)
	}
	return out
}

func intlLocaleCompose(parts any) any {
	arr, ok := parts.(*model.Array)
	if !ok {
		return nil
	}
	field := func(name string) string {
		if v, ok := arr.Get(name); ok {
			return phpval.String(v)
		}
		return ""
	}
	lang := field("language")
	if lang == "" {
		return nil
	}
	out := lang
	if s := field("script"); s != "" {
		out += "_" + s
	}
	if r := field("region"); r != "" {
		out += "_" + r
	}
	for i := 0; ; i++ {
		v := field("variant" + strconv.Itoa(i))
		if v == "" {
			break
		}
		out += "_" + v
	}
	return out
}

func intlAcceptLanguage(header string) any {
	if strings.TrimSpace(header) == "" {
		return false
	}
	tags, _, err := language.ParseAcceptLanguage(header)
	if err != nil || len(tags) == 0 {
		return false
	}
	name := strings.ReplaceAll(tags[0].String(), "-", "_")
	return intlCanonical(name)
}

var intlLanguages = map[string]string{
	"en": "English", "de": "German", "fr": "French", "es": "Spanish",
	"it": "Italian", "pt": "Portuguese", "nl": "Dutch", "sv": "Swedish",
	"nb": "Norwegian Bokmål", "nn": "Norwegian Nynorsk", "da": "Danish",
	"fi": "Finnish", "pl": "Polish", "cs": "Czech", "sk": "Slovak",
	"tr": "Turkish", "ru": "Russian", "uk": "Ukrainian", "ja": "Japanese",
	"ko": "Korean", "zh": "Chinese", "ar": "Arabic", "he": "Hebrew",
	"hi": "Hindi", "xh": "Xhosa", "af": "Afrikaans", "el": "Greek",
	"hu": "Hungarian", "ro": "Romanian", "bg": "Bulgarian", "hr": "Croatian",
	"sr": "Serbian", "sl": "Slovenian", "et": "Estonian", "lv": "Latvian",
	"lt": "Lithuanian", "th": "Thai", "vi": "Vietnamese", "id": "Indonesian",
	"ms": "Malay", "fa": "Persian", "sw": "Swahili", "zu": "Zulu",
}

var intlRegions = map[string]string{
	"US": "United States", "GB": "United Kingdom", "DE": "Germany",
	"FR": "France", "ES": "Spain", "IT": "Italy", "PT": "Portugal",
	"NL": "Netherlands", "CH": "Switzerland", "AT": "Austria",
	"BE": "Belgium", "CA": "Canada", "AU": "Australia", "NZ": "New Zealand",
	"IN": "India", "ZA": "South Africa", "BR": "Brazil", "MX": "Mexico",
	"JP": "Japan", "KR": "South Korea", "CN": "China", "TW": "Taiwan",
	"SE": "Sweden", "NO": "Norway", "DK": "Denmark", "FI": "Finland",
	"PL": "Poland", "CZ": "Czechia", "TR": "Türkiye", "RU": "Russia",
	"UA": "Ukraine", "AR": "Argentina", "CL": "Chile", "CO": "Colombia",
	"SG": "Singapore", "HK": "Hong Kong", "IE": "Ireland", "IL": "Israel",
	"AE": "United Arab Emirates", "SA": "Saudi Arabia", "EG": "Egypt",
	"NG": "Nigeria", "KE": "Kenya", "GH": "Ghana", "PH": "Philippines",
	"TH": "Thailand", "VN": "Vietnam", "ID": "Indonesia", "MY": "Malaysia",
}

func intlDisplayLanguage(lang any) any {
	name, ok := lang.(string)
	if !ok || name == "" {
		return false
	}
	if display, found := intlLanguages[name]; found {
		return display
	}
	return name
}

func intlDisplayRegion(region any) any {
	name, ok := region.(string)
	if !ok || name == "" {
		return false
	}
	if display, found := intlRegions[name]; found {
		return display
	}
	return name
}

func intlDisplayName(locale string) any {
	lang, _, region, _ := intlLocaleParts(locale)
	if lang == "" {
		return false
	}
	name := intlLanguages[lang]
	if name == "" {
		name = lang
	}
	if region != "" {
		regionName := intlRegions[region]
		if regionName == "" {
			regionName = region
		}
		return name + " (" + regionName + ")"
	}
	return name
}

// ResourceBundle is php's resource bundle handle. The fork carries php's
// locale list and answers an empty bundle otherwise: a consumer reads the
// list to membership-test a locale, which is what the applications do.
type ResourceBundle struct {
	rt     *runner.Runtime
	locale string
	code   int64
	msg    string
}

// Count answers ResourceBundle::count().
func (b *ResourceBundle) Count() int64 { return 0 }

// Get answers ResourceBundle::get() with php's missing-resource failure: null,
// and the error state the getError pair reads.
func (b *ResourceBundle) Get(index any) any {
	b.code = 2
	b.msg = fmt.Sprintf("Cannot load resource element '%v': U_MISSING_RESOURCE_ERROR", index)
	return nil
}

// GetLocales answers the instance form the class also carries.
func (b *ResourceBundle) GetLocales(bundle string) any { return intlLocaleList() }

// GetErrorCode answers ResourceBundle::getErrorCode().
func (b *ResourceBundle) GetErrorCode() int64 { return b.code }

// GetErrorMessage answers ResourceBundle::getErrorMessage().
func (b *ResourceBundle) GetErrorMessage() string {
	if b.msg == "" {
		return "U_ZERO_ERROR"
	}
	return b.msg
}

func registerPhpxResourceBundle(rt *runner.Runtime) {
	created := func(args ...any) *ResourceBundle {
		locale := intlStateOf(rt).defaultLocale()
		if len(args) > 0 {
			if name, ok := args[0].(string); ok && name != "" {
				locale = intlCanonical(name)
			}
		}
		return &ResourceBundle{rt: rt, locale: locale}
	}
	rt.RegisterConstructor("ResourceBundle", created)
	rt.RegisterFunc("ResourceBundle::create", created)
	rt.RegisterFunc("ResourceBundle::getLocales", func(_ string) any { return intlLocaleList() })
	rt.RegisterFunc("ResourceBundle::get", func(bundle *ResourceBundle, index any) any {
		return bundle.Get(index)
	})
	rt.RegisterFunc("ResourceBundle::count", func(_ *ResourceBundle) int64 { return 0 })
}

// intlLocaleList answers php's ResourceBundle::getLocales("") as an ordered
// array, so a script appends to it and membership-tests it as php's.
func intlLocaleList() *model.Array {
	out := model.NewArraySize(len(intlLocales))
	for _, locale := range intlLocales {
		out.Append(locale)
	}
	return out
}
