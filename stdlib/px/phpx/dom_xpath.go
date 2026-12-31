//go:build phpx

package phpx

import (
	"sort"
	"strconv"
	"strings"
)

// DOMXPath runs the query subset the XML readers of a test runner issue: a
// path of child and descendant steps, an attribute predicate, a position and
// the node test functions. Everything else answers an empty list, which is
// what a reader sees for a part of its document that is absent.

// DOMXPath is `new DOMXPath($document)`.
type DOMXPath struct {
	Document *DOMDocument
	// Namespaces holds the prefixes registerNamespace records. The query
	// subset matches element names as written, so a prefix is a name a
	// caller can already spell; the map keeps what a reader asked for.
	Namespaces map[string]string
}

// RegisterNamespace records a prefix and answers true, as php does.
func (x *DOMXPath) RegisterNamespace(prefix, uri string) bool {
	if x.Namespaces == nil {
		x.Namespaces = map[string]string{}
	}
	x.Namespaces[prefix] = uri
	return true
}

// RegisterPhpFunctions accepts php's function registration. The query subset
// this runtime answers calls no php function, so the registration is kept only
// as an accepted call.
func (x *DOMXPath) RegisterPhpFunctions(_ ...any) {}

func init() {
	// The XML parse reads documents; the class is the one call site.
}

// Query answers the nodes the expression selects.
func (x *DOMXPath) Query(expression string, context ...any) *DOMNodeList {
	out := &DOMNodeList{}
	doc := x.Document
	if doc == nil || doc.root == nil {
		return out
	}
	var start []*domNode
	if len(context) > 0 && context[0] != nil {
		if n := nodeOf(context[0]); n != nil {
			start = []*domNode{n}
		}
	} else if doc.DocumentElement != nil {
		if n := nodeOf(doc.DocumentElement); n != nil {
			start = []*domNode{n}
		}
	}
	order := map[*domNode]int{}
	index := 0
	var number func(*domNode)
	number = func(n *domNode) {
		order[n] = index
		index++
		for _, child := range n.children {
			if c := nodeOf(child); c != nil {
				number(c)
			}
		}
	}
	number(doc.root)
	seen := map[*domNode]bool{}
	var found []*domNode
	for _, n := range evalXPath(expression, start, doc.root) {
		if seen[n] || n.self == nil {
			continue
		}
		seen[n] = true
		found = append(found, n)
	}
	// XPath answers its nodes in document order, however the steps reached
	// them: a descendant step selects children of each node in turn.
	sort.SliceStable(found, func(i, j int) bool { return order[found[i]] < order[found[j]] })
	for _, n := range found {
		out.items = append(out.items, n.self)
	}
	out.Length = int64(len(out.items))
	return out
}

// GetIterator answers IteratorAggregate::getIterator(); the list itself is the
// iterator Symfony's HtmlSanitizer walks through attributes.
func (l *DOMNodeList) GetIterator() any {
	l.pos = 0
	return l
}

// Rewind starts a foreach over the list.
func (l *DOMNodeList) Rewind() error { l.pos = 0; return nil }

// Valid reports whether the cursor has a node.
func (l *DOMNodeList) Valid() (bool, error) { return l != nil && l.pos < len(l.items), nil }

// Current answers the node at the cursor.
func (l *DOMNodeList) Current() (any, error) { return l.items[l.pos], nil }

// Key answers the cursor position, as php numbers a list.
func (l *DOMNodeList) Key() (any, error) { return int64(l.pos), nil }

// Next advances the cursor.
func (l *DOMNodeList) Next() error { l.pos++; return nil }

// Len, Range and Count make the list countable as php's DOMNodeList is: it
// implements Countable and Traversable, so count() and foreach walk the nodes.
func (l *DOMNodeList) Len() int { return len(l.items) }

func (l *DOMNodeList) Range(fn func(key, val any) bool) {
	for i, item := range l.items {
		if !fn(int64(i), item) {
			return
		}
	}
}

func (l *DOMNodeList) Count() int64 { return int64(len(l.items)) }

