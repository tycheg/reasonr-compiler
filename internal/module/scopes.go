package module

import (
	"strconv"

	"github.com/tycheg/reasonr-compiler/internal/ast"
	"github.com/tycheg/reasonr-compiler/internal/diag"
	"github.com/tycheg/reasonr-compiler/internal/source"
	"github.com/tycheg/reasonr-compiler/internal/token"
)

// Scope is a scope lowered to a query of its type (plan 0029). The engine
// runs the query for a caller of the actor type: it returns a value with a
// mode (0 nothing, 1 everything, 2 the filter) and the constants of the
// filter conditions, and the engine joins the conditions to searches and
// checks loaded records and commands against them.
type Scope struct {
	Decl   *ast.ScopeDecl
	Actor  ast.Decl // the actor's declaration
	Target ast.Decl // the restricted type's declaration (after the query is added)
	target int      // its index in Decls: later scopes of the type copy it again
	// TargetName and ActorName are the full names of the types: Context.Name,
	// or Name in a flat module; later lowerings copy declarations again.
	TargetName, ActorName string
	Default               bool
	Query                 string // the generated query of the target
	Conds                 []ScopeCond
}

// ScopeCond is a condition of a scope filter: field Path Op the constant
// number Const of the query's value (field Const+1, after mode).
type ScopeCond struct {
	Path  []string
	Op    token.Kind // EQ, NE, LT, LE, GT, GE or IN
	Const int
}

// Scope modes: the first field of the value a scope query returns.
const (
	ScopeNothing = 0
	ScopeAll     = 1
	ScopeFilter  = 2
)

// expandScopes lowers the scopes of the program into queries and value
// types and removes them from Decls (plan 0029).
func (p *Program) expandScopes(bag *diag.Bag) {
	var scopes []*ast.ScopeDecl
	decls := p.Decls[:0]
	for _, d := range p.Decls {
		if s, ok := d.(*ast.ScopeDecl); ok {
			scopes = append(scopes, s)
			continue
		}
		decls = append(decls, d)
	}
	p.Decls = decls
	if len(scopes) == 0 {
		return
	}
	types := map[string]int{} // a type by context and name → its index in Decls
	for i, d := range p.Decls {
		switch d := d.(type) {
		case *ast.EntityDecl:
			if d.Owner == nil {
				types[p.key(d, d.Name.Name)] = i
			}
		case *ast.ProjectionDecl:
			types[p.key(d, d.Name.Name)] = i
		case *ast.ValueDecl:
			types[p.key(d, d.Name.Name)] = i
		case *ast.EnumDecl:
			types[p.key(d, d.Name.Name)] = i
		}
	}
	for _, sd := range scopes {
		if s := p.expandScope(sd, types, bag); s != nil {
			p.Scopes = append(p.Scopes, s)
		}
	}
	// Each scope adds its query to a new copy of its type: all of them
	// point to the last copy.
	for _, s := range p.Scopes {
		if s.target >= 0 && s.target < len(p.Decls) {
			s.Target = p.Decls[s.target]
		}
	}
}

