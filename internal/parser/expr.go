package parser

import (
	"strings"

	"github.com/tycheg/reasonr-compiler/internal/ast"
	"github.com/tycheg/reasonr-compiler/internal/diag"
	"github.com/tycheg/reasonr-compiler/internal/source"
	"github.com/tycheg/reasonr-compiler/internal/token"
)

// Operator precedence, RFC §8.1, ascending:
// || < && < comparisons < ?? < + - < * / % < unary < postfix.

func (p *parser) parseExpr() ast.Expr { return p.parseOr() }

func (p *parser) parseOr() ast.Expr {
	x := p.parseAnd()
	for (p.at(token.OR) || p.oldWord("or", "||")) && !p.lineDone {
		op := p.tok
		op.Kind = token.OR
		p.next()
		x = &ast.BinaryExpr{X: x, OpPos: op.Pos, Op: op.Kind, Y: p.parseAnd()}
	}
	return x
}

func (p *parser) parseAnd() ast.Expr {
	x := p.parseCompare()
	for (p.at(token.AND) || p.oldWord("and", "&&")) && !p.lineDone {
		op := p.tok
		op.Kind = token.AND
		p.next()
		x = &ast.BinaryExpr{X: x, OpPos: op.Pos, Op: op.Kind, Y: p.parseCompare()}
	}
	return x
}

func isComparison(k token.Kind) bool {
	switch k {
	case token.EQ, token.NE, token.LT, token.LE, token.GT, token.GE:
		return true
	}
	return false
}

// parseCompare parses comparisons. They are not associative: a < b < c is an error.
func (p *parser) parseCompare() ast.Expr {
	x := p.parseCoalesce()
	for n := 0; !p.lineDone; n++ {
		start := p.tok
		switch {
		case (p.at(token.EQ) || p.at(token.NE)) && p.peek(1).Kind == token.NONE:
			// x == none, x != none: the check for no value with flow typing.
			p.next()
			x = &ast.IsNoneExpr{X: x, Is: start.Pos, Not: start.Kind == token.NE, EndPos: p.tok.End}
			p.next()
		case isComparison(p.tok.Kind):
			p.next()
			x = &ast.BinaryExpr{X: x, OpPos: start.Pos, Op: start.Kind, Y: p.parseCoalesce()}
		case p.at(token.IN):
			p.next()
			x = &ast.InExpr{X: x, OpPos: start.Pos, Y: p.parseCoalesce()}
		case p.atWord("is") && (p.peek(1).Kind == token.NONE || isWord(p.peek(1), "not")):
			p.error(p.tokRange(), diag.E0022, "is none", "== none or != none")
			p.next()
			e := &ast.IsNoneExpr{X: x, Is: start.Pos}
			if p.atWord("not") {
				e.Not = true
				p.next()
			}
			p.expect(token.NONE)
			e.EndPos = p.prevEnd
			x = e
		case p.atWord("not") && p.peek(1).Kind == token.IN:
			p.error(p.tokRange(), diag.E0022, "not in", "!in")
			p.next()
			p.next()
			x = &ast.InExpr{X: x, OpPos: start.Pos, Not: true, Y: p.parseCoalesce()}
		case p.at(token.NOT) && p.peek(1).Kind == token.IN && p.peek(1).Pos == p.tok.End:
			p.next()
			p.next()
			x = &ast.InExpr{X: x, OpPos: start.Pos, Not: true, Y: p.parseCoalesce()}
		default:
			return x
		}
		if n > 0 {
			// The chain becomes a BadExpr: it has no meaning, and type
			// checking must not report its own errors on it.
			p.error(source.Range{Start: x.Pos(), End: x.End()}, diag.E0017)
			x = &ast.BadExpr{From: x.Pos(), To: x.End()}
		}
	}
	return x
}

// parseCoalesce parses "??"; the operator is right-associative.
func (p *parser) parseCoalesce() ast.Expr {
	x := p.parseAdditive()
	if p.at(token.COALESCE) && !p.lineDone {
		op := p.tok
		p.next()
		return &ast.BinaryExpr{X: x, OpPos: op.Pos, Op: op.Kind, Y: p.parseCoalesce()}
	}
	return x
}