// evalXPath evaluates one expression, union included.
func evalXPath(expr string, start []*domNode, root *domNode) []*domNode {
	expr = strings.TrimSpace(expr)
	if expr == "" {
		return nil
	}
	if parts := splitXPath(expr, '|'); len(parts) > 1 {
		var out []*domNode
		for _, part := range parts {
			out = append(out, evalXPath(part, start, root)...)
		}
		return out
	}
	if strings.HasPrefix(expr, "//") {
		start = descendantsOrSelf([]*domNode{root})
		expr = expr[2:]
	} else if strings.HasPrefix(expr, "/") {
		start = []*domNode{root}
		expr = expr[1:]
	}
	current := start
	for _, step := range splitXPath(expr, '/') {
		step = strings.TrimSpace(step)
		if step == "" {
			current = descendantsOrSelf(current)
			continue
		}
		current = applyXPathStep(current, step)
	}
	return current
}

// applyXPathStep applies one step to every context node.
func applyXPathStep(nodes []*domNode, step string) []*domNode {
	path, predicates := splitXPathPredicates(step)
	var out []*domNode
	for _, n := range nodes {
		out = append(out, stepNodes(n, path)...)
	}
	for _, predicate := range predicates {
		var kept []*domNode
		for i, n := range out {
			if predicateHolds(n, predicate, i+1, len(out)) {
				kept = append(kept, n)
			}
		}
		out = kept
	}
	return out
}

// stepNodes answers the nodes one step selects below a context node.
func stepNodes(n *domNode, step string) []*domNode {
	axis := "child"
	if i := strings.Index(step, "::"); i >= 0 {
		axis = strings.TrimSpace(step[:i])
		step = strings.TrimSpace(step[i+2:])
	}
	switch step {
	case ".", "":
		return []*domNode{n}
	case "..":
		if n.parent != nil {
			return []*domNode{n.parent}
		}
		return nil
	}
	var candidates []*domNode
	switch axis {
	case "descendant-or-self":
		candidates = descendantsOrSelf([]*domNode{n})
	case "descendant":
		for _, d := range descendantsOrSelf([]*domNode{n}) {
			if d != n {
				candidates = append(candidates, d)
			}
		}
	case "self":
		candidates = []*domNode{n}
	case "parent":
		if n.parent != nil {
			candidates = []*domNode{n.parent}
		}
	case "following-sibling":
		candidates = siblingNodes(n, true)
	case "preceding-sibling":
		candidates = siblingNodes(n, false)
	default:
		candidates = childNodesOf(n, func(*domNode) bool { return true })
	}
	switch step {
	case "*":
		var out []*domNode
		for _, c := range candidates {
			if c.NodeType == 1 {
				out = append(out, c)
			}
		}
		return out
	case "node()":
		return candidates
	case "text()":
		var out []*domNode
		for _, c := range candidates {
			if c.NodeType == 3 {
				out = append(out, c)
			}
		}
		return out
	case "comment()":
		var out []*domNode
		for _, c := range candidates {
			if c.NodeType == 8 {
				out = append(out, c)
			}
		}
		return out
	}
	if strings.HasPrefix(step, "@") {
		// An attribute is not a node here: no reader iterates one.
		return nil
	}
	var out []*domNode
	for _, c := range candidates {
		if c.NodeType == 1 && c.NodeName == step {
			out = append(out, c)
		}
	}
	return out
}

// siblingNodes answers the following or preceding element siblings of n.
func siblingNodes(n *domNode, following bool) []*domNode {
	if n.parent == nil {
		return nil
	}
	var out []*domNode
	sibs := n.parent.children
	at := -1
	for i, c := range sibs {
		if cn := nodeOf(c); cn == n {
			at = i
			break
		}
	}
	if at < 0 {
		return nil
	}
	if following {
		for _, c := range sibs[at+1:] {
			if cn := nodeOf(c); cn != nil && cn.NodeType == 1 {
				out = append(out, cn)
			}
		}
	} else {
		for i := at - 1; i >= 0; i-- {
			if cn := nodeOf(sibs[i]); cn != nil && cn.NodeType == 1 {
				out = append(out, cn)
			}
		}
	}
	return out
}

func childNodesOf(n *domNode, match func(*domNode) bool) []*domNode {
	var out []*domNode
	for _, child := range n.children {
		if c := nodeOf(child); c != nil && match(c) {
			out = append(out, c)
		}
	}
	return out
}

// descendantsOrSelf walks the trees under nodes, each node once.
func descendantsOrSelf(nodes []*domNode) []*domNode {
	var out []*domNode
	var walk func(*domNode)
	walk = func(n *domNode) {
		out = append(out, n)
		for _, child := range n.children {
			if c := nodeOf(child); c != nil {
				walk(c)
			}
		}
	}
	for _, n := range nodes {
		walk(n)
	}
	return out
}

