package parser

import (
	"github.com/tycheg/reasonr-compiler/internal/ast"
	"github.com/tycheg/reasonr-compiler/internal/diag"
	"github.com/tycheg/reasonr-compiler/internal/source"
	"github.com/tycheg/reasonr-compiler/internal/token"
)

func (p *parser) parseStmtList() []ast.Stmt {
	var list []ast.Stmt
	p.blockLoop(func() {
		list = append(list, p.parseStmt())
	})
	return list
}

func (p *parser) parseStmt() ast.Stmt {
	if p.atWord("prepare") && p.peek(1).Kind == token.NEWLINE && p.peek(2).Kind == token.INDENT {
		s := &ast.PrepareStmt{Prepare: p.tok.Pos}
		p.next()
		p.expectNewline()
		s.Body = p.parseBlock(source.Range{Start: s.Prepare, End: s.Prepare + source.Pos(len("prepare"))}, whatPrepare)
		return s
	}
	switch p.tok.Kind {
	case token.LET:
		return p.parseLet()
	case token.IF:
		return p.parseIf()
	case token.FOR:
		s := &ast.ForStmt{For: p.tok.Pos}
		p.next()
		s.Var = p.parseIdent()
		s.In = p.expect(token.IN)
		s.X = p.parseExpr()
		p.expectNewline()
		s.Body = p.parseBlock(source.Range{Start: s.For, End: s.X.End()}, whatFor)
		return s
	case token.WHILE:
		s := &ast.WhileStmt{While: p.tok.Pos}
		p.next()
		s.Cond = p.parseExpr()
		p.expectNewline()
		s.Body = p.parseBlock(source.Range{Start: s.While, End: s.Cond.End()}, whatWhile)
		return s
	case token.BREAK, token.CONTINUE:
		s := &ast.BranchStmt{TokPos: p.tok.Pos, Tok: p.tok.Kind}
		p.next()
		p.expectNewline()
		return s
	case token.RETURN:
		s := &ast.ReturnStmt{Return: p.tok.Pos}
		p.next()
		if !p.atLineEnd() {
			s.Result = p.parseExpr()
		}
		p.expectNewline()
		return s
	case token.DELETE:
		// delete(martId): a projection row; the argument is the row's identifier.
		s := &ast.DeleteStmt{Delete: p.tok.Pos}
		p.next()
		if !p.at(token.LPAREN) {
			p.oldSyntax("delete without parentheses", "delete(rowId) for a row, cancel(timer) for a timer")
			s.X = &ast.BadExpr{From: s.Delete, To: p.prevEnd}
			p.expectNewline()
			return s
		}
		lp := p.tok.Pos
		p.next()
		x := p.parseExpr()
		rp := p.expectClose(token.RPAREN)
		s.X = &ast.BracketExpr{Lbrack: lp, Elems: []ast.Expr{x}, Rbrack: rp}
		p.expectNewline()
		return s
	case token.FORGET:
		s := &ast.ForgetStmt{Forget: p.tok.Pos}
		p.next()
		if !p.at(token.LPAREN) {
			p.oldSyntax("forget without parentheses", "forget(id)")
			s.X = &ast.BadExpr{From: s.Forget, To: p.prevEnd}
			p.expectNewline()
			return s
		}
		p.next()
		s.X = p.parseExpr()
		p.expectClose(token.RPAREN)
		p.expectNewline()
		return s
	case token.ELSE, token.IN, token.AND, token.OR,
		token.RPAREN, token.RBRACK, token.COMMA, token.DOT, token.COLON, token.ASSIGN:
		from := p.tok.Pos
		p.errorExpected(wantStmt)
		p.syncLine()
		from, to := p.badSpan(from)
		return &ast.BadStmt{From: from, To: to}
	}
	if p.atWord("match") && p.peek(1).Kind != token.ASSIGN && p.peek(1).Kind != token.LPAREN && p.peek(1).Kind != token.DOT {
		return p.parseMatch()
	}
	if p.tok.Kind.IsKeyword() && !startsExpr(p.tok.Kind) {
		// A declaration inside a body: for example, a forgotten DEDENT or an extra indent.
		from := p.tok.Pos
		p.errorExpected(wantStmt)
		p.syncLine()
		from, to := p.badSpan(from)
		return &ast.BadStmt{From: from, To: to}
	}
	return p.parseSimpleStmt()
}

