package module

import (
	"strings"

	"github.com/tycheg/reasonr-compiler/internal/ast"
	"github.com/tycheg/reasonr-compiler/internal/diag"
	"github.com/tycheg/reasonr-compiler/internal/std"
)

// stdPrefix starts the names of the standard traits: std.Role.
const stdPrefix = "std."

// usesStdTraits reports whether a type includes a standard trait.
func (p *Program) usesStdTraits() bool {
	for _, d := range p.Decls {
		if e, ok := d.(*ast.EntityDecl); ok && e.Traits != nil {
			for _, t := range e.Traits.List {
				if n := traitName(t); n != nil && strings.HasPrefix(n.Name, stdPrefix) {
					return true
				}
			}
		}
	}
	return false
}

// addStdTraits adds the standard role traits (plan 0029) to traits by their
// std. names and declares the value RoleGrants in each context whose types
// include one, unless the context declares it.
func (p *Program) addStdTraits(traits map[string]*ast.TraitDecl, bag *diag.Bag) {
	if !p.usesStdTraits() {
		return
	}
	gf, diags := p.Generate(std.RolesName, std.Roles)
	if gf == nil || diag.HasErrors(diags) {
		bag.Append(diags...)
		return
	}
	var value *ast.ValueDecl
	for _, d := range gf.AST.Decls {
		switch d := d.(type) {
		case *ast.TraitDecl:
			traits[stdPrefix+d.Name.Name] = d
		case *ast.ValueDecl:
			value = d
		}
	}
	declared := map[string]bool{}
	for _, d := range p.Decls {
		if n := declName(d); n != nil {
			declared[p.key(d, n.Name)] = true
		}
	}
	for _, d := range p.Decls {
		e, ok := d.(*ast.EntityDecl)
		if !ok || e.Traits == nil || value == nil {
			continue
		}
		uses := false
		for _, t := range e.Traits.List {
			if n := traitName(t); n != nil && strings.HasPrefix(n.Name, stdPrefix) {
				uses = true
			}
		}
		key := p.key(e, value.Name.Name)
		if !uses || declared[key] {
			continue
		}
		declared[key] = true
		file := p.FileAt(e.Pos())
		if file == nil {
			continue
		}
		// The value is parsed again for the context, so it is declared there.
		vf, diags := p.Generate(file.Rel+"#"+std.RolesName, std.Roles)
		if vf == nil || diag.HasErrors(diags) {
			continue
		}
		g := *vf
		g.Context, g.Dep = file.Context, file.Dep
		p.Files = append(p.Files, &g)
		for _, vd := range g.AST.Decls {
			if v, ok := vd.(*ast.ValueDecl); ok {
				p.Decls = append(p.Decls, v)
			}
		}
	}
}

// traitName is the name of a trait reference: Named, Catalog<Row>, std.Role
// or std.Role<Admin>; nil when it is not a name.
func traitName(ref ast.TypeExpr) *ast.Ident {
	switch r := ref.(type) {
	case *ast.NamedType:
		switch {
		case len(r.Path) == 1:
			return r.Path[0]
		case len(r.Path) == 2 && r.Path[0].Name+"." == stdPrefix:
			return &ast.Ident{NamePos: r.Path[0].Pos(), Name: stdPrefix + r.Path[1].Name}
		}
	case *ast.GenericType:
		return r.Name
	}
	return nil
}
