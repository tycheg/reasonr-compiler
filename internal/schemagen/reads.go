package schemagen

import (
	"sort"

	"github.com/tycheg/reasonr-compiler/internal/ast"
	"github.com/tycheg/reasonr-compiler/internal/sema"
	"github.com/tycheg/reasonr-compiler/internal/types"
)

// reads is the read set of a query (plan 0027): the stored types its body
// searches, loads by identifier or reads the history of, and those of the
// queries it calls, by full name. A live screen rereads only when a change
// touches one of them.
func (g *gen) reads(q *ast.QueryDecl, owner *types.Decl) []string {
	if g.readSets == nil {
		g.readSets = map[*ast.QueryDecl]map[string]bool{}
	}
	set := g.readSet(q, owner)
	out := make([]string, 0, len(set))
	for t := range set {
		out = append(out, t)
	}
	sort.Strings(out)
	return out
}

func (g *gen) readSet(q *ast.QueryDecl, owner *types.Decl) map[string]bool {
	if set, done := g.readSets[q]; done {
		return set
	}
	set := map[string]bool{}
	g.readSets[q] = set // a recursive call sees the set being filled
	if q.Body == nil {
		return set // an external query reads the system, not the store
	}
	ast.Inspect(q.Body, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.SearchExpr:
			if d := g.info.TypeRefs[x]; d != nil {
				set[d.Name] = true
			}
		case *ast.BracketExpr:
			if r, ok := types.Unwrap(g.info.Types[x]).(*types.Record); ok && r.Owner != nil {
				set[r.Owner.Name] = true
			}
		case *ast.CallExpr:
			c := g.info.Calls[x]
			switch {
			case c == nil:
			case c.Kind == sema.CallBuiltin && c.Builtin == "history" && owner != nil:
				set[owner.Name] = true
			case c.Kind == sema.CallQuery && c.Method != nil:
				if cq, ok := c.Method.Node.(*ast.QueryDecl); ok {
					for t := range g.readSet(cq, c.Decl) {
						set[t] = true
					}
				}
			}
		}
		return true
	})
	return set
}