func (p *parser) parseAdditive() ast.Expr {
	x := p.parseMultiplicative()
	for (p.at(token.ADD) || p.at(token.SUB)) && !p.lineDone {
		op := p.tok
		p.next()
		x = &ast.BinaryExpr{X: x, OpPos: op.Pos, Op: op.Kind, Y: p.parseMultiplicative()}
	}
	return x
}

func (p *parser) parseMultiplicative() ast.Expr {
	x := p.parseUnary()
	for (p.at(token.MUL) || p.at(token.QUO) || p.at(token.REM)) && !p.lineDone {
		op := p.tok
		p.next()
		x = &ast.BinaryExpr{X: x, OpPos: op.Pos, Op: op.Kind, Y: p.parseUnary()}
	}
	return x
}

func (p *parser) parseUnary() ast.Expr {
	if p.at(token.SUB) || p.at(token.NOT) || p.atWord("not") && p.peek(1).Kind != token.IN && startsOperand(p.peek(1)) && p.oldWord("not", "!") {
		op := p.tok
		if op.Kind == token.IDENT {
			op.Kind = token.NOT
		}
		p.next()
		return &ast.UnaryExpr{OpPos: op.Pos, Op: op.Kind, X: p.parseUnary()}
	}
	return p.parsePostfix()
}

func (p *parser) parsePostfix() ast.Expr {
	x := p.parseOperand()
	for !p.lineDone {
		switch p.tok.Kind {
		case token.DOT, token.SAFEDOT:
			sel := &ast.SelectorExpr{X: x, Dot: p.tok.Pos, Safe: p.at(token.SAFEDOT)}
			p.next()
			sel.Sel = p.parseIdent()
			x = sel
		case token.LPAREN:
			if _, ok := x.(*ast.SearchExpr); ok {
				p.errorExpected(wantClause) // a search is not called
			}
			x = &ast.CallExpr{Fun: x, Args: p.parseArgs()}
		case token.QUESTION:
			// x? in a search condition: dropped when x is none (plan 0041).
			x = &ast.OptionalExpr{X: x, Question: p.tok.Pos}
			p.next()
		default:
			return x
		}
	}
	return x
}

func (p *parser) basicLit() *ast.BasicLit {
	lit := &ast.BasicLit{ValuePos: p.tok.Pos, Kind: p.tok.Kind, Raw: p.tok.Text, Value: p.tok.Text}
	p.next()
	return lit
}

func (p *parser) parseOperand() ast.Expr {
	switch p.tok.Kind {
	case token.IDENT:
		if p.atWord("all") && p.peek(1).Kind == token.IDENT && isUpper(p.peek(1).Text) {
			x := &ast.AllExpr{All: p.tok.Pos}
			p.next()
			x.Type = p.parseIdent()
			return x
		}
		return p.parseIdent()
	case token.INT, token.DECIMAL, token.DURATION, token.TRUE, token.FALSE, token.NONE:
		return p.basicLit()
	case token.DATE, token.TIMESTAMP, token.ZONE, token.TIME:
		lit := p.basicLit()
		if i := strings.IndexByte(lit.Raw, '"'); i >= 0 {
			lit.Value = strings.TrimSuffix(lit.Raw[i+1:], `"`)
		}
		return lit
	case token.STRING:
		return p.parseString()
	case token.NEW:
		return p.parseNewID()
	case token.ROLE:
		if p.peek(1).Kind == token.LPAREN {
			// to: role(dispatcher), a notification to a role (plan 0027)
			id := &ast.Ident{NamePos: p.tok.Pos, Name: "role"}
			p.next()
			return id
		}
	case token.LPAREN:
		x := &ast.ParenExpr{Lparen: p.tok.Pos}
		p.next()
		x.X = p.parseExpr()
		x.Rparen = p.expectClose(token.RPAREN)
		return x
	case token.LBRACK:
		return p.parseBracket()
	}
	from := p.tok.Pos
	p.errorExpected(wantExpr)
	switch p.tok.Kind {
	case token.RPAREN, token.RBRACK, token.COMMA, token.COLON, token.ASSIGN,
		token.NEWLINE, token.INDENT, token.DEDENT, token.EOF:
		// Closing tokens and line ends are left to the outer rules.
		return &ast.BadExpr{From: p.missing(), To: p.missing()}
	}
	p.next()
	from, to := p.badSpan(from)
	return &ast.BadExpr{From: from, To: to}
}

