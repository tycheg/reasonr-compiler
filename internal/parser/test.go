package parser

import (
	"github.com/tycheg/reasonr-compiler/internal/ast"
	"github.com/tycheg/reasonr-compiler/internal/diag"
	"github.com/tycheg/reasonr-compiler/internal/source"
	"github.com/tycheg/reasonr-compiler/internal/token"
	"strings"
)

// parseTest parses an acceptance test:
//
//	@feature(tips, Auth.newLogin)
//	test "Name"
//	  let x = ...
//	  given
//	    ...
//	  when
//	    ...
//	  then
//	    ...
func (p *parser) parseTest(doc *ast.CommentGroup, anns *annotations) *ast.TestDecl {
	d := &ast.TestDecl{AnnPos: anns.pos(), Doc: doc, Test: p.tok.Pos}
	if f := anns.take("feature"); f != nil {
		d.Features = &ast.TestFeatures{Feature: f.Name.Pos()}
		for i := range annArgs(f) {
			d.Features.Names = append(d.Features.Names, p.annIdent(f, i))
		}
	}
	anns.done()
	p.next()
	d.Name = p.parseStringLit()
	p.expectNewline()
	if p.openBody(source.Range{Start: d.Test, End: d.Name.End()}, whatTest) {
		stage := 0
		p.blockLoop(func() { p.parseTestItem(d, &stage) })
		p.expectDedent()
	}
	d.EndPos = p.prevEnd
	return d
}

// parseDemo parses a demo scenario: demo "Name" and its steps as the body
// — the given of a test without the word (RFC §27.5).
func (p *parser) parseDemo(doc *ast.CommentGroup, anns *annotations) *ast.TestDecl {
	d := &ast.TestDecl{AnnPos: anns.pos(), Doc: doc, Test: p.tok.Pos, Demo: true}
	anns.done()
	p.next()
	d.Name = p.parseStringLit()
	p.expectNewline()
	b := &ast.GivenBlock{Given: d.Name.End()} // no word given: the block starts after the name
	b.Steps = p.parseSteps(source.Range{Start: d.Test, End: d.Name.End()})
	b.EndPos = p.prevEnd
	d.Given = b
	d.EndPos = p.prevEnd
	return d
}

// testOrder is the order of test parts.
var testOrder = map[string]int{"let": 0, "given": 1, "when": 2, "then": 3}

func (p *parser) parseTestItem(d *ast.TestDecl, stage *int) {
	if p.atWord("feature") && p.peek(1).Kind == token.IDENT {
		p.oldSyntax("a feature line in a test", "@feature(name) above the test")
		p.expectNewline()
		return
	}
	word := p.tok.Text
	if p.at(token.LET) {
		word = "let"
	} else if !p.at(token.IDENT) || p.peek(1).Kind != token.NEWLINE {
		p.errorExpected(wantTestItem)
		p.syncLine()
		return
	}
	order, ok := testOrder[word]
	if !ok {
		p.errorExpected(wantTestItem)
		p.syncLine()
		return
	}
	header := p.tokRange()
	switch {
	case order == *stage && order > 0:
		p.error(header, diag.E0018, word)
		p.syncLine()
		return
	case order < *stage:
		p.error(header, diag.E0020, word)
		p.syncLine()
		return
	}
	*stage = order

	pos := p.tok.Pos
	switch word {
	case "let":
		d.Setup = append(d.Setup, p.parseLet())
	case "given":
		p.next()
		p.next()
		b := &ast.GivenBlock{Given: pos}
		b.Steps = p.parseSteps(header)
		b.EndPos = p.prevEnd
		d.Given = b
	case "when":
		p.next()
		p.next()
		b := &ast.WhenBlock{When: pos}
		b.Steps = p.parseSteps(header)
		b.EndPos = p.prevEnd
		d.When = b
	case "then":
		p.next()
		p.next()
		b := &ast.ThenBlock{Then: pos}
		if p.openBody(header, whatSection) {
			p.blockLoop(func() { b.Items = append(b.Items, p.parseThenItem()) })
			p.expectDedent()
		}
		b.EndPos = p.prevEnd
		d.Then = b
	}
}

