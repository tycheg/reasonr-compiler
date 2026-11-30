package sema

import (
	"slices"
	"strings"

	"github.com/tycheg/reasonr-compiler/internal/ast"
	"github.com/tycheg/reasonr-compiler/internal/diag"
	"github.com/tycheg/reasonr-compiler/internal/types"
)

// Permissions and granted scopes as values (plan 0029). A Permission is
// written as the path of a public command or query (Driver.Suspend,
// Drivers.Driver.Suspend) or the name of a group, and a Scope as the name
// of a scope (North, Drivers.North). The compiler checks the name, and the
// value is a string at run time.

// PermissionGroup is a group of permissions: permissions(Name, [paths]).
type PermissionGroup struct {
	Name        string // full: Context.Name, or Name in a flat module
	Decl        *ast.PermissionsDecl
	Permissions []string
}

var (
	tPermission = types.Basics["Permission"]
	tScope      = types.Basics["Scope"]
)

// collectGroup collects a permissions(…) declaration.
func (c *checker) collectGroup(d *ast.PermissionsDecl) {
	full := qualify(c.prog.Context(d), d.Name.Name)
	for _, g := range c.info.PermissionGroups {
		if g.Name == full {
			c.bag.Add(diag.E0101, rangeOf(d.Name), d.Name.Name, "permission groups must be unique").
				Note(rangeOf(g.Decl.Name), noteDeclared)
			return
		}
	}
	c.info.PermissionGroups = append(c.info.PermissionGroups, &PermissionGroup{Name: full, Decl: d})
}

// checkGroups checks the lists of the permission groups: each item is a
// permission, not another group.
func (c *checker) checkGroups() {
	for _, g := range c.info.PermissionGroups {
		b := c.newBody(ctxDefault, nil, nil)
		b.check(g.Decl.List, &types.Set{Elem: tPermission})
		l, ok := g.Decl.List.(*ast.BracketExpr)
		if !ok {
			c.bag.Add(diag.E1254, rangeOf(g.Decl.List), c.sourceText(g.Decl.List), "a group lists permissions: [Driver.Suspend, Driver.Reinstate]")
			continue
		}
		for _, x := range l.Elems {
			name, ok := c.info.Names[x]
			switch {
			case !ok:
			case c.group(name) != nil:
				c.bag.Add(diag.E1254, rangeOf(x), c.sourceText(x), "a group lists permissions, not other groups")
			default:
				g.Permissions = append(g.Permissions, name)
			}
		}
		slices.Sort(g.Permissions)
		g.Permissions = slices.Compact(g.Permissions)
	}
}

func (c *checker) group(full string) *PermissionGroup {
	for _, g := range c.info.PermissionGroups {
		if g.Name == full {
			return g
		}
	}
	return nil
}

// permissions are the permissions of the model: the public commands and
// queries a configurable actor may call, by full path. They are computed
// once, after the access lists are resolved.
func (c *checker) permissions() []string {
	if c.info.Permissions != nil {
		return c.info.Permissions
	}
	out := []string{}
	for _, d := range c.info.DeclList {
		for _, m := range d.Methods {
			if m.Public() && c.configurableAccess(d, m) {
				out = append(out, d.Name+"."+m.Name)
			}
		}
	}
	slices.Sort(out)
	c.info.Permissions = out
	return out
}

// configurableAccess reports whether the access list of method m of d
// admits a configurable actor.
func (c *checker) configurableAccess(d *types.Decl, m *types.Method) bool {
	var l *ast.AccessList
	switch n := m.Node.(type) {
	case *ast.CommandDecl:
		l = n.Access
	case *ast.QueryDecl:
		l = n.Access
	}
	if l == nil {
		return false
	}
	for _, id := range l.Names {
		a, ok := c.info.Access[id]
		if !ok {
			continue
		}
		switch a.Kind {
		case AccessActor:
			if configurable(a.Actor) {
				return true
			}
		case AccessField:
			if t, ok := types.Unwrap(a.Field.Type).(*types.ID); ok && configurable(t.Owner) {
				return true
			}
		case AccessSelf:
			if configurable(d) {
				return true
			}
		}
	}
	return false
}

func configurable(d *types.Decl) bool {
	e, ok := d.Node.(*ast.EntityDecl)
	return ok && d.Kind == types.ActorDecl && e.Configurable.IsValid()
}

// nameValue checks a Permission or Scope literal where one is expected:
// x is a path that names no value. It returns false when x is a value
// (a local, a parameter, a field), which the ordinary check handles.
func (b *body) nameValue(x ast.Expr, want types.Type) (types.Type, bool) {
	bt, ok := types.Unwrap(want).(*types.Basic)
	if !ok || bt.Kind != types.Permission && bt.Kind != types.Scope {
		return nil, false
	}
	p := path(x)
	if p == nil || b.lookupQuiet(p[0].Name) != nil || b.fieldNamed(p[0].Name) {
		return nil, false
	}
	c := b.c
	if bt.Kind == types.Scope {
		if name := c.scopeNamed(x, names(p)); name != "" {
			c.info.Names[x] = name
		} else {
			c.bag.Add(diag.E1255, rangeOf(x), c.sourceText(x))
		}
		return bt, true
	}
	if name := c.permissionNamed(x, names(p)); name != "" {
		c.info.Names[x] = name
	} else {
		c.bag.Add(diag.E1254, rangeOf(x), c.sourceText(x), "a public command or query a configurable actor may call (Driver.Suspend), or a group of permissions(…)")
	}
	return bt, true
}

// permissionNamed resolves a permission path: a method of a type or a
// group; "" when there is none.
func (c *checker) permissionNamed(at ast.Node, p []string) string {
	if len(p) > 1 {
		if d, n := c.lookupPrefix(at, p[:len(p)-1]); d != nil && n == len(p)-1 {
			if m := d.Method(p[len(p)-1]); m != nil {
				full := d.Name + "." + m.Name
				if _, ok := slices.BinarySearch(c.permissions(), full); ok {
					return full
				}
				return ""
			}
		}
	}
	return c.namedIn(at, p, func(full string) bool { return c.group(full) != nil })
}

// scopeNamed resolves the name of a scope; "" when there is none.
func (c *checker) scopeNamed(at ast.Node, p []string) string {
	return c.namedIn(at, p, func(full string) bool {
		for _, s := range c.prog.Scopes {
			if qualify(c.prog.Context(s.Decl), s.Decl.Name.Name) == full {
				return true
			}
		}
		return false
	})
}

// namedIn resolves Name in the bounded context of at, or Context.Name; in
// tests and outside bounded contexts a short name unique in the project.
func (c *checker) namedIn(at ast.Node, p []string, exists func(full string) bool) string {
	switch len(p) {
	case 1:
		if full := qualify(c.ctxOf(at), p[0]); exists(full) {
			return full
		}
		if ctx := c.ctxOf(at); ctx == "" || c.inTest(at) {
			found := ""
			for name := range c.contexts {
				if full := name + "." + p[0]; exists(full) {
					if found != "" {
						return ""
					}
					found = full
				}
			}
			return found
		}
	case 2:
		if full := strings.Join(p, "."); c.contexts[p[0]] && exists(full) {
			return full
		}
	}
	return ""
}
