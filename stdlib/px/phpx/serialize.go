//go:build phpx

package phpx

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/titpetric/phpx/model"
	"github.com/titpetric/phpx/modelutil"
	"github.com/titpetric/phpx/runner"
)

func init() {
	runner.RegisterArea(`Runtime\PX\Serialize`, registerPhpxSerialize)
}

// registerPhpxSerialize installs serialize() and unserialize() for scalars,
// arrays and objects, in php's text format. A property's key carries the
// visibility php writes into it: a public name as it is, a protected one as
// "\0*\0name" and a private one as "\0Class\0name".
func registerPhpxSerialize(rt *runner.Runtime) {
	rt.RegisterFunc("serialize", func(v any) string {
		var b strings.Builder
		phpxSerialize(rt, &b, v)
		return b.String()
	})
	rt.RegisterFunc("unserialize", func(data string, options ...any) (any, error) {
		allowed := phpxAllowedClasses(options)
		v, _, err := phpxUnserialize(rt, data, allowed)
		if err != nil {
			// A throwable raised inside __unserialize reaches the caller; a
			// payload that does not parse answers false, as php does.
			if _, isThrowable := err.(runner.Throwable); isThrowable {
				return nil, err
			}
			return false, nil
		}
		return v, nil
	})
}

// phpxAllowedClasses reads the allowed_classes option of unserialize(): nil
// means every class, false means none, and an array names the classes allowed.
func phpxAllowedClasses(options []any) map[string]bool {
	if len(options) == 0 {
		return nil
	}
	opts, ok := options[0].(*model.Array)
	if !ok {
		return nil
	}
	v, ok := opts.Get("allowed_classes")
	if !ok {
		return nil
	}
	if b, isBool := v.(bool); isBool {
		if b {
			return nil
		}
		return map[string]bool{}
	}
	set := map[string]bool{}
	if arr, isArr := v.(*model.Array); isArr {
		arr.Range(func(_, name any) bool {
			if s, isStr := name.(string); isStr {
				set[strings.ToLower(strings.TrimPrefix(s, "\\"))] = true
			}
			return true
		})
	}
	return set
}

// phpxAllowed reports whether a class may be built: the option absent allows
// every class, and a leading backslash names the same class as the bare name.
func phpxAllowed(allowed map[string]bool, class string) bool {
	if allowed == nil {
		return true
	}
	return allowed[strings.ToLower(strings.TrimPrefix(class, "\\"))]
}

func phpxSerialize(rt *runner.Runtime, b *strings.Builder, v any) {
	switch t := v.(type) {
	case nil:
		b.WriteString("N;")
	case bool:
		if t {
			b.WriteString("b:1;")
		} else {
			b.WriteString("b:0;")
		}
	case int64:
		fmt.Fprintf(b, "i:%d;", t)
	case int:
		fmt.Fprintf(b, "i:%d;", t)
	case float64:
		b.WriteString("d:" + strconv.FormatFloat(t, 'g', 17, 64) + ";")
	case string:
		fmt.Fprintf(b, "s:%d:\"%s\";", len(t), t)
	case *model.Array:
		fmt.Fprintf(b, "a:%d:{", t.Len())
		t.Range(func(k, val any) bool {
			phpxSerialize(rt, b, k)
			phpxSerialize(rt, b, val)
			return true
		})
		b.WriteString("}")
	case *model.Object:
		name := ""
		if t.Class != nil {
			name = t.Class.Name
		}
		// An enum case is one value per class and name, and php writes it as
		// E:<len>:"Class:Case" so unserialize answers that same case.
		if enum, caseName, ok := phpxEnumCase(t); ok {
			body := enum + ":" + caseName
			fmt.Fprintf(b, "E:%d:\"%s\";", len(body), body)
			return
		}
		// A class with __serialize answers the array php writes in place of
		// its properties, which is how a class hides what it holds.
		if rt.MethodExists(name, "__serialize") {
			if data, found, err := rt.PhpxCallMethod(t, "__serialize"); found && err == nil {
				n, _ := modelutil.LenValues(data)
				fmt.Fprintf(b, "O:%d:\"%s\":%d:{", len(name), name, n)
				modelutil.RangeValues(data, func(k, val any) bool {
					phpxSerialize(rt, b, k)
					phpxSerialize(rt, b, val)
					return true
				})
				b.WriteString("}")
				return
			}
		}
		fmt.Fprintf(b, "O:%d:\"%s\":%d:{", len(name), name, t.Len())
		t.Range(func(prop string, val any) bool {
			phpxSerialize(rt, b, phpxSerializedKey(rt, name, prop))
			phpxSerialize(rt, b, val)
			return true
		})
		b.WriteString("}")
	default:
		// A binding returns a list as a Go slice or map beside the
		// *model.Array an array literal builds, and php writes one form for
		// both.
		if modelutil.IsCollection(v) {
			n, _ := modelutil.LenValues(v)
			fmt.Fprintf(b, "a:%d:{", n)
			modelutil.RangeValues(v, func(k, val any) bool {
				phpxSerialize(rt, b, k)
				phpxSerialize(rt, b, val)
				return true
			})
			b.WriteString("}")
			return
		}
		b.WriteString("N;")
	}
}

