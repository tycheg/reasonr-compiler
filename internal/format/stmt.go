package format

import (
	"github.com/tycheg/reasonr-compiler/internal/ast"
	"github.com/tycheg/reasonr-compiler/internal/source"
)

// stmts prints an indented body under a heading.
func (p *printer) stmts(b *ast.Block) doc { return body(p, b.List, p.stmt) }

func (p *printer) stmt(s ast.Stmt) doc {
	switch s := s.(type) {
	case *ast.TestCall:
		return p.testCall(s)
	case *ast.TimeOffset:
		return p.timeOffset(s)
	case *ast.LetStmt:
		d := cat(text("let "), p.ident(s.Name))
		if s.Type != nil {
			d = cat(d, text(" "), p.typ(s.Type))
		}
		return cat(d, text(" = "), p.expr(s.Value))
	case *ast.AssignStmt:
		return cat(p.expr(s.Target), text(" = "), p.expr(s.Value))
	case *ast.IfStmt:
		return p.ifStmt(s)
	case *ast.PrepareStmt:
		return cat(text("prepare"), p.trailing(s.Prepare+source.Pos(len("prepare"))), p.stmts(s.Body))
	case *ast.ForStmt:
		return cat(text("for "), p.ident(s.Var), text(" in "), p.expr(s.X), p.trailing(s.X.End()), p.stmts(s.Body))
	case *ast.WhileStmt:
		return cat(text("while "), p.expr(s.Cond), p.trailing(s.Cond.End()), p.stmts(s.Body))
	case *ast.BranchStmt:
		return text(s.Tok.String())
	case *ast.ReturnStmt:
		if s.Result == nil {
			return text("return")
		}
		return cat(text("return "), p.expr(s.Result))
	case *ast.ExprStmt:
		if s.To != nil {
			if c, ok := s.X.(*ast.CallExpr); ok {
				// The recipient of a notification is its last argument to:.
				args := *c.Args
				args.Args = append(append([]*ast.Arg(nil), c.Args.Args...),
					&ast.Arg{Name: &ast.Ident{NamePos: s.ToPos, Name: "to"}, Colon: s.ToPos, Value: s.To})
				return cat(p.expr(c.Fun), p.args(&args))
			}
		}
		return p.expr(s.X)
	case *ast.DeleteStmt:
		if b, ok := s.X.(*ast.BracketExpr); ok && len(b.Elems) == 1 {
			return cat(text("delete("), p.expr(b.Elems[0]), text(")"))
		}
		return cat(text("cancel("), p.expr(s.X), text(")"))
	case *ast.MatchStmt:
		return p.matchStmt(s)
	case *ast.ForgetStmt:
		return cat(text("forget("), p.expr(s.X), text(")"))
	}
	panic("format: unexpected statement")
}

func (p *printer) ifStmt(s *ast.IfStmt) doc {
	d := cat(text("if "), p.expr(s.Cond), p.trailing(s.Cond.End()), p.stmts(s.Body))
	if s.Else == nil {
		return d
	}
	// Comments before else that do not belong to the body by indentation.
	d = cat(d, hardline, p.ownLines(s.ElsePos))
	switch e := s.Else.(type) {
	case *ast.IfStmt:
		return cat(d, text("else "), p.ifStmt(e))
	case *ast.Block:
		return cat(d, text("else"), p.trailing(s.ElsePos+source.Pos(len("else"))), p.stmts(e))
	}
	panic("format: unexpected else branch")
}

func (p *printer) matchStmt(s *ast.MatchStmt) doc {
	type part struct {
		pos, end source.Pos
		d        func() doc
	}
	var parts []part
	for _, arm := range s.Arms {
		arm := arm
		parts = append(parts, part{arm.Pos(), arm.End(), func() doc {
			var vals concat
			for i, v := range arm.Values {
				if i > 0 {
					vals = append(vals, text(", "))
				}
				vals = append(vals, p.ident(v))
			}
			return cat(vals, p.trailing(arm.Values[len(arm.Values)-1].End()), p.stmts(arm.Body))
		}})
	}
	if s.Else != nil {
		parts = append(parts, part{s.ElsePos, s.Else.End(), func() doc {
			return cat(text("else"), p.trailing(s.ElsePos+source.Pos(len("else"))), p.stmts(s.Else))
		}})
	}
	l := &lines{p: p}
	for _, pt := range parts {
		l.add(pt.pos, pt.end, pt.d)
	}
	return cat(text("match "), p.expr(s.X), p.trailing(s.X.End()), indent(hardline, l.doc()))
}
