package module

import (
	"strings"

	"github.com/tycheg/reasonr-compiler/internal/ast"
	"github.com/tycheg/reasonr-compiler/internal/diag"
	"github.com/tycheg/reasonr-compiler/internal/token"
)

// TypeMarks are the semantic annotations of aggregates and actors (plan
// 0026): @recent — queried mostly by the newest records; @append — written
// once, rarely changed; @large — grows without bound.
var TypeMarks = map[string]bool{"recent": true, "append": true, "large": true}

// IndexMarks are the semantic annotations of indexes: @recent.
var IndexMarks = map[string]bool{"recent": true}

// checkMarks reviews the semantic annotations of types and indexes: an
// unknown one is a warning, since it changes no behavior and a model stays
// valid on any engine; the standard ones take no arguments, and a declared
// one (annotation near(radius duration?)) takes the arguments it declares.
// The declarations leave the program: the type checker does not see them.
func (p *Program) checkMarks(bag *diag.Bag) {
	declared := map[string]*ast.AnnotationDecl{} // by full name
	decls := p.Decls[:0]
	for _, d := range p.Decls {
		if a, ok := d.(*ast.AnnotationDecl); ok {
			full := qualified(p.Context(a), a.Name.Name)
			if prev := declared[full]; prev != nil {
				bag.Add(diag.E0101, rangeOf(a.Name), a.Name.Name, "annotations must be unique").Note(rangeOf(prev.Name), "declared here")
				continue
			}
			declared[full] = a
			p.Annotations = append(p.Annotations, a)
			continue
		}
		decls = append(decls, d)
	}
	p.Decls = decls
	p.MarkNames = map[*ast.Annotation]string{}
	check := func(at ast.Node, list []*ast.Annotation, known map[string]bool, what string) {
		for _, a := range list {
			name := a.Name.Name
			d := declared[name]
			if d == nil && !strings.Contains(name, ".") {
				d = declared[qualified(p.Context(at), name)]
			}
			switch {
			case d != nil:
				p.MarkNames[a] = qualified(p.Context(d), d.Name.Name)
				markArgs(bag, a, d)
			case !known[name]:
				bag.Add(diag.W1290, rangeOf(a), name, what)
			case a.Args != nil:
				bag.Add(diag.E1290, rangeOf(a), name)
			}
		}
	}
	for _, d := range p.Decls {
		e, ok := d.(*ast.EntityDecl)
		if !ok {
			continue
		}
		check(e, e.Marks, TypeMarks, "a type")
		for _, m := range e.Members {
			if ix, ok := m.(*ast.IndexDecl); ok {
				check(e, ix.Marks, IndexMarks, "an index")
			}
		}
	}
}

func qualified(ctx, name string) string {
	if ctx == "" {
		return name
	}
	return ctx + "." + name
}

// markArgs checks the arguments of a declared annotation: named literals of
// the declared parameters' types, every required one given (E1291).
func markArgs(bag *diag.Bag, a *ast.Annotation, d *ast.AnnotationDecl) {
	given := map[string]bool{}
	if a.Args != nil {
		for _, arg := range a.Args.Args {
			if arg.Name == nil {
				bag.Add(diag.E1291, rangeOf(arg.Value), a.Name.Name, "an argument is named: radius: 5m")
				continue
			}
			given[arg.Name.Name] = true
			var param *ast.Param
			for _, pr := range d.Params.List {
				if pr.Name.Name == arg.Name.Name {
					param = pr
				}
			}
			if param == nil {
				bag.Add(diag.E1291, rangeOf(arg.Name), a.Name.Name, "no parameter "+arg.Name.Name)
				continue
			}
			if want := markType(param.Type); !literalOf(arg.Value, want) {
				bag.Add(diag.E1291, rangeOf(arg.Value), a.Name.Name, arg.Name.Name+" is a "+want+" literal")
			}
		}
	}
	for _, pr := range d.Params.List {
		if _, opt := pr.Type.(*ast.OptionalType); !opt && pr.Default == nil && !given[pr.Name.Name] {
			bag.Add(diag.E1291, rangeOf(a), a.Name.Name, "missing "+pr.Name.Name)
		}
	}
}

// markType is the scalar type name of an annotation parameter.
func markType(t ast.TypeExpr) string {
	if o, ok := t.(*ast.OptionalType); ok {
		t = o.Elem
	}
	if n, ok := t.(*ast.NamedType); ok && len(n.Path) == 1 {
		return n.Path[0].Name
	}
	return ""
}

// literalOf reports whether x is a literal of the scalar type want.
func literalOf(x ast.Expr, want string) bool {
	if u, ok := x.(*ast.UnaryExpr); ok && u.Op == token.SUB {
		x = u.X
	}
	l, ok := x.(*ast.BasicLit)
	if !ok {
		return false
	}
	switch want {
	case "int", "bigint":
		return l.Kind == token.INT
	case "float", "decimal":
		return l.Kind == token.INT || l.Kind == token.DECIMAL
	case "string":
		return l.Kind == token.STRING
	case "bool":
		return l.Kind == token.TRUE || l.Kind == token.FALSE
	case "duration":
		return l.Kind == token.DURATION
	}
	return false
}