// phpxSerializedKey spells a property name the way php's object format does.
// A hidden shadow slot already holds the mangled key; a declared non-public
// property is mangled now.
func phpxSerializedKey(rt *runner.Runtime, class, name string) string {
	if len(name) > 0 && name[0] == 0 {
		return name
	}
	field, ok := rt.PhpxClassField(class, name)
	if !ok {
		return name
	}
	switch field.Visibility {
	case "private":
		return "\x00" + class + "\x00" + name
	case "protected":
		return "\x00*\x00" + name
	}
	return name
}

// phpxEnumCase reports an enum case's class and name, the pair php writes in
// its E: format. A class the parser lowered from `enum` implements UnitEnum.
func phpxEnumCase(obj *model.Object) (string, string, bool) {
	if obj == nil || obj.Class == nil {
		return "", "", false
	}
	enum := false
	for _, name := range obj.Class.Implements {
		if name == "unitenum" {
			enum = true
			break
		}
	}
	if !enum {
		return "", "", false
	}
	caseName, ok := obj.Props["name"].(string)
	if !ok {
		return "", "", false
	}
	return obj.Class.Name, caseName, true
}

func phpxUnserialize(rt *runner.Runtime, s string, allowed map[string]bool) (any, string, error) {
	if s == "" {
		return nil, "", fmt.Errorf("empty")
	}
	switch s[0] {
	case 'N':
		return nil, strings.TrimPrefix(s[1:], ";"), nil
	case 'b', 'i', 'd':
		end := strings.IndexByte(s, ';')
		if end < 0 || len(s) < 3 {
			return nil, "", fmt.Errorf("bad")
		}
		body := s[2:end]
		rest := s[end+1:]
		switch s[0] {
		case 'b':
			return body == "1", rest, nil
		case 'i':
			n, err := strconv.ParseInt(body, 10, 64)
			return n, rest, err
		default:
			f, err := strconv.ParseFloat(body, 64)
			return f, rest, err
		}
	case 's':
		value, rest, err := phpxSerializedString(s)
		return value, rest, err
	case 'a':
		colon := strings.IndexByte(s[2:], ':')
		if colon < 0 {
			return nil, "", fmt.Errorf("bad")
		}
		n, err := strconv.Atoi(s[2 : 2+colon])
		if err != nil {
			return nil, "", fmt.Errorf("bad")
		}
		rest := s[2+colon+2:]
		out := model.NewArraySize(n)
		for i := 0; i < n; i++ {
			var k, v any
			if k, rest, err = phpxUnserialize(rt, rest, allowed); err != nil {
				return nil, "", err
			}
			if v, rest, err = phpxUnserialize(rt, rest, allowed); err != nil {
				return nil, "", err
			}
			out.Set(k, v)
		}
		return out, strings.TrimPrefix(rest, "}"), nil
	case 'O':
		return phpxUnserializeObject(rt, s, allowed)
	case 'E':
		// E:<len>:"Class:Case"; reads as a string body and names one case.
		body, rest, err := phpxSerializedString("s" + s[1:])
		if err != nil {
			return nil, "", err
		}
		text, _ := body.(string)
		split := strings.LastIndexByte(text, ':')
		if split < 0 {
			return nil, "", fmt.Errorf("bad enum")
		}
		class, caseName := text[:split], text[split+1:]
		if !phpxAllowed(allowed, class) {
			obj := model.NewObject(&model.Class{Name: "__PHP_Incomplete_Class"})
			obj.SetProp("__PHP_Incomplete_Class_Name", class)
			return obj, rest, nil
		}
		v, err := rt.PhpxClassConst(class, caseName)
		if err != nil {
			return nil, "", err
		}
		return v, rest, nil
	}
	return nil, "", fmt.Errorf("unsupported")
}