func (p *parser) parseNewID() ast.Expr {
	x := &ast.NewIDExpr{New: p.tok.Pos}
	p.next()
	if p.layout && (p.at(token.COMMA) || p.at(token.RPAREN)) {
		return x // orderId: new — the type comes from the parameter
	}
	if !p.at(token.IDENT) {
		p.errorExpected(wantIDType)
		return &ast.BadExpr{From: x.New, To: p.prevEnd}
	}
	t := &ast.NamedType{Path: []*ast.Ident{p.parseIdent()}}
	for p.at(token.DOT) && p.peek(1).Kind == token.IDENT {
		p.next()
		t.Path = append(t.Path, p.parseIdent())
	}
	x.Type = t
	if len(t.Path) < 2 || t.Path[len(t.Path)-1].Name != "Id" {
		p.error(source.Range{Start: t.Pos(), End: t.End()}, diag.E0012, wantIDType, "'"+t.String()+"'")
	}
	return x
}

// parseString parses a string; a string with interpolation becomes an InterpString.
func (p *parser) parseString() ast.Expr {
	tok := p.tok
	p.next()
	interp := false
	for _, part := range tok.Parts {
		interp = interp || part.IsExpr
	}
	if !interp {
		var b strings.Builder
		for _, part := range tok.Parts {
			b.WriteString(part.Text)
		}
		return &ast.BasicLit{ValuePos: tok.Pos, Kind: token.STRING, Raw: tok.Text, Value: b.String()}
	}
	s := &ast.InterpString{Quote: tok.Pos, EndPos: tok.End}
	for _, part := range tok.Parts {
		if !part.IsExpr {
			s.Parts = append(s.Parts, ast.InterpPart{Text: part.Text})
			continue
		}
		sub := &parser{file: p.file, toks: part.Tokens, errs: p.errs, tok: part.Tokens[0], prevEnd: part.Pos + 1}
		x := sub.parseExpr()
		if !sub.at(token.EOF) {
			sub.errorExpected(quote("}"))
		}
		s.Parts = append(s.Parts, ast.InterpPart{X: x})
	}
	return s
}

// clauseOrder lists the methods of a search chain and their order; page
// and limit are mutually exclusive, where may repeat.
var clauseOrder = map[string]int{"where": 1, "filter": 2, "sort": 3, "page": 4, "limit": 4, "totals": 5, "select": 6}

// isSearchStart: [Type] followed by a chain of search methods, on the same
// line (.where(…)) or on the next lines, each starting with a dot.
func (p *parser) isSearchStart() bool {
	if !p.at(token.IDENT) || !isUpper(p.tok.Text) || p.peek(1).Kind != token.RBRACK {
		return false
	}
	method := func(i int) bool {
		return p.peek(i).Kind == token.DOT && p.peek(i+1).Kind == token.IDENT &&
			clauseOrder[p.peek(i+1).Text] > 0 && p.peek(i+2).Kind == token.LPAREN
	}
	return method(2) || p.peek(2).Kind == token.NEWLINE && p.peek(3).Kind == token.INDENT && method(4)
}

func (p *parser) parseBracket() ast.Expr {
	lb := p.tok.Pos
	p.next()
	switch {
	case p.at(token.COLON) && p.peek(1).Kind == token.RBRACK:
		p.next()
		m := &ast.MapLit{Lbrack: lb, Rbrack: p.tok.Pos}
		p.next()
		return m
	case p.at(token.RBRACK):
		b := &ast.BracketExpr{Lbrack: lb, Rbrack: p.tok.Pos}
		p.next()
		return b
	case p.isSearchStart():
		return p.parseSearch(lb)
	}
	first := p.parseExpr()
	if p.at(token.COLON) {
		return p.parseMap(lb, first)
	}
	b := &ast.BracketExpr{Lbrack: lb, Elems: []ast.Expr{first}}
	for p.at(token.COMMA) {
		p.next()
		if p.at(token.RBRACK) {
			break // a comma after the last element
		}
		b.Elems = append(b.Elems, p.parseExpr())
	}
	b.Rbrack = p.expectClose(token.RBRACK)
	return b
}

func (p *parser) parseMap(lb source.Pos, firstKey ast.Expr) *ast.MapLit {
	m := &ast.MapLit{Lbrack: lb}
	key := firstKey
	for {
		e := &ast.MapEntry{Key: key, Colon: p.expect(token.COLON)}
		e.Value = p.parseExpr()
		m.Entries = append(m.Entries, e)
		if !p.at(token.COMMA) {
			break
		}
		p.next()
		if p.at(token.RBRACK) {
			break
		}
		key = p.parseExpr()
	}
	m.Rbrack = p.expectClose(token.RBRACK)
	return m
}

