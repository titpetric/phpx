//go:build phpx

package runner

import (
	"io/fs"
	"strings"
	"sync"

	"github.com/titpetric/phpx/model"
	"github.com/titpetric/phpx/parser"
)

// phpxDeclMeta is what sits above a declaration in the source: its doc comment
// and the attribute groups, as written.
type phpxDeclMeta struct {
	Doc    string
	Groups []string // the text between #[ and ], one entry per group
}

// phpxParamMeta is what sits above one parameter of a declaration: its
// attribute groups, as written.
type phpxParamMeta struct {
	Groups []string
}

// phpxSourceMeta is a file read once for the metadata Reflection exposes. The
// lexer drops comments and attributes, so this scans the text itself. Keys are
// "Class", "Class::method", "Class::$property" and a function's name.
type phpxSourceMeta struct {
	Namespace string
	Uses      map[string]string
	Decls     map[string]phpxDeclMeta
	Params    map[string][]phpxParamMeta
}

var phpxMetaCache sync.Map // file -> *phpxSourceMeta

// merge folds other's declarations and imports into m. Two eval() calls at one
// site report the same file name, so each one's metadata joins the last.
func (m *phpxSourceMeta) merge(other *phpxSourceMeta) {
	for key, decl := range other.Decls {
		m.Decls[key] = decl
	}
	for key, params := range other.Params {
		m.Params[key] = params
	}
	for name, full := range other.Uses {
		if _, ok := m.Uses[name]; !ok {
			m.Uses[name] = full
		}
	}
}

// PhpxSourceMeta reads and scans file, which is a path as a declaration
// recorded it. It answers nil for a file the runtime cannot read.
func (rt *Runtime) PhpxSourceMeta(file string) *phpxSourceMeta {
	if file == "" || strings.HasPrefix(file, "phpx:") {
		return nil
	}
	// eval() ran code no file holds; the metadata the call site scanned is it.
	// Every eval at one call site shares the file name php gives, so the
	// entries are merged as they arrive.
	if meta, ok := rt.evalMeta[file].(*phpxSourceMeta); ok {
		return meta
	}
	if rt.opts.RootFS == nil {
		return nil
	}
	if v, ok := phpxMetaCache.Load(file); ok {
		return v.(*phpxSourceMeta)
	}
	b, err := fs.ReadFile(rt.opts.RootFS, rt.resolveFSPath(file))
	if err != nil {
		return nil
	}
	meta := phpxScanSource(string(b))
	phpxMetaCache.Store(file, meta)
	return meta
}

