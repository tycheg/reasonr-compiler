package module

import (
	"github.com/tycheg/reasonr-compiler/internal/ast"
	"github.com/tycheg/reasonr-compiler/internal/diag"
)

// ACLHolder is the name of the generated type that holds the queries of the
// ACL of source in a bounded context (plan 0026).
func ACLHolder(source string) string { return "Acl" + source }

// expandACLQueries moves the queries of each ACL into a generated virtual
// projection of its bounded context, Acl<Source>: a type the schema keeps
// for its code and no store keeps records of (plan 0026). The queries stay
// where they are written, so the checker sees them inside the ACL.
func (p *Program) expandACLQueries(bag *diag.Bag) {
	names := map[string]bool{}
	for _, d := range p.Decls {
		if n := declName(d); n != nil {
			names[p.key(d, n.Name)] = true
		}
	}
	for _, d := range p.Decls {
		a, ok := d.(*ast.ACLDecl)
		if !ok || a.Source == nil {
			continue
		}
		var queries []ast.Member
		for _, m := range a.Members {
			if q, ok := m.(*ast.QueryDecl); ok {
				queries = append(queries, q)
			}
		}
		if len(queries) == 0 {
			continue
		}
		name := ACLHolder(a.Source.Name)
		if names[p.key(a, name)] {
			bag.Add(diag.E0101, rangeOf(a.Source), name, "the type holding the ACL's queries is named so")
			continue
		}
		pos := a.Source.Pos()
		holder := &ast.ProjectionDecl{Projection: a.ACL, Name: &ast.Ident{NamePos: pos, Name: name}, EndPos: a.End()}
		holder.Members = append([]ast.Member{&ast.IDDecl{ID: pos, Type: named(pos, "uuid")}}, queries...)
		p.Decls = append(p.Decls, holder)
		if p.Virtual == nil {
			p.Virtual = map[ast.Decl]bool{}
		}
		p.Virtual[holder] = true
	}
}