func (p *parser) parseSteps(header source.Range) []ast.TestStep {
	if !p.openBody(header, whatSection) {
		return nil
	}
	var steps []ast.TestStep
	p.test++
	p.blockLoop(func() {
		switch {
		case p.atTime():
			steps = append(steps, p.parseTimeOffset())
		case p.atClock():
			steps = append(steps, p.parseClock())
		case p.atWord("meanwhile") && p.peek(1).Kind == token.NEWLINE:
			m := &ast.Meanwhile{Meanwhile: p.tok.Pos}
			header := p.tokRange()
			p.next()
			p.next()
			m.Steps = p.parseSteps(header)
			m.EndPos = p.prevEnd
			steps = append(steps, m)
		case p.at(token.LET), p.at(token.FOR), p.at(token.WHILE), p.at(token.IF):
			steps = append(steps, &ast.TestStmt{Stmt: p.parseStmt()})
		case p.at(token.IDENT) && p.peek(1).Kind == token.ASSIGN:
			steps = append(steps, &ast.TestStmt{Stmt: p.parseSimpleStmt()})
		default:
			steps = append(steps, p.parseTestCall())
			p.expectNewline()
		}
	})
	p.test--
	p.expectDedent()
	return steps
}

// atTime reports whether the line starts with time offset or time passes of v0.2.
func (p *parser) atTime() bool {
	return p.atWord("time") && (isWord(p.peek(1), "offset") || isWord(p.peek(1), "passes"))
}

// parseTimeOffset reports time offset of v0.2 and skips it.
func (p *parser) parseTimeOffset() *ast.TimeOffset {
	s := &ast.TimeOffset{Time: p.tok.Pos}
	p.oldSyntax("time offset", "clock(+duration)")
	s.Duration = &ast.BadExpr{From: s.Time, To: p.prevEnd}
	p.expectNewline()
	return s
}

// atClock reports whether the line is clock(…): a shift of the scenario clock.
func (p *parser) atClock() bool {
	return p.atWord("clock") && p.peek(1).Kind == token.LPAREN
}

// parseClock parses clock(±duration); +d is the same as d.
func (p *parser) parseClock() *ast.TimeOffset {
	s := &ast.TimeOffset{Time: p.tok.Pos}
	p.next()
	p.next()
	if p.at(token.ADD) {
		p.next()
	}
	s.Duration = p.parseExpr()
	p.expectClose(token.RPAREN)
	p.expectNewline()
	return s
}

// parseTestCall parses a step: call[.as(who)].
func (p *parser) parseTestCall() *ast.TestCall {
	return p.testCallOf(p.parseExpr())
}

// testCallOf splits call.as(who) into the call and who.
func (p *parser) testCallOf(x ast.Expr) *ast.TestCall {
	c := &ast.TestCall{Call: x}
	if call, ok := x.(*ast.CallExpr); ok {
		if sel, ok := call.Fun.(*ast.SelectorExpr); ok && !sel.Safe && sel.Sel.Name == "as" {
			c.Call, c.AsPos = sel.X, sel.Sel.Pos()
			if len(call.Args.Args) == 1 && call.Args.Args[0].Name == nil {
				if id, ok := call.Args.Args[0].Value.(*ast.Ident); ok {
					c.As = id
				}
			}
			if c.As == nil {
				p.error(source.Range{Start: call.Args.Pos(), End: call.Args.End()}, diag.E0012, wantName, "arguments")
			}
		}
	}
	if _, ok := c.Call.(*ast.CallExpr); !ok && !isBad(c.Call) {
		p.error(source.Range{Start: c.Call.Pos(), End: c.Call.End()}, diag.E0011)
	}
	if p.atWord("as") {
		p.oldSyntax("as after a step", ".as(who)")
	}
	return c
}