// splitXPath splits an expression at sep, ignoring a sep inside brackets or
// quotes.
func splitXPath(expr string, sep byte) []string {
	var parts []string
	depth := 0
	quote := byte(0)
	start := 0
	for i := 0; i < len(expr); i++ {
		c := expr[i]
		switch {
		case quote != 0:
			if c == quote {
				quote = 0
			}
		case c == '\'' || c == '"':
			quote = c
		case c == '[':
			depth++
		case c == ']':
			if depth > 0 {
				depth--
			}
		case c == sep && depth == 0:
			parts = append(parts, expr[start:i])
			start = i + 1
		}
	}
	parts = append(parts, expr[start:])
	return parts
}

// splitXPathPredicates separates the node test from its predicates.
func splitXPathPredicates(step string) (string, []string) {
	idx := strings.IndexByte(step, '[')
	if idx < 0 {
		return step, nil
	}
	path := strings.TrimSpace(step[:idx])
	var predicates []string
	for i := idx; i < len(step); {
		if step[i] != '[' {
			i++
			continue
		}
		depth := 1
		j := i + 1
		for j < len(step) && depth > 0 {
			switch step[j] {
			case '[':
				depth++
			case ']':
				depth--
			}
			j++
		}
		predicates = append(predicates, strings.TrimSpace(step[i+1:j-1]))
		i = j
	}
	return path, predicates
}

// predicateHolds tests one predicate against a candidate.
func predicateHolds(n *domNode, predicate string, position, size int) bool {
	predicate = strings.TrimSpace(predicate)
	if predicate == "" {
		return true
	}
	return xpathTruthy(evalXPathValue(n, predicate, position, size))
}

// evalXPathValue evaluates the expression forms CSS selector predicates and
// simple reader queries use: and/or, not(), comparisons, @attr, name(),
// position(), last(), contains(), concat() and normalize-space().
func evalXPathValue(n *domNode, expr string, position, size int) any {
	expr = strings.TrimSpace(expr)
	for len(expr) > 1 && expr[0] == '(' && xpathClosingParen(expr) == len(expr)-1 {
		expr = strings.TrimSpace(expr[1 : len(expr)-1])
	}
	if expr == "" {
		return false
	}
	if parts := xpathSplitKeyword(expr, "or"); len(parts) > 1 {
		for _, part := range parts {
			if xpathTruthy(evalXPathValue(n, part, position, size)) {
				return true
			}
		}
		return false
	}
	if parts := xpathSplitKeyword(expr, "and"); len(parts) > 1 {
		for _, part := range parts {
			if !xpathTruthy(evalXPathValue(n, part, position, size)) {
				return false
			}
		}
		return true
	}
	if strings.HasPrefix(expr, "not(") && xpathClosingParen(expr) == len(expr)-1 {
		return !xpathTruthy(evalXPathValue(n, strings.TrimSpace(expr[4:len(expr)-1]), position, size))
	}
	if left, op, right := splitXPathComparisonFull(expr); op != "" {
		l := evalXPathValue(n, left, position, size)
		r := evalXPathValue(n, right, position, size)
		return xpathCompare(l, op, r)
	}
	if expr == "last()" {
		return float64(size)
	}
	if expr == "position()" {
		return float64(position)
	}
	if expr == "name()" {
		return n.NodeName
	}
	if expr == "text()" || expr == "." {
		return n.TextContent
	}
	if strings.HasPrefix(expr, "@") {
		attr := strings.TrimSpace(expr[1:])
		if _, ok := n.Attrs[attr]; !ok {
			return false
		}
		return n.GetAttribute(attr)
	}
	if strings.HasPrefix(expr, "php:functionString(") {
		return xpathFunctionString(expr, n)
	}
	if strings.HasPrefix(expr, "contains(") && xpathClosingParen(expr) == len(expr)-1 {
		args := xpathSplitArgs(expr[len("contains(") : len(expr)-1])
		if len(args) == 2 {
			return strings.Contains(xpathStringValue(evalXPathValue(n, args[0], position, size)), xpathStringValue(evalXPathValue(n, args[1], position, size)))
		}
		return false
	}
	if strings.HasPrefix(expr, "normalize-space(") && xpathClosingParen(expr) == len(expr)-1 {
		arg := strings.TrimSpace(expr[len("normalize-space(") : len(expr)-1])
		if arg == "" {
			return strings.Join(strings.Fields(n.TextContent), " ")
		}
		return strings.Join(strings.Fields(xpathStringValue(evalXPathValue(n, arg, position, size))), " ")
	}
	if strings.HasPrefix(expr, "concat(") && xpathClosingParen(expr) == len(expr)-1 {
		var b strings.Builder
		for _, arg := range xpathSplitArgs(expr[len("concat(") : len(expr)-1]) {
			b.WriteString(xpathStringValue(evalXPathValue(n, arg, position, size)))
		}
		return b.String()
	}
	if len(expr) >= 2 && (expr[0] == '\'' || expr[0] == '"') && expr[len(expr)-1] == expr[0] {
		return expr[1 : len(expr)-1]
	}
	if f, err := strconv.ParseFloat(expr, 64); err == nil {
		return f
	}
	if expr == "true()" {
		return true
	}
	if expr == "false()" {
		return false
	}
	return false
}

