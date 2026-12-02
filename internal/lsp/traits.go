package lsp

import (
	"github.com/tycheg/reasonr-compiler/internal/ast"
)

// Traits (plan 0030) are not types: a type's copy of a trait's members is
// checked, the trait itself is not. A trait's name leads to the trait, a
// name in a trait to the trait's member, and a member a type takes from a
// trait to the trait's source (definition).

// traitTarget resolves a name in a trait list or in a trait; ok == false
// leaves the name to the usual resolution.
func (r *resolver) traitTarget(path []ast.Node, id *ast.Ident) (*target, bool) {
	for i := len(path) - 1; i >= 0; i-- {
		switch n := path[i].(type) {
		case *ast.TraitList:
			for _, ref := range n.List {
				if name := traitRefName(ref, id); name != "" {
					return r.trait(r.m.Program.Trait(n, name)), true
				}
			}
			return nil, false // a type argument
		case *ast.TraitDecl:
			if id == n.Name {
				return r.trait(n), true
			}
			if m := r.traitMember(n, id.Name, nil); m != nil {
				return &target{kind: tTraitMember, name: id.Name, member: m, def: memberIdent(m)}, true
			}
			return nil, false
		}
	}
	return nil, false
}

func (r *resolver) trait(t *ast.TraitDecl) *target {
	if t == nil {
		return nil
	}
	return &target{kind: tTrait, name: t.Name.Name, trait: t, def: t.Name}
}

// traitMember is the member of trait t or of the traits it includes named name.
func (r *resolver) traitMember(t *ast.TraitDecl, name string, seen map[*ast.TraitDecl]bool) ast.Member {
	if seen[t] {
		return nil
	}
	if seen == nil {
		seen = map[*ast.TraitDecl]bool{}
	}
	seen[t] = true
	for _, m := range t.Members {
		if id := memberIdent(m); id != nil && id.Name == name {
			return m
		}
	}
	if t.Traits != nil {
		for _, ref := range t.Traits.List {
			if inner := r.m.Program.Trait(t, refName(ref)); inner != nil {
				if m := r.traitMember(inner, name, seen); m != nil {
					return m
				}
			}
		}
	}
	return nil
}

// traitRefName is the trait name of a reference in a trait list when id
// names the trait (Archivable, std.Role): "" for a type argument.
func traitRefName(ref ast.TypeExpr, id *ast.Ident) string {
	switch r := ref.(type) {
	case *ast.NamedType:
		if n := len(r.Path); n > 0 && r.Path[n-1] == id {
			return refName(r)
		}
	case *ast.GenericType:
		if r.Name == id {
			return r.Name.Name
		}
	}
	return ""
}

// refName is the name a trait reference names: Archivable, std.Role.
func refName(ref ast.TypeExpr) string {
	switch r := ref.(type) {
	case *ast.NamedType:
		s := ""
		for i, p := range r.Path {
			if i > 0 {
				s += "."
			}
			s += p.Name
		}
		return s
	case *ast.GenericType:
		return r.Name.Name
	}
	return ""
}