// startsExpr reports whether a reserved word can start an expression.
func startsExpr(k token.Kind) bool {
	switch k {
	case token.NONE, token.TRUE, token.FALSE, token.NEW:
		return true
	}
	return false
}

func (p *parser) parseLet() *ast.LetStmt {
	s := &ast.LetStmt{Let: p.tok.Pos}
	p.next()
	s.Name = p.parseIdent()
	if !p.at(token.ASSIGN) {
		s.Type = p.parseType()
	}
	p.expect(token.ASSIGN)
	s.Value = p.parseExpr()
	p.expectNewline()
	return s
}

func (p *parser) parseIf() *ast.IfStmt {
	s := &ast.IfStmt{If: p.tok.Pos}
	p.next()
	s.Cond = p.parseExpr()
	p.expectNewline()
	s.Body = p.parseBlock(source.Range{Start: s.If, End: s.Cond.End()}, whatIf)
	if p.at(token.ELSE) {
		s.ElsePos = p.tok.Pos
		p.next()
		if p.at(token.IF) {
			s.Else = p.parseIf()
		} else {
			p.expectNewline()
			s.Else = p.parseBlock(source.Range{Start: s.ElsePos, End: s.ElsePos + 4}, whatElse)
		}
	}
	return s
}

// parseSimpleStmt parses an assignment or a call.
func (p *parser) parseSimpleStmt() ast.Stmt {
	if p.test > 0 && p.atTime() {
		return p.parseTimeOffset()
	}
	if p.test > 0 && p.atClock() {
		return p.parseClock()
	}
	if p.atWord("cancel") && p.peek(1).Kind == token.LPAREN {
		// cancel(timer): deleting a timer.
		s := &ast.DeleteStmt{Delete: p.tok.Pos}
		p.next()
		p.next()
		s.X = p.parseExpr()
		p.expectClose(token.RPAREN)
		p.expectNewline()
		return s
	}
	x := p.parseExpr()
	if p.test > 0 && !p.at(token.ASSIGN) {
		// In a test section a call is a step: a command or query[.as(who)].
		c := p.testCallOf(x)
		p.expectNewline()
		return c
	}
	if p.at(token.ASSIGN) {
		s := &ast.AssignStmt{Target: x, Assign: p.tok.Pos}
		p.next()
		s.Value = p.parseExpr()
		if _, ok := x.(*ast.Ident); !ok && !isBad(x) {
			p.error(source.Range{Start: x.Pos(), End: x.End()}, diag.E0014)
		}
		p.expectNewline()
		return s
	}
	s := &ast.ExprStmt{X: x}
	// The argument to: of a notification is its recipient; sema moves it
	// to s.To once it knows the call is a notification.
	if p.atWord("to") {
		p.oldSyntax("to after a notification", "the argument to: recipient")
	}
	if _, ok := x.(*ast.CallExpr); !ok && !isBad(x) {
		d := p.error(source.Range{Start: x.Pos(), End: x.End()}, diag.E0011)
		if b, ok := x.(*ast.BinaryExpr); ok && b.Op == token.EQ {
			d.Hint(hintAssign)
		}
	}
	p.expectNewline()
	return s
}

func isBad(x ast.Expr) bool {
	_, ok := x.(*ast.BadExpr)
	return ok
}

// parseMatch parses match over an enumeration value:
//
//	match status
//	  parked, incoming
//	    kill()
//	  else
//	    ignored()
func (p *parser) parseMatch() ast.Stmt {
	s := &ast.MatchStmt{Match: p.tok.Pos}
	p.next()
	s.X = p.parseExpr()
	p.expectNewline()
	if !p.openBody(source.Range{Start: s.Match, End: s.X.End()}, whatMatch) {
		s.EndPos = p.prevEnd
		return s
	}
	p.blockLoop(func() {
		if p.at(token.ELSE) {
			s.ElsePos = p.tok.Pos
			p.next()
			p.expectNewline()
			s.Else = p.parseBlock(source.Range{Start: s.ElsePos, End: s.ElsePos + 4}, whatElse)
			return
		}
		arm := &ast.MatchArm{}
		start := p.tok.Pos
		for {
			arm.Values = append(arm.Values, p.parseIdent())
			if !p.at(token.COMMA) {
				break
			}
			p.next()
		}
		p.expectNewline()
		arm.Body = p.parseBlock(source.Range{Start: start, End: p.prevEnd}, whatArm)
		s.Arms = append(s.Arms, arm)
	})
	p.expectDedent()
	s.EndPos = p.prevEnd
	return s
}
