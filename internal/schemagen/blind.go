package schemagen

import (
	"slices"

	"github.com/tycheg/reasonr-compiler/internal/ast"
	"github.com/tycheg/reasonr-compiler/internal/model"
	"github.com/tycheg/reasonr-compiler/internal/token"
	"github.com/tycheg/reasonr-compiler/internal/types"
)

// blindWrites marks the counters of a type (plan 0032), inferred with no
// syntax:
//   - a commutative event: each assignment is f = f + e or f = f - e, where
//     f is a numeric field and e reads only the event's parameters;
//   - a blind write: a command whose statements only raise commutative
//     events of its type from its parameters, so it reads nothing.
func blindWrites(d *types.Decl, t *model.TypeInfo) {
	if d.Kind != types.EntityDecl && d.Kind != types.ActorDecl || d.Owner != nil {
		return
	}
	events := map[string][]model.FieldRef{} // commutative events → the fields
	for i := range t.Methods {
		mi := &t.Methods[i]
		m := d.Method(mi.Name)
		if m == nil || mi.Kind != model.MethodEvent {
			continue
		}
		e, ok := m.Node.(*ast.EventDecl)
		if !ok {
			continue
		}
		if fields, ok := commutative(e, d, t); ok {
			mi.Increments = fields
			events[mi.Name] = fields
		}
	}
	for i := range t.Methods {
		mi := &t.Methods[i]
		m := d.Method(mi.Name)
		if m == nil || mi.Kind != model.MethodCommand {
			continue
		}
		if c, ok := m.Node.(*ast.CommandDecl); ok {
			mi.Increments, mi.Blind = blind(c, events)
		}
	}
}

// commutative returns the fields event e adds to, if each of its
// statements is f = f ± (an expression of its parameters).
func commutative(e *ast.EventDecl, d *types.Decl, t *model.TypeInfo) ([]model.FieldRef, bool) {
	if e.Body == nil || len(e.Body.List) == 0 {
		return nil, false
	}
	params := names(e.Params)
	var fields []model.FieldRef
	for _, s := range e.Body.List {
		as, ok := s.(*ast.AssignStmt)
		if !ok {
			return nil, false
		}
		target, ok := as.Target.(*ast.Ident)
		if !ok {
			return nil, false
		}
		f := d.Field(target.Name)
		fi := t.Field(target.Name)
		if f == nil || fi == nil || !numeric(f.Type) {
			return nil, false
		}
		bin, ok := as.Value.(*ast.BinaryExpr)
		if !ok || bin.Op != token.ADD && bin.Op != token.SUB {
			return nil, false
		}
		if x, ok := bin.X.(*ast.Ident); !ok || x.Name != target.Name || !only(bin.Y, params) {
			return nil, false
		}
		if slices.Contains(fields, fi.Ref) {
			return nil, false // twice: the second reads the first
		}
		fields = append(fields, fi.Ref)
	}
	return fields, true
}

// blind returns the fields command c adds to, if it is a blind write.
func blind(c *ast.CommandDecl, events map[string][]model.FieldRef) ([]model.FieldRef, bool) {
	if c.Body == nil || len(c.Body.List) == 0 || c.Create.IsValid() {
		return nil, false
	}
	params := names(c.Params)
	var fields []model.FieldRef
	for _, s := range c.Body.List {
		es, ok := s.(*ast.ExprStmt)
		if !ok {
			return nil, false
		}
		call, ok := es.X.(*ast.CallExpr)
		if !ok {
			return nil, false
		}
		fn, ok := call.Fun.(*ast.Ident)
		if !ok {
			return nil, false
		}
		ev, ok := events[fn.Name]
		if !ok {
			return nil, false
		}
		for _, a := range call.Args.Args {
			if !only(a.Value, params) {
				return nil, false
			}
		}
		for _, f := range ev {
			if !slices.Contains(fields, f) {
				fields = append(fields, f)
			}
		}
	}
	return fields, true
}

func names(l *ast.ParamList) map[string]bool {
	out := map[string]bool{}
	if l != nil {
		for _, p := range l.List {
			out[p.Name.Name] = true
		}
	}
	return out
}

// only reports whether x reads only the names given and literals: no
// field, no call, no load.
func only(x ast.Expr, names map[string]bool) bool {
	ok := true
	ast.Inspect(x, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.Ident:
			if !names[n.Name] {
				ok = false
			}
		case *ast.CallExpr, *ast.BracketExpr, *ast.SearchExpr, *ast.SelectorExpr:
			ok = false
		}
		return ok
	})
	return ok
}

func numeric(t types.Type) bool {
	b, ok := t.(*types.Basic)
	return ok && (b.Kind == types.Int || b.Kind == types.Bigint || b.Kind == types.Float || b.Kind == types.Decimal)
}