// parseThenItem parses a check:
//
//	Order.Card(orderId: o1).as(c1).matches(status: assigned)
//	matches(status: assigned)
//	error(cannotCancel(currentStatus: paid))
//	notification(driverOnTheWay(orderId: o1), to: c1)
//	request(Matching.findDriver(tripId: t1))
func (p *parser) parseThenItem() ast.ThenItem {
	if strings.HasSuffix(p.file.Name(), ".perf.rr") {
		// A performance test: a check is a boolean expression over stats.
		t := &ast.ThenExpr{X: p.parseExpr()}
		p.expectNewline()
		return t
	}
	from := p.tok.Pos
	if (p.at(token.NOTIFICATION) || p.at(token.ERROR) || p.at(token.REQUEST)) && p.peek(1).Kind != token.LPAREN ||
		p.atWord("matches") && p.peek(1).Kind != token.LPAREN {
		p.oldSyntax(p.tok.Text+" without parentheses", p.tok.Text+"(…)")
		p.expectNewline()
		from, to := p.badSpan(from)
		return &ast.BadStmt{From: from, To: to}
	}
	switch {
	case p.at(token.NOTIFICATION):
		t := &ast.ThenNotification{Notification: p.tok.Pos}
		p.next()
		p.next()
		t.Name, t.Args = p.namedCall()
		if p.at(token.COMMA) {
			p.next()
			t.ToPos = p.tok.Pos
			p.namedArg("to")
			t.To = p.parseExpr()
		}
		p.expectClose(token.RPAREN)
		p.expectNewline()
		return t
	case p.at(token.ERROR):
		t := &ast.ThenError{Error: p.tok.Pos}
		p.next()
		p.next()
		t.Name, t.Args = p.namedCall()
		p.expectClose(token.RPAREN)
		p.expectNewline()
		return t
	case p.at(token.REQUEST):
		t := &ast.ThenRequest{Request: p.tok.Pos}
		p.next()
		p.next()
		t.System = p.parseIdent()
		p.expect(token.DOT)
		t.Name, t.Args = p.namedCall()
		p.expectClose(token.RPAREN)
		p.expectNewline()
		return t
	case p.atWord("matches"), p.atWord("contains"), p.atWord("excludes"):
		t := &ast.ThenMatches{Matches: p.tok.Pos, Form: rowsForm(p.tok.Text)}
		p.next()
		t.Fields = p.parseArgs()
		p.expectNewline()
		return t
	}
	x := p.parseExpr()
	call, ok := x.(*ast.CallExpr)
	sel, ok2 := (*ast.SelectorExpr)(nil), false
	if ok {
		sel, ok2 = call.Fun.(*ast.SelectorExpr)
	}
	if !ok2 || sel.Safe || sel.Sel.Name != "matches" && sel.Sel.Name != "contains" && sel.Sel.Name != "excludes" {
		if !isBad(x) {
			p.errorExpected(wantMatches)
		}
		p.syncLine()
		from, to := p.badSpan(from)
		return &ast.BadStmt{From: from, To: to}
	}
	t := &ast.ThenMatches{Call: p.testCallOf(sel.X), Matches: sel.Sel.Pos(), Form: rowsForm(sel.Sel.Name), Fields: call.Args}
	p.expectNewline()
	return t
}

// rowsForm is the form of a check of rows: contains or excludes; "" for matches.
func rowsForm(word string) string {
	if word == "matches" {
		return ""
	}
	return word
}

// namedCall reads name or name(arguments) inside a check.
func (p *parser) namedCall() (*ast.Ident, *ast.ArgList) {
	name := p.parseIdent()
	if p.at(token.LPAREN) {
		return name, p.parseArgs()
	}
	return name, nil
}