// phpxScanSource finds each class-like, method and property declaration and
// the doc comment and attributes written ahead of it.
func phpxScanSource(src string) *phpxSourceMeta {
	meta := &phpxSourceMeta{Uses: map[string]string{}, Decls: map[string]phpxDeclMeta{}, Params: map[string][]phpxParamMeta{}}
	var (
		doc, class string
		groups     []string
		depth      int
		classDepth = -1
		i          = 0
	)
	n := len(src)
	skipString := func(q byte) {
		i++
		for i < n && src[i] != q {
			if src[i] == '\\' {
				i++
			}
			i++
		}
		i++
	}
	for i < n {
		c := src[i]
		switch {
		case c == '/' && i+1 < n && src[i+1] == '/' || c == '#' && !(i+1 < n && src[i+1] == '['):
			for i < n && src[i] != '\n' {
				i++
			}
		case c == '/' && i+1 < n && src[i+1] == '*':
			end := strings.Index(src[i+2:], "*/")
			if end < 0 {
				i = n
				break
			}
			text := src[i : i+2+end+2]
			if strings.HasPrefix(text, "/**") {
				doc = text
			}
			i += 2 + end + 2
		case c == '#' && i+1 < n && src[i+1] == '[':
			text, end := phpxScanAttrGroup(src, i)
			groups = append(groups, text)
			i = end
		case c == '\'' || c == '"':
			skipString(c)
		case c == '<' && strings.HasPrefix(src[i:], "<<<"):
			i = phpxSkipHeredoc(src, i)
		case c == '{':
			depth++
			i++
			groups, doc = nil, ""
		case c == '}':
			depth--
			if classDepth >= 0 && depth <= classDepth {
				class, classDepth = "", -1
			}
			i++
			groups, doc = nil, ""
		case c == ';':
			i++
			groups, doc = nil, ""
		case c == '$' && class != "" && depth == classDepth+1 && i+1 < n && phpxIdentByte(src[i+1]):
			j := i + 1
			for j < n && phpxIdentByte(src[j]) {
				j++
			}
			if len(groups) > 0 || doc != "" {
				meta.Decls[class+"::$"+src[i+1:j]] = phpxDeclMeta{Doc: doc, Groups: groups}
			}
			groups, doc = nil, ""
			i = j
		case phpxIdentByte(c):
			j := i
			for j < n && (phpxIdentByte(src[j]) || src[j] == '\\') {
				j++
			}
			word := src[i:j]
			i = j
			switch strings.ToLower(word) {
			case "namespace":
				if depth == 0 {
					meta.Namespace = phpxNextName(src, &i)
					groups, doc = nil, ""
				}
			case "use":
				if depth == 0 {
					phpxScanUse(src, &i, meta)
					groups, doc = nil, ""
				}
			case "class", "interface", "trait", "enum":
				if prev := strings.TrimSpace(src[max(0, i-len(word)-3) : i-len(word)]); strings.HasSuffix(prev, "::") || strings.HasSuffix(prev, "->") {
					break
				}
				name := phpxNextName(src, &i)
				if name == "" || depth != 0 {
					break
				}
				class, classDepth = name, depth
				if len(groups) > 0 || doc != "" {
					meta.Decls[class] = phpxDeclMeta{Doc: doc, Groups: groups}
				}
				groups, doc = nil, ""
			case "function":
				if class != "" && depth != classDepth+1 || class == "" && depth != 0 {
					break
				}
				for i < n && (src[i] == ' ' || src[i] == '\t' || src[i] == '&' || src[i] == '\n') {
					i++
				}
				name := phpxNextName(src, &i)
				if name == "" {
					groups, doc = nil, ""
					break
				}
				key := name
				if class != "" {
					key = class + "::" + name
				}
				if len(groups) > 0 || doc != "" {
					meta.Decls[key] = phpxDeclMeta{Doc: doc, Groups: groups}
				}
				groups, doc = nil, ""
				// The parameter list is scanned for the attributes a
				// ReflectionParameter reports. Reading past it also keeps the
				// defaults it holds out of the declaration scan.
				for i < n && (src[i] == ' ' || src[i] == '\t' || src[i] == '\n' || src[i] == '\r') {
					i++
				}
				if i < n && src[i] == '(' {
					params, end := phpxScanParams(src, i)
					if phpxParamsHaveAttributes(params) {
						meta.Params[key] = params
					}
					i = end
				}
			}
		default:
			i++
		}
	}
	return meta
}

func phpxIdentByte(c byte) bool {
	return c == '_' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c >= 0x80
}

// phpxScanAttrGroup reads the attribute group that opens at i (a "#[") and
// answers its text and the offset just past the closing bracket.
func phpxScanAttrGroup(src string, i int) (string, int) {
	n := len(src)
	start := i + 2
	level := 1
	i += 2
	for i < n && level > 0 {
		switch src[i] {
		case '[':
			level++
		case ']':
			level--
		case '\'', '"':
			q := src[i]
			i++
			for i < n && src[i] != q {
				if src[i] == '\\' {
					i++
				}
				i++
			}
		case '/':
			// A comment is prose: an apostrophe or bracket in it is not a
			// string or a nested group.
			if i+1 < n && src[i+1] == '/' {
				for i < n && src[i] != '\n' {
					i++
				}
				continue
			}
			if i+1 < n && src[i+1] == '*' {
				end := strings.Index(src[i+2:], "*/")
				if end < 0 {
					return src[start:n], n
				}
				i += 2 + end + 2
				continue
			}
		case '#':
			if !(i+1 < n && src[i+1] == '[') {
				for i < n && src[i] != '\n' {
					i++
				}
				continue
			}
		}
		i++
	}
	return src[start:max(start, i-1)], i
}

