package module

import (
	"strings"

	"github.com/tycheg/reasonr-compiler/internal/ast"
	"github.com/tycheg/reasonr-compiler/internal/diag"
	"github.com/tycheg/reasonr-compiler/internal/source"
)

// SortsEnum is the enumeration @sorts of query q of type typ declares: the
// type and the query names with a capital and Sort (RideActiveSort).
func SortsEnum(typ, q string) string {
	return typ + strings.ToUpper(q[:1]) + q[1:] + "Sort"
}

// expandSorts declares the enumeration of each query's @sorts (plan 0026):
// a value per named order, in the order of the annotation, so the first is
// the default. A parameter of the enumeration chooses the order in
// .sort(param); the checker and the lowering read the orders from the query.
func (p *Program) expandSorts(bag *diag.Bag) {
	names := map[string]bool{}
	for _, d := range p.Decls {
		if n := declName(d); n != nil {
			names[p.key(d, n.Name)] = true
		}
	}
	var enums []ast.Decl
	for _, d := range p.Decls {
		var typ *ast.Ident
		var members []ast.Member
		switch e := d.(type) {
		case *ast.EntityDecl:
			typ, members = e.Name, e.Members
		case *ast.ProjectionDecl:
			typ, members = e.Name, e.Members
		default:
			continue
		}
		for _, m := range members {
			q, ok := m.(*ast.QueryDecl)
			if !ok || q.Sorts == nil {
				continue
			}
			if ed := p.sortsEnum(d, typ, q, names, bag); ed != nil {
				enums = append(enums, ed)
			}
		}
	}
	p.Decls = append(p.Decls, enums...)
}

func (p *Program) sortsEnum(at ast.Decl, typ *ast.Ident, q *ast.QueryDecl, names map[string]bool, bag *diag.Bag) *ast.EnumDecl {
	a := q.Sorts
	r := source.Range{Start: a.Pos(), End: a.End()}
	if len(a.Sorts) == 0 {
		bag.Add(diag.E1232, r, "@sorts names its orders: @sorts(newest: [desc(at)], oldest: [at])")
		return nil
	}
	name := SortsEnum(typ.Name, q.Name.Name)
	if names[p.key(at, name)] {
		bag.Add(diag.E1232, r, "the name "+name+" of the sorts enumeration is taken")
		return nil
	}
	ed := &ast.EnumDecl{Enum: a.At, Name: &ast.Ident{NamePos: a.At, Name: name}, EndPos: a.End()}
	seen := map[string]bool{}
	for _, o := range a.Sorts {
		// A reported order stays out, and the enumeration is still declared,
		// so the query does not report its parameter type as unknown.
		if seen[o.Name.Name] {
			bag.Add(diag.E1232, rangeOf(o.Name), "the order "+o.Name.Name+" is named twice")
			continue
		}
		seen[o.Name.Name] = true
		if len(o.Keys) == 0 {
			bag.Add(diag.E1232, rangeOf(o.Name), "the order "+o.Name.Name+" has no keys")
			continue
		}
		ed.Values = append(ed.Values, &ast.EnumValue{Name: &ast.Ident{NamePos: o.Name.Pos(), Name: o.Name.Name}})
	}
	names[p.key(at, name)] = true
	return ed
}