func (p *Program) expandScope(sd *ast.ScopeDecl, types map[string]int, bag *diag.Bag) *Scope {
	name := sd.Name.Name
	header := func(n ast.Node, msg string) *Scope {
		bag.Add(diag.E1252, source.Range{Start: n.Pos(), End: n.End()}, name, msg)
		return nil
	}
	if len(sd.Params.List) != 1 || sd.Params.List[0].Name.Name != "me" {
		return header(sd.Params, "it has one parameter, me: scope "+name+"(me Actor) Type")
	}
	at, ok := sd.Params.List[0].Type.(*ast.NamedType)
	if !ok || len(at.Path) != 1 {
		return header(sd.Params.List[0].Type, "the type of me is an actor of this bounded context")
	}
	ai, ok := types[p.key(sd, at.Path[0].Name)]
	actor, _ := p.Decls[ai].(*ast.EntityDecl)
	if !ok || actor == nil || !actor.IsActor {
		return header(at, at.Path[0].Name+" is not an actor of this bounded context")
	}
	ti, ok := types[p.key(sd, sd.Target.Name)]
	var members []ast.Member
	switch t := p.Decls[ti].(type) {
	case *ast.EntityDecl:
		members = t.Members
	case *ast.ProjectionDecl:
		members = t.Members
	default:
		ok = false
	}
	if !ok {
		return header(sd.Target, sd.Target.Name+" is not an aggregate, an actor or a projection of this bounded context")
	}
	fields := map[string]*ast.FieldDecl{}
	for _, m := range members {
		if f, ok := m.(*ast.FieldDecl); ok {
			fields[f.Name.Name] = f
		}
	}
	valueName := "ScopeOf" + name
	if _, dup := types[p.key(sd, valueName)]; dup {
		return header(sd.Name, "the name "+valueName+" is taken")
	}
	ast.Inspect(sd.Body, func(n ast.Node) bool {
		if s, ok := n.(*ast.SearchExpr); ok {
			bag.Add(diag.E1250, source.Range{Start: s.Pos(), End: s.End()})
		}
		return true
	})
	locals := map[string]bool{}
	ast.Inspect(sd.Body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.LetStmt:
			locals[n.Name.Name] = true
		case *ast.ForStmt:
			locals[n.Var.Name] = true
		}
		return true
	})
	l := &scopeLowering{name: name, fields: fields, locals: locals, bag: bag, value: valueName}
	body := l.block(sd.Body)
	if l.failed {
		return nil
	}
	// The value: the mode, then one constant per condition.
	pos := sd.Name.Pos()
	vd := &ast.ValueDecl{Value: sd.Scope, Name: &ast.Ident{NamePos: pos, Name: valueName}, EndPos: sd.End()}
	vd.Members = append(vd.Members, &ast.FieldDecl{Name: &ast.Ident{NamePos: pos, Name: "mode"}, Type: named(pos, "int")})
	for i, c := range l.shape {
		ft := fields[c.Path[0]].Type
		if o, ok := ft.(*ast.OptionalType); ok {
			ft = o.Elem
		}
		if c.Op == token.IN {
			ft = &ast.GenericType{Name: &ast.Ident{NamePos: ft.Pos(), Name: "set"}, Lt: ft.Pos(), Args: []ast.TypeExpr{ft}, Gt: ft.End()}
		}
		vd.Members = append(vd.Members, &ast.FieldDecl{Name: &ast.Ident{NamePos: pos, Name: "c" + strconv.Itoa(i)},
			Type: &ast.OptionalType{Elem: ft, Question: ft.End()}})
	}
	q := &ast.QueryDecl{Doc: sd.Doc, Query: sd.Scope, Name: &ast.Ident{NamePos: pos, Name: "_scope" + name},
		Params: &ast.ParamList{Lparen: sd.Params.Lparen, Rparen: sd.Params.Rparen}, Result: named(sd.Target.Pos(), valueName),
		Body: body, ScopeActor: at.Path[0]}
	var target ast.Decl
	switch t := p.Decls[ti].(type) {
	case *ast.EntityDecl:
		cp := *t
		cp.Members = append(append([]ast.Member(nil), t.Members...), q)
		target = &cp
	case *ast.ProjectionDecl:
		cp := *t
		cp.Members = append(append([]ast.Member(nil), t.Members...), q)
		target = &cp
	}
	p.Decls[ti] = target
	p.Decls = append(p.Decls, vd)
	full := func(n string) string {
		if ctx := p.Context(sd); ctx != "" {
			return ctx + "." + n
		}
		return n
	}
	return &Scope{Decl: sd, Actor: actor, Target: target, target: ti, TargetName: full(sd.Target.Name), ActorName: full(at.Path[0].Name),
		Default: sd.Default, Query: q.Name.Name, Conds: l.shape}
}

func named(pos source.Pos, name string) *ast.NamedType {
	return &ast.NamedType{Path: []*ast.Ident{{NamePos: pos, Name: name}}}
}

// scopeLowering rewrites the returns of a scope body into values of the
// scope's query; the filter of every return has the same conditions.
type scopeLowering struct {
	name   string
	value  string
	fields map[string]*ast.FieldDecl
	locals map[string]bool
	bag    *diag.Bag
	shape  []ScopeCond
	shaped bool
	failed bool
}

func (l *scopeLowering) fail(n ast.Node, msg string) {
	l.bag.Add(diag.E1251, source.Range{Start: n.Pos(), End: n.End()}, l.name, msg)
	l.failed = true
}

// block copies a block with its returns rewritten; other statements are shared.
func (l *scopeLowering) block(b *ast.Block) *ast.Block {
	if b == nil {
		return nil
	}
	out := &ast.Block{Start: b.Start, EndPos: b.EndPos, List: make([]ast.Stmt, len(b.List))}
	for i, s := range b.List {
		out.List[i] = l.stmt(s)
	}
	return out
}

func (l *scopeLowering) stmt(s ast.Stmt) ast.Stmt {
	switch s := s.(type) {
	case *ast.ReturnStmt:
		return l.ret(s)
	case *ast.IfStmt:
		cp := *s
		cp.Body = l.block(s.Body)
		if s.Else != nil {
			cp.Else = l.stmt(s.Else)
		}
		return &cp
	case *ast.Block:
		return l.block(s)
	case *ast.ForStmt:
		cp := *s
		cp.Body = l.block(s.Body)
		return &cp
	case *ast.WhileStmt:
		cp := *s
		cp.Body = l.block(s.Body)
		return &cp
	case *ast.MatchStmt:
		cp := *s
		cp.Arms = make([]*ast.MatchArm, len(s.Arms))
		for i, a := range s.Arms {
			ca := *a
			ca.Body = l.block(a.Body)
			cp.Arms[i] = &ca
		}
		cp.Else = l.block(s.Else)
		return &cp
	}
	return s
}