// phpxScanParams reads the parameter list that opens at i and answers the
// attributes of each parameter and the offset just past the closing paren.
func phpxScanParams(src string, i int) ([]phpxParamMeta, int) {
	var params []phpxParamMeta
	var groups []string
	depth := 0
	n := len(src)
	flush := func() {
		params = append(params, phpxParamMeta{Groups: groups})
		groups = nil
	}
	for i++; i < n; i++ {
		switch c := src[i]; {
		case c == '\'' || c == '"':
			q := c
			i++
			for i < n && src[i] != q {
				if src[i] == '\\' {
					i++
				}
				i++
			}
		case c == '/' && i+1 < n && src[i+1] == '/', c == '#' && !(i+1 < n && src[i+1] == '['):
			for i < n && src[i] != '\n' {
				i++
			}
		case c == '/' && i+1 < n && src[i+1] == '*':
			if end := strings.Index(src[i+2:], "*/"); end >= 0 {
				i += 2 + end + 2 - 1
			} else {
				i = n
			}
		case c == '#' && i+1 < n && src[i+1] == '[':
			text, end := phpxScanAttrGroup(src, i)
			groups = append(groups, text)
			i = end - 1
		case c == '(' || c == '[' || c == '{':
			depth++
		case c == ']' || c == '}':
			depth--
		case c == ')':
			if depth == 0 {
				flush()
				return params, i + 1
			}
			depth--
		case c == ',':
			if depth == 0 {
				flush()
			}
		}
	}
	return params, n
}

// phpxParamsHaveAttributes reports whether any parameter carries an attribute.
func phpxParamsHaveAttributes(params []phpxParamMeta) bool {
	for _, p := range params {
		if len(p.Groups) > 0 {
			return true
		}
	}
	return false
}

// phpxNextName reads the next name after whitespace and advances past it.
func phpxNextName(src string, i *int) string {
	for *i < len(src) && (src[*i] == ' ' || src[*i] == '\t' || src[*i] == '\n' || src[*i] == '\r') {
		*i++
	}
	j := *i
	for j < len(src) && (phpxIdentByte(src[j]) || src[j] == '\\') {
		j++
	}
	name := src[*i:j]
	*i = j
	return name
}

// phpxScanUse records the class imports of one `use` statement.
func phpxScanUse(src string, i *int, meta *phpxSourceMeta) {
	end := strings.IndexByte(src[*i:], ';')
	if end < 0 {
		return
	}
	stmt := strings.TrimSpace(src[*i : *i+end])
	*i += end + 1
	if strings.HasPrefix(stmt, "function ") || strings.HasPrefix(stmt, "const ") {
		return
	}
	prefix, group, isGroup := strings.Cut(stmt, "{")
	if isGroup {
		for _, part := range strings.Split(strings.TrimSuffix(strings.TrimSpace(group), "}"), ",") {
			phpxAddUse(meta, strings.TrimSpace(prefix)+strings.TrimSpace(part))
		}
		return
	}
	for _, part := range strings.Split(stmt, ",") {
		phpxAddUse(meta, strings.TrimSpace(part))
	}
}

func phpxAddUse(meta *phpxSourceMeta, entry string) {
	entry = strings.TrimPrefix(strings.TrimSpace(entry), "\\")
	alias := entry
	if lower := strings.ToLower(entry); strings.Contains(lower, " as ") {
		at := strings.Index(lower, " as ")
		alias = strings.TrimSpace(entry[at+4:])
		entry = strings.TrimSpace(entry[:at])
	} else if i := strings.LastIndexByte(entry, '\\'); i >= 0 {
		alias = entry[i+1:]
	}
	meta.Uses[alias] = entry
}

// resolve turns a name written in the file into the class it names.
func (m *phpxSourceMeta) resolve(name string) string {
	if strings.HasPrefix(name, "\\") {
		return name[1:]
	}
	head, rest, _ := strings.Cut(name, "\\")
	if full, ok := m.Uses[head]; ok {
		if rest == "" {
			return full
		}
		return full + "\\" + rest
	}
	if m.Namespace != "" {
		return m.Namespace + "\\" + name
	}
	return name
}

// PhpxAttributes lists the attributes and the doc comment above the member key
// ("Class", "Class::method", "Class::$property") of a class declared in file,
// as [[name, "args source"], ...] and the doc text or false.
func (rt *Runtime) PhpxAttributes(file, key string) (attrs *model.Array, doc any) {
	attrs, doc = model.NewArray(), false
	meta := rt.PhpxSourceMeta(file)
	if meta == nil {
		return attrs, doc
	}
	short := key
	if i := strings.LastIndexByte(key, '\\'); i >= 0 {
		short = key[i+1:]
	}
	decl, ok := meta.Decls[short]
	if !ok {
		return attrs, doc
	}
	if decl.Doc != "" {
		doc = decl.Doc
	}
	return phpxAttrPairs(meta, decl.Groups), doc
}