// xpathTruthy reports whether an XPath value is true.
func xpathTruthy(v any) bool {
	switch x := v.(type) {
	case bool:
		return x
	case float64:
		return x != 0
	case string:
		return x != ""
	case int64:
		return x != 0
	}
	return false
}

// xpathStringValue converts an XPath value to a string.
func xpathStringValue(v any) string {
	switch x := v.(type) {
	case string:
		return x
	case bool:
		if x {
			return "true"
		}
		return "false"
	case float64:
		return strconv.FormatFloat(x, 'f', -1, 64)
	case int64:
		return strconv.FormatInt(x, 10)
	}
	return ""
}

// xpathCompare compares two XPath values; numbers compare numerically and
// anything else compares as strings.
func xpathCompare(l any, op string, r any) bool {
	lf, lok := xpathNumber(l)
	rf, rok := xpathNumber(r)
	if lok && rok {
		switch op {
		case "=":
			return lf == rf
		case "!=":
			return lf != rf
		case "<":
			return lf < rf
		case ">":
			return lf > rf
		case "<=":
			return lf <= rf
		case ">=":
			return lf >= rf
		}
		return false
	}
	ls, rs := xpathStringValue(l), xpathStringValue(r)
	switch op {
	case "=":
		return ls == rs
	case "!=":
		return ls != rs
	case "<":
		return ls < rs
	case ">":
		return ls > rs
	case "<=":
		return ls <= rs
	case ">=":
		return ls >= rs
	}
	return false
}

func xpathNumber(v any) (float64, bool) {
	switch x := v.(type) {
	case float64:
		return x, true
	case int64:
		return float64(x), true
	case string:
		f, err := strconv.ParseFloat(strings.TrimSpace(x), 64)
		return f, err == nil
	}
	return 0, false
}

// xpathClosingParen answers the index of the parenthesis closing expr[0], or -1.
func xpathClosingParen(expr string) int {
	depth, quote := 0, byte(0)
	for i := 0; i < len(expr); i++ {
		c := expr[i]
		if quote != 0 {
			if c == quote {
				quote = 0
			}
			continue
		}
		switch c {
		case '\'', '"':
			quote = c
		case '(':
			depth++
		case ')':
			depth--
			if depth == 0 {
				return i
			}
		}
	}
	return -1
}

// xpathSplitKeyword splits at a top-level and/or keyword.
func xpathSplitKeyword(expr, word string) []string {
	var parts []string
	depth, quote, start := 0, byte(0), 0
	needle := " " + word + " "
	lower := strings.ToLower(expr)
	for i := 0; i < len(expr); i++ {
		c := expr[i]
		if quote != 0 {
			if c == quote {
				quote = 0
			}
			continue
		}
		switch c {
		case '\'', '"':
			quote = c
		case '(':
			depth++
		case ')':
			if depth > 0 {
				depth--
			}
		}
		if depth == 0 && strings.HasPrefix(lower[i:], needle) {
			parts = append(parts, strings.TrimSpace(expr[start:i]))
			i += len(needle) - 1
			start = i + 1
		}
	}
	if len(parts) == 0 {
		return []string{expr}
	}
	parts = append(parts, strings.TrimSpace(expr[start:]))
	return parts
}