// phpxSerializedString reads `s:<len>:"<bytes>";`, where len counts bytes and
// the value may hold any byte, a mangled property name's NUL included.
func phpxSerializedString(s string) (any, string, error) {
	colon := strings.IndexByte(s[2:], ':')
	if colon < 0 {
		return nil, "", fmt.Errorf("bad")
	}
	n, err := strconv.Atoi(s[2 : 2+colon])
	start := 2 + colon + 2
	if err != nil || start+n+2 > len(s) {
		return nil, "", fmt.Errorf("bad")
	}
	return s[start : start+n], s[start+n+2:], nil
}

// phpxUnserializeObject reads `O:<len>:"<class>":<count>:{...}` and builds the
// instance without running a constructor, the way php does. A class outside
// allowed_classes becomes __PHP_Incomplete_Class.
func phpxUnserializeObject(rt *runner.Runtime, s string, allowed map[string]bool) (any, string, error) {
	colon := strings.IndexByte(s[2:], ':')
	if colon < 0 {
		return nil, "", fmt.Errorf("bad")
	}
	nameLen, err := strconv.Atoi(s[2 : 2+colon])
	if err != nil {
		return nil, "", fmt.Errorf("bad")
	}
	// O:<len>:"<class>":<count>:{...}: the colon IndexByte found ends the
	// length, so the quote that opens the class name is the next byte.
	rest := s[2+colon+1:]
	if len(rest) < nameLen+4 || rest[0] != '"' {
		return nil, "", fmt.Errorf("bad")
	}
	class := rest[1 : 1+nameLen]
	rest = rest[1+nameLen:]
	if !strings.HasPrefix(rest, "\":") {
		return nil, "", fmt.Errorf("bad")
	}
	rest = rest[2:]
	countEnd := strings.IndexByte(rest, ':')
	if countEnd < 0 {
		return nil, "", fmt.Errorf("bad")
	}
	count, err := strconv.Atoi(rest[:countEnd])
	if err != nil || count < 0 {
		return nil, "", fmt.Errorf("bad")
	}
	rest = rest[countEnd+1:]
	if !strings.HasPrefix(rest, "{") {
		return nil, "", fmt.Errorf("bad")
	}
	rest = rest[1:]

	var obj *model.Object
	if phpxAllowed(allowed, class) {
		v, err := rt.PhpxNewWithoutConstructor(class)
		if err != nil {
			return nil, "", err
		}
		obj, _ = v.(*model.Object)
	}
	if obj == nil {
		obj = model.NewObject(&model.Class{Name: "__PHP_Incomplete_Class"})
		obj.SetProp("__PHP_Incomplete_Class_Name", class)
	}
	data := model.NewArraySize(count)
	for i := 0; i < count; i++ {
		var key, value any
		if key, rest, err = phpxUnserialize(rt, rest, allowed); err != nil {
			return nil, "", err
		}
		if value, rest, err = phpxUnserialize(rt, rest, allowed); err != nil {
			return nil, "", err
		}
		name, isStr := key.(string)
		if !isStr {
			continue
		}
		data.Set(name, value)
	}
	rest = strings.TrimPrefix(rest, "}")
	if obj.Class.Name == "__PHP_Incomplete_Class" {
		return obj, rest, nil
	}
	// A class with __unserialize takes the array the payload held and runs
	// the check it wrote; its properties are not restored behind its back.
	if rt.MethodExists(class, "__unserialize") {
		if _, found, err := rt.PhpxCallMethod(obj, "__unserialize", data); found {
			if err != nil {
				return nil, "", err
			}
			return obj, rest, nil
		}
	}
	data.Range(func(name, value any) bool {
		if s, ok := name.(string); ok {
			obj.SetProp(phpxPropertyName(class, s), value)
		}
		return true
	})
	return obj, rest, nil
}

// phpxPropertyName strips php's visibility mangling, so a private property is
// stored under the name the runtime reads it by. An ancestor's shadow slot
// keeps its mangled key, which is the slot the runtime keeps it in.
func phpxPropertyName(class, name string) string {
	if len(name) == 0 || name[0] != 0 {
		return name
	}
	parts := strings.SplitN(name, "\x00", 3)
	if len(parts) != 3 {
		return name
	}
	if parts[1] == class || parts[1] == "*" {
		return parts[2]
	}
	return name
}
