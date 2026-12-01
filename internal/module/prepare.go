package module

import (
	"github.com/tycheg/reasonr-compiler/internal/ast"
	"github.com/tycheg/reasonr-compiler/internal/diag"
	"github.com/tycheg/reasonr-compiler/internal/source"
)

// PreparedParam is the parameter that carries a command's prepared values.
const PreparedParam = "_prepared"

// expandPrepares lowers the prepare block of each command (plan 0026):
//
//   - the block becomes a private query _prepare<Command> of the type with
//     the command's parameters, returning a value Prepared<Type><Command>
//     of its top-level lets, which declare their types (two types of a
//     context may each have a command of one name);
//   - the command gets the parameter _prepared and begins with a let of each
//     prepared value from it.
//
// The engine runs the query in the admission phase and passes its result.
func (p *Program) expandPrepares(bag *diag.Bag) {
	names := map[string]bool{}
	for _, d := range p.Decls {
		if n := declName(d); n != nil {
			names[p.key(d, n.Name)] = true
		}
	}
	actors := map[string]bool{}
	for _, d := range p.Decls {
		if e, ok := d.(*ast.EntityDecl); ok && e.IsActor {
			actors[p.key(e, e.Name.Name)] = true
		}
	}
	for i, d := range p.Decls {
		e, ok := d.(*ast.EntityDecl)
		if !ok || e.Owner != nil {
			continue
		}
		var out *ast.EntityDecl
		for j, m := range e.Members {
			c, ok := m.(*ast.CommandDecl)
			if !ok || c.Body == nil || len(c.Body.List) == 0 {
				continue
			}
			pr, ok := c.Body.List[0].(*ast.PrepareStmt)
			if !ok {
				continue
			}
			value := "Prepared" + e.Name.Name + c.Name.Name
			if names[p.key(e, value)] {
				bag.Add(diag.E1231, rangeOf(c.Name), "the name "+value+" of the prepared values is taken")
				continue
			}
			vd, q, cmd := p.lowerPrepare(e, c, pr, value, actors, bag)
			if out == nil {
				cp := *e
				cp.Members = append([]ast.Member(nil), e.Members...)
				out = &cp
			}
			if vd == nil {
				// Reported: the command goes on without its prepare, so the
				// checker does not repeat the error.
				cp := *c
				cp.Body = &ast.Block{Start: c.Body.Start, EndPos: c.Body.EndPos, List: c.Body.List[1:]}
				out.Members[j] = &cp
				continue
			}
			out.Members[j] = cmd
			out.Members = append(out.Members, q)
			p.Decls = append(p.Decls, vd)
			names[p.key(e, value)] = true
			if p.Prepares == nil {
				p.Prepares = map[*ast.CommandDecl]string{}
			}
			p.Prepares[cmd] = q.Name.Name
		}
		if out != nil {
			p.Decls[i] = out
		}
	}
}

func (p *Program) lowerPrepare(e *ast.EntityDecl, c *ast.CommandDecl, pr *ast.PrepareStmt, value string, actors map[string]bool,
	bag *diag.Bag) (*ast.ValueDecl, *ast.QueryDecl, *ast.CommandDecl) {
	pos := pr.Prepare
	var lets []*ast.LetStmt
	ok := true
	for _, s := range pr.Body.List {
		if l, isLet := s.(*ast.LetStmt); isLet {
			if l.Type == nil {
				bag.Add(diag.E1231, rangeOf(l.Name), "a let of prepare declares its type: let "+l.Name.Name+" Type = …")
				ok = false
				continue
			}
			lets = append(lets, l)
		}
	}
	for _, s := range c.Body.List[1:] {
		if inner, isPrepare := s.(*ast.PrepareStmt); isPrepare {
			bag.Add(diag.E1231, source.Range{Start: inner.Prepare, End: inner.Prepare + 7}, "a command has one prepare, its first statement")
			ok = false
		}
	}
	if !ok {
		return nil, nil, nil
	}
	vd := &ast.ValueDecl{Value: pos, Name: &ast.Ident{NamePos: pos, Name: value}, EndPos: pr.End()}
	args := &ast.ArgList{Lparen: pos, Rparen: pr.End()}
	for _, l := range lets {
		vd.Members = append(vd.Members, &ast.FieldDecl{Name: &ast.Ident{NamePos: l.Name.Pos(), Name: l.Name.Name}, Type: l.Type})
		args.Args = append(args.Args, &ast.Arg{Name: &ast.Ident{NamePos: l.Name.Pos(), Name: l.Name.Name}, Colon: l.Name.Pos(),
			Value: &ast.Ident{NamePos: l.Name.Pos(), Name: l.Name.Name}})
	}
	if len(lets) == 0 {
		bag.Add(diag.E1231, source.Range{Start: pos, End: pos + 7}, "prepare binds its values with let")
		return nil, nil, nil
	}
	// The query: the command's parameters, the block, then the value.
	params := &ast.ParamList{Lparen: c.Params.Lparen, Rparen: c.Params.Rparen}
	for _, prm := range c.Params.List {
		cp := *prm
		cp.Name = &ast.Ident{NamePos: prm.Name.Pos(), Name: prm.Name.Name}
		cp.Default = nil
		params.List = append(params.List, &cp)
	}
	body := &ast.Block{Start: pr.Body.Start, EndPos: pr.Body.EndPos}
	body.List = append(append(body.List, pr.Body.List...), &ast.ReturnStmt{Return: pr.End(),
		Result: &ast.CallExpr{Fun: &ast.Ident{NamePos: pos, Name: value}, Args: args}})
	q := &ast.QueryDecl{Query: pos, Name: &ast.Ident{NamePos: c.Name.Pos(), Name: "_prepare" + c.Name.Name}, Params: params,
		Result: named(pos, value), Body: body}
	if c.Access != nil {
		for _, n := range c.Access.Names {
			if actors[p.key(e, n.Name)] {
				if q.ScopeActor != nil {
					q.ScopeActor = nil // several actors: me is not one type
					break
				}
				q.ScopeActor = n
			}
		}
	}
	// The command: the parameter _prepared, a let of each value, the rest.
	cmd := *c
	cmd.Params = &ast.ParamList{Lparen: c.Params.Lparen, List: append(append([]*ast.Param(nil), c.Params.List...),
		&ast.Param{Name: &ast.Ident{NamePos: c.Params.Rparen, Name: PreparedParam}, Type: named(c.Params.Rparen, value)}), Rparen: c.Params.Rparen}
	cb := &ast.Block{Start: c.Body.Start, EndPos: c.Body.EndPos}
	for _, l := range lets {
		cb.List = append(cb.List, &ast.LetStmt{Let: l.Let, Name: &ast.Ident{NamePos: l.Name.Pos(), Name: l.Name.Name},
			Value: &ast.SelectorExpr{X: &ast.Ident{NamePos: l.Name.Pos(), Name: PreparedParam}, Sel: &ast.Ident{NamePos: l.Name.Pos(), Name: l.Name.Name}}})
	}
	cb.List = append(cb.List, c.Body.List[1:]...)
	cmd.Body = cb
	return vd, q, &cmd
}