// PhpxParamAttributes lists the attributes above parameter position of the
// function or method key ("Class::method" or "function") declared in file.
func (rt *Runtime) PhpxParamAttributes(file, key string, position int) *model.Array {
	attrs := model.NewArray()
	meta := rt.PhpxSourceMeta(file)
	if meta == nil {
		return attrs
	}
	params, ok := phpxParamMetaFor(meta, key)
	if !ok || position < 0 || position >= len(params) {
		return attrs
	}
	return phpxAttrPairs(meta, params[position].Groups)
}

// phpxParamMetaFor finds the parameter list of a declaration key. A trait
// method is declared under the trait's name in the trait's file, while the
// hoisted method keeps that file and is asked about under the using class;
// the method name alone names it there.
func phpxParamMetaFor(meta *phpxSourceMeta, key string) ([]phpxParamMeta, bool) {
	short := key
	if i := strings.LastIndexByte(key, '\\'); i >= 0 {
		short = key[i+1:]
	}
	if params, ok := meta.Params[short]; ok {
		return params, true
	}
	at := strings.LastIndex(short, "::")
	if at < 0 {
		return nil, false
	}
	suffix := strings.ToLower(short[at:])
	var found []phpxParamMeta
	matches := 0
	for name, params := range meta.Params {
		if strings.HasSuffix(strings.ToLower(name), suffix) {
			found = params
			matches++
		}
	}
	if matches == 1 {
		return found, true
	}
	return nil, false
}

// phpxAttrPairs answers the attributes of the written groups as
// [[name, "args source"], ...].
func phpxAttrPairs(meta *phpxSourceMeta, groups []string) *model.Array {
	attrs := model.NewArray()
	for _, group := range groups {
		for _, one := range phpxSplitTop(group) {
			one = strings.TrimSpace(one)
			if one == "" {
				continue
			}
			name, args := one, ""
			if p := strings.IndexByte(one, '('); p >= 0 {
				name, args = strings.TrimSpace(one[:p]), strings.TrimSuffix(strings.TrimSpace(one[p+1:]), ")")
			}
			pair := model.NewArray()
			pair.Append(meta.resolve(name))
			pair.Append(args)
			attrs.Append(pair)
		}
	}
	return attrs
}

// phpxParamNames answers the resolved attribute names above parameter position
// of the key declared in file.
func (rt *Runtime) phpxParamNames(file, key string, position int) []string {
	meta := rt.PhpxSourceMeta(file)
	if meta == nil {
		return nil
	}
	params, ok := phpxParamMetaFor(meta, key)
	if !ok || position < 0 || position >= len(params) {
		return nil
	}
	pairs := phpxAttrPairs(meta, params[position].Groups)
	var names []string
	pairs.Range(func(_, pair any) bool {
		if p, ok := pair.(*model.Array); ok {
			p.Range(func(_, name any) bool {
				if s, ok := name.(string); ok {
					names = append(names, s)
				}
				return false
			})
		}
		return true
	})
	return names
}

// phpxSplitTop splits s at the commas that sit outside brackets and quotes.
func phpxSplitTop(s string) []string {
	var parts []string
	level, start := 0, 0
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '(', '[', '{':
			level++
		case ')', ']', '}':
			level--
		case '\'', '"':
			q := s[i]
			i++
			for i < len(s) && s[i] != q {
				if s[i] == '\\' {
					i++
				}
				i++
			}
		case '/':
			if i+1 < len(s) && s[i+1] == '/' {
				for i < len(s) && s[i] != '\n' {
					i++
				}
			} else if i+1 < len(s) && s[i+1] == '*' {
				if end := strings.Index(s[i+2:], "*/"); end >= 0 {
					i += 2 + end + 2 - 1
				} else {
					i = len(s)
				}
			}
		case '#':
			if !(i+1 < len(s) && s[i+1] == '[') {
				for i < len(s) && s[i] != '\n' {
					i++
				}
			}
		case ',':
			if level == 0 {
				parts = append(parts, s[start:i])
				start = i + 1
			}
		}
	}
	return append(parts, s[start:])
}