// xpathSplitArgs splits a call's arguments at top-level commas.
func xpathSplitArgs(inner string) []string {
	var parts []string
	depth, quote, start := 0, byte(0), 0
	for i := 0; i < len(inner); i++ {
		c := inner[i]
		if quote != 0 {
			if c == quote {
				quote = 0
			}
			continue
		}
		switch c {
		case '\'', '"':
			quote = c
		case '(':
			depth++
		case ')':
			if depth > 0 {
				depth--
			}
		case ',':
			if depth == 0 {
				parts = append(parts, strings.TrimSpace(inner[start:i]))
				start = i + 1
			}
		}
	}
	parts = append(parts, strings.TrimSpace(inner[start:]))
	return parts
}

// splitXPathComparisonFull splits a comparison outside quotes and parentheses.
func splitXPathComparisonFull(expr string) (string, string, string) {
	depth, quote := 0, byte(0)
	for i := 0; i < len(expr); i++ {
		c := expr[i]
		if quote != 0 {
			if c == quote {
				quote = 0
			}
			continue
		}
		switch c {
		case '\'', '"':
			quote = c
		case '(':
			depth++
		case ')':
			if depth > 0 {
				depth--
			}
		}
		if depth > 0 {
			continue
		}
		if i+1 < len(expr) && (expr[i:i+2] == "!=" || expr[i:i+2] == "<=" || expr[i:i+2] == ">=") {
			return strings.TrimSpace(expr[:i]), expr[i : i+2], strings.TrimSpace(expr[i+2:])
		}
		if c == '=' || c == '<' || c == '>' {
			return strings.TrimSpace(expr[:i]), string(c), strings.TrimSpace(expr[i+1:])
		}
	}
	return "", "", ""
}

// xpathFunctionString evaluates `php:functionString("name", argument)` on a
// candidate node: the argument is read the way a comparison reads its left
// side, and the string functions a case-insensitive attribute test uses are
// answered here. Any other function answers the empty string.
func xpathFunctionString(call string, n *domNode) string {
	inner := call[len("php:functionString("):]
	inner = strings.TrimSuffix(strings.TrimSpace(inner), ")")
	name, arg, ok := splitXPathArgs(inner)
	if !ok {
		return ""
	}
	var value string
	switch {
	case arg == "text()" || arg == ".":
		value = n.TextContent
	case strings.HasPrefix(arg, "@"):
		value = n.GetAttribute(arg[1:])
	default:
		value = xpathLiteral(arg)
	}
	switch xpathLiteral(name) {
	case "strtolower", "mb_strtolower":
		return strings.ToLower(value)
	case "strtoupper", "mb_strtoupper":
		return strings.ToUpper(value)
	case "trim":
		return strings.TrimSpace(value)
	case "ltrim":
		return strings.TrimLeft(value, " \t\n\r\x00\x0B")
	case "rtrim":
		return strings.TrimRight(value, " \t\n\r\x00\x0B")
	}
	return ""
}

// splitXPathArgs splits a call's arguments at the comma outside quotes.
func splitXPathArgs(inner string) (string, string, bool) {
	quote := byte(0)
	for i := 0; i < len(inner); i++ {
		c := inner[i]
		switch {
		case quote != 0:
			if c == quote {
				quote = 0
			}
		case c == '\'' || c == '"':
			quote = c
		case c == ',':
			return strings.TrimSpace(inner[:i]), strings.TrimSpace(inner[i+1:]), true
		}
	}
	return "", "", false
}

// splitXPathComparison splits `a op b` outside quotes.
func splitXPathComparison(expr string) (string, string, string) {
	quote := byte(0)
	for i := 0; i < len(expr); i++ {
		c := expr[i]
		if quote != 0 {
			if c == quote {
				quote = 0
			}
			continue
		}
		if c == '\'' || c == '"' {
			quote = c
			continue
		}
		switch c {
		case '=':
			return strings.TrimSpace(expr[:i]), "=", strings.TrimSpace(expr[i+1:])
		case '!':
			if i+1 < len(expr) && expr[i+1] == '=' {
				return strings.TrimSpace(expr[:i]), "!=", strings.TrimSpace(expr[i+2:])
			}
		}
	}
	return "", "", ""
}

// xpathLiteral answers the string a comparison names, unquoting it.
func xpathLiteral(s string) string {
	s = strings.TrimSpace(s)
	if len(s) >= 2 && (s[0] == '\'' || s[0] == '"') && s[len(s)-1] == s[0] {
		return s[1 : len(s)-1]
	}
	return s
}
