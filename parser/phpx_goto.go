//go:build phpx

package parser

import (
	"strings"

	"github.com/titpetric/phpx/model"
)

// phpxGotoStmt reads `goto name;` and the label `name:`. A label is an
// identifier followed by a single colon at the start of a statement. `default`,
// `else` and `case` open a switch or the alternative syntax, and php refuses
// `static:` because it expects `::`; `parent` and `self` are labels.
func (p *parser) phpxGotoStmt(t token) (model.Stmt, bool) {
	if strings.EqualFold(t.val, "goto") && p.peek(1).kind == tIdent {
		p.next()
		name := p.next().val
		p.optSemi()
		return &model.Goto{Label: name, Line: t.line}, true
	}
	next := p.peek(1)
	if next.kind == tOp && next.val == ":" {
		switch strings.ToLower(t.val) {
		case "default", "else", "case", "static":
			return nil, false
		}
		p.next()
		p.next()
		return &model.Label{Name: t.val, Line: t.line}, true
	}
	return nil, false
}
