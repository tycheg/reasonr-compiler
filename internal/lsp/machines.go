package lsp

import (
	"sort"
	"strings"

	"github.com/tycheg/reasonr-compiler/internal/ast"
	"github.com/tycheg/reasonr-compiler/internal/types"
)

// machineNote describes a state of a state machine (plan 0031): for each
// machine whose field has the enumeration, the states it moves to and from
// and the commands whose @when admits it. "" when no machine has it.
func machineNote(r *resolver, enum *types.Decl, state string) string {
	var notes []string
	for node, machines := range r.m.Program.Machines {
		owner := declOf(r, node)
		e, ok := node.(*ast.EntityDecl)
		if owner == nil || !ok {
			continue
		}
		for _, mc := range machines {
			f := owner.Field(mc.Field)
			if f == nil {
				continue
			}
			if en, ok := types.Unwrap(f.Type).(*types.Enum); !ok || en.Decl != enum {
				continue
			}
			var to, from []string
			for _, mv := range mc.Moves {
				if mv.From == state {
					to = append(to, mv.To)
				}
				if mv.To == state {
					from = append(from, mv.From)
				}
			}
			note := "**" + owner.Name + "." + mc.Field + "**: to " + list(to) + "; from " + list(from)
			if cmds := guarded(e, state); len(cmds) > 0 {
				note += "\n\n@when admits: " + strings.Join(cmds, ", ")
			}
			notes = append(notes, note)
		}
	}
	sort.Strings(notes)
	return strings.Join(notes, "\n\n")
}

// declOf is the type declared by a declaration node.
func declOf(r *resolver, node ast.Decl) *types.Decl {
	for _, d := range r.info.DeclList {
		if d.Node == node {
			return d
		}
	}
	return nil
}

// guarded lists the commands of e whose @when names the state.
func guarded(e *ast.EntityDecl, state string) []string {
	var out []string
	for _, m := range e.Members {
		c, ok := m.(*ast.CommandDecl)
		if !ok || c.When == nil || c.When.Args == nil {
			continue
		}
		found := false
		for _, a := range c.When.Args.Args {
			ast.Inspect(a.Value, func(n ast.Node) bool {
				if id, ok := n.(*ast.Ident); ok && id.Name == state {
					found = true
				}
				return !found
			})
		}
		if found {
			out = append(out, "`"+c.Name.Name+"`")
		}
	}
	return out
}

func list(states []string) string {
	if len(states) == 0 {
		return "—"
	}
	return "`" + strings.Join(states, "`, `") + "`"
}