// ret turns return true, return false and return filter into the value.
func (l *scopeLowering) ret(r *ast.ReturnStmt) ast.Stmt {
	if r.Result == nil {
		l.fail(r, "a scope returns true, false or a filter")
		return r
	}
	pos := r.Result.Pos()
	mode := ScopeFilter
	var consts []ast.Expr
	if lit, ok := r.Result.(*ast.BasicLit); ok && (lit.Kind == token.TRUE || lit.Kind == token.FALSE) {
		mode = ScopeNothing
		if lit.Kind == token.TRUE {
			mode = ScopeAll
		}
	} else {
		var shape []ScopeCond
		if !l.atoms(r.Result, &shape, &consts) {
			return r
		}
		if !l.shaped {
			l.shape, l.shaped = shape, true
		} else if !sameShape(l.shape, shape) {
			l.fail(r.Result, "every filter of a scope has the same conditions in the same order; the constants may differ")
			return r
		}
	}
	args := &ast.ArgList{Lparen: pos, Rparen: r.Result.End()}
	args.Args = append(args.Args, &ast.Arg{Name: &ast.Ident{NamePos: pos, Name: "mode"}, Colon: pos,
		Value: &ast.BasicLit{ValuePos: pos, Kind: token.INT, Raw: strconv.Itoa(mode), Value: strconv.Itoa(mode)}})
	for i, c := range consts {
		args.Args = append(args.Args, &ast.Arg{Name: &ast.Ident{NamePos: c.Pos(), Name: "c" + strconv.Itoa(i)}, Colon: c.Pos(), Value: c})
	}
	call := &ast.CallExpr{Fun: &ast.Ident{NamePos: pos, Name: l.value}, Args: args}
	return &ast.ReturnStmt{Return: r.Return, Result: call}
}

var scopeOps = map[token.Kind]bool{token.EQ: true, token.NE: true, token.LT: true, token.LE: true, token.GT: true, token.GE: true, token.IN: true}

// atoms splits a filter into conditions joined by &&: field op constant,
// a bool field, or !field.
func (l *scopeLowering) atoms(x ast.Expr, shape *[]ScopeCond, consts *[]ast.Expr) bool {
	add := func(field string, op token.Kind, c ast.Expr) bool {
		if l.readsField(c) {
			l.fail(c, "the value of a condition is a constant computed by the scope; it reads no field of "+l.name)
			return false
		}
		*shape = append(*shape, ScopeCond{Path: []string{field}, Op: op, Const: len(*consts)})
		*consts = append(*consts, c)
		return true
	}
	switch x := x.(type) {
	case *ast.ParenExpr:
		return l.atoms(x.X, shape, consts)
	case *ast.BinaryExpr:
		if x.Op == token.AND {
			return l.atoms(x.X, shape, consts) && l.atoms(x.Y, shape, consts)
		}
		if id, ok := x.X.(*ast.Ident); ok && scopeOps[x.Op] && l.isField(id) {
			return add(id.Name, x.Op, x.Y)
		}
	case *ast.InExpr:
		if id, ok := x.X.(*ast.Ident); ok && !x.Not && l.isField(id) {
			return add(id.Name, token.IN, x.Y)
		}
	case *ast.Ident:
		if l.isField(x) {
			return add(x.Name, token.EQ, &ast.BasicLit{ValuePos: x.Pos(), Kind: token.TRUE, Raw: "true", Value: "true"})
		}
	case *ast.UnaryExpr:
		if id, ok := x.X.(*ast.Ident); ok && x.Op == token.NOT && l.isField(id) {
			return add(id.Name, token.EQ, &ast.BasicLit{ValuePos: x.Pos(), Kind: token.FALSE, Raw: "false", Value: "false"})
		}
	}
	l.fail(x, "a filter is conditions joined by &&: field == value, !=, <, <=, >, >=, field in values, a bool field or !field")
	return false
}

func (l *scopeLowering) isField(id *ast.Ident) bool {
	return l.fields[id.Name] != nil && !l.locals[id.Name]
}

// readsField reports whether an expression names a field of the type.
func (l *scopeLowering) readsField(x ast.Expr) bool {
	found := false
	ast.Inspect(x, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.SelectorExpr:
			ast.Inspect(n.X, func(m ast.Node) bool {
				if id, ok := m.(*ast.Ident); ok && l.isField(id) {
					found = true
				}
				return !found
			})
			return false // a selector's name is a field of its receiver
		case *ast.Arg:
			if n.Value != nil && l.readsField(n.Value) {
				found = true
			}
			return false // an argument name is not a field
		case *ast.Ident:
			if l.isField(n) {
				found = true
			}
		}
		return !found
	})
	return found
}

func sameShape(a, b []ScopeCond) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i].Op != b[i].Op || a[i].Path[0] != b[i].Path[0] {
			return false
		}
	}
	return true
}