// parseSearch parses [Type] with a chain of methods:
//
//	[Order]
//	  .where(customer == me)
//	  .sort(desc(placedAt))
//	  .page(pageReq)
//	  .select(OrderRow(...))
//
// The chain may also stay on one line. Repeated where conditions join with
// &&. If another method repeats or the methods come out of order, the search
// becomes a BadExpr: the search checks would report false errors.
func (p *parser) parseSearch(lb source.Pos) ast.Expr {
	s := &ast.SearchExpr{Lbrack: lb, Type: p.parseIdent()}
	bad := false
	s.Rbrack = p.expectClose(token.RBRACK)
	stage := 0
	method := func() {
		dot := p.tok.Pos
		p.next() // .
		order, ok := clauseOrder[p.tok.Text]
		if !p.at(token.IDENT) || !ok {
			p.errorExpected(wantClause)
			p.skipToNewline()
			bad = true
			return
		}
		word := p.tok.Text
		switch {
		case order == stage && word != "where":
			p.error(p.tokRange(), diag.E0018, word)
			bad = true
		case order < stage:
			p.error(p.tokRange(), diag.E0021, word)
			bad = true
		}
		stage = order
		p.next()
		if !p.at(token.LPAREN) {
			p.errorExpected(quote("("))
			p.skipToNewline()
			bad = true
			return
		}
		lp := p.expect(token.LPAREN)
		switch word {
		case "where":
			x := p.parseExpr()
			if s.Where == nil {
				s.WherePos, s.Where = dot, x
			} else {
				s.Where = &ast.BinaryExpr{X: s.Where, OpPos: dot, Op: token.AND, Y: x}
			}
		case "filter":
			s.FilterPos, s.Filter = dot, &ast.ArgList{Lparen: lp}
			for p.at(token.IDENT) {
				a := &ast.Arg{Name: p.parseIdent()}
				a.Colon = p.expect(token.COLON)
				a.Value = p.parseExpr()
				s.Filter.Args = append(s.Filter.Args, a)
				if !p.at(token.COMMA) {
					break
				}
				p.next()
			}
		case "sort":
			s.SortPos, s.Sort = dot, p.parseSortKeys()
		case "page":
			s.PagePos, s.Page = dot, p.parseExpr()
		case "totals":
			s.TotalsPos, s.Totals = dot, p.parseIdent()
		case "limit":
			s.LimitPos, s.Limit = dot, p.parseExpr()
		case "select":
			s.SelectPos, s.Select = dot, p.parseExpr()
		}
		rp := p.expectClose(token.RPAREN)
		if word == "filter" {
			s.Filter.Rparen = rp
		}
	}
	for p.at(token.DOT) {
		method()
	}
	if p.at(token.NEWLINE) && p.peek(1).Kind == token.INDENT && p.peek(2).Kind == token.DOT {
		p.next() // NEWLINE
		p.next() // INDENT
		p.blockLoop(func() {
			if !p.at(token.DOT) {
				p.errorExpected(wantClause)
				p.syncLine()
				return
			}
			for p.at(token.DOT) {
				method()
			}
			p.expectNewline()
		})
		s.EndPos = p.prevEnd
		p.expectDedent()
		p.lineDone = true
	} else {
		s.EndPos = p.prevEnd
	}
	if bad {
		return &ast.BadExpr{From: s.Pos(), To: s.End()}
	}
	return s
}

// oldWord reports the logical word of v0.2 at the current position (and, or,
// not) with E0022 and returns true, so the expression parses on.
func (p *parser) oldWord(word, instead string) bool {
	if !p.atWord(word) {
		return false
	}
	p.error(p.tokRange(), diag.E0022, word, instead)
	return true
}

// startsOperand reports whether a token can start an operand.
func startsOperand(t token.Token) bool {
	switch t.Kind {
	case token.IDENT, token.INT, token.DECIMAL, token.DURATION, token.STRING, token.DATE, token.TIMESTAMP, token.ZONE, token.TIME,
		token.TRUE, token.FALSE, token.NONE, token.NEW, token.LPAREN, token.LBRACK, token.NOT, token.SUB:
		return true
	}
	return false
}