// PhpxAttributeArguments evaluates the argument list of an attribute, written
// in file and in class, as the array of its positional values.
func (rt *Runtime) PhpxAttributeArguments(file, class, args string) (any, error) {
	out := model.NewArray()
	if strings.TrimSpace(args) == "" {
		return out, nil
	}
	meta := rt.PhpxSourceMeta(file)
	var head strings.Builder
	head.WriteString("<?php ")
	if meta != nil && meta.Namespace != "" {
		head.WriteString("namespace " + meta.Namespace + "; ")
	}
	if meta != nil {
		for alias, full := range meta.Uses {
			head.WriteString("use " + full + " as " + alias + "; ")
		}
	}
	prog, err := parser.ParseFile("attribute", head.String()+"return ["+phpxNamedToKeys(args)+"];")
	if err != nil {
		return out, nil
	}
	scope := rt.newScope()
	if class != "" {
		scope.Set("__class__", rt.boxed(class))
	}
	for _, st := range prog.Stmts {
		if ret, ok := st.(*model.Return); ok && ret.Value != nil {
			return rt.Eval(ret.Value, scope)
		}
	}
	return out, nil
}

// phpxNamedToKeys rewrites an argument list into array items: `a, name: b`
// becomes `a, 'name' => b`, so the named arguments of an attribute keep their
// names in the array getArguments() answers.
func phpxNamedToKeys(args string) string {
	parts := phpxSplitTop(args)
	for i, part := range parts {
		part = phpxStripComments(part)
		parts[i] = part
		trimmed := strings.TrimSpace(part)
		j := 0
		for j < len(trimmed) && phpxIdentByte(trimmed[j]) {
			j++
		}
		if j > 0 && j < len(trimmed) && !(trimmed[0] >= '0' && trimmed[0] <= '9') {
			rest := strings.TrimLeft(trimmed[j:], " \t")
			if strings.HasPrefix(rest, ":") && !strings.HasPrefix(rest, "::") {
				parts[i] = "'" + trimmed[:j] + "' => " + strings.TrimSpace(rest[1:])
			}
		}
	}
	return strings.Join(parts, ",")
}

// phpxStripComments drops the comments of an argument list, which carry no
// value, while leaving the text inside a string alone.
func phpxStripComments(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c == '\'' || c == '"':
			q := c
			b.WriteByte(c)
			i++
			for i < len(s) && s[i] != q {
				if s[i] == '\\' && i+1 < len(s) {
					b.WriteByte(s[i])
					i++
				}
				b.WriteByte(s[i])
				i++
			}
			if i < len(s) {
				b.WriteByte(s[i])
			}
		case c == '/' && i+1 < len(s) && s[i+1] == '/', c == '#' && !(i+1 < len(s) && s[i+1] == '['):
			for i < len(s) && s[i] != '\n' {
				i++
			}
			b.WriteByte(' ')
		case c == '/' && i+1 < len(s) && s[i+1] == '*':
			if end := strings.Index(s[i+2:], "*/"); end >= 0 {
				i += 2 + end + 2 - 1
			} else {
				i = len(s)
			}
			b.WriteByte(' ')
		default:
			b.WriteByte(c)
		}
	}
	return b.String()
}

// phpxSkipHeredoc answers the offset just past the heredoc or nowdoc that opens
// at i, so the braces and hashes written inside it are text.
func phpxSkipHeredoc(src string, i int) int {
	j := i + 3
	for j < len(src) && (src[j] == ' ' || src[j] == '\t') {
		j++
	}
	if j < len(src) && (src[j] == '\'' || src[j] == '"') {
		j++
	}
	start := j
	for j < len(src) && phpxIdentByte(src[j]) {
		j++
	}
	label := src[start:j]
	if label == "" {
		return i + 3
	}
	for {
		nl := strings.IndexByte(src[j:], '\n')
		if nl < 0 {
			return len(src)
		}
		j += nl + 1
		line := strings.TrimLeft(src[j:], " \t")
		if strings.HasPrefix(line, label) && (len(line) == len(label) || !phpxIdentByte(line[len(label)])) {
			return j + (len(src[j:]) - len(line)) + len(label)
		}
	}
}
