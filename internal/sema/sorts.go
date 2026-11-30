package sema

import (
	"github.com/tycheg/reasonr-compiler/internal/ast"
	"github.com/tycheg/reasonr-compiler/internal/diag"
	"github.com/tycheg/reasonr-compiler/internal/module"
	"github.com/tycheg/reasonr-compiler/internal/types"
)

// SortChoice is .sort(param) of a search in a query with @sorts (plan
// 0026): the parameter of the query's sorts enumeration and the orders it
// chooses, in the enumeration's order.
type SortChoice struct {
	Param   *ast.Ident
	Options []*ast.SortOption
}

// sortChoice checks .sort(name) where name is not a field of the record but
// a variable of a sorts enumeration: the search sorts by the order its
// value names. It returns false for an ordinary sort.
func (b *body) sortChoice(d *types.Decl, x *ast.SearchExpr) bool {
	if len(x.Sort) != 1 || x.Sort[0].Desc() || len(x.Sort[0].Path.Elems) != 1 {
		return false
	}
	id := x.Sort[0].Path.Elems[0]
	if recordField(d, id.Name) != nil {
		return false
	}
	o := b.lookupQuiet(id.Name)
	if o == nil {
		return false
	}
	e, ok := types.Unwrap(o.Type).(*types.Enum)
	if !ok {
		return false
	}
	var q *ast.QueryDecl
	if b.method != nil && b.owner != nil {
		q, _ = b.method.Node.(*ast.QueryDecl)
	}
	if q == nil || q.Sorts == nil || e.Decl.Name != module.SortsEnum(b.owner.Name, q.Name.Name) {
		want := "a query declares its orders with @sorts(name: [keys], …) and sorts by a parameter of its enumeration"
		if q != nil && q.Sorts != nil {
			want = "the query sorts by a parameter of its own enumeration " + module.SortsEnum(b.owner.Name, q.Name.Name)
		}
		b.c.bag.Add(diag.E1232, rangeOf(id), id.Name+" is a "+e.Decl.Name+", not a field of "+d.Name+": "+want)
		return true
	}
	b.expr(id, nil)
	for _, opt := range q.Sorts.Sorts {
		for _, k := range opt.Keys {
			b.sortKey(d, k)
		}
	}
	if b.c.info.Sorts == nil {
		b.c.info.Sorts = map[*ast.SearchExpr]*SortChoice{}
	}
	b.c.info.Sorts[x] = &SortChoice{Param: id, Options: q.Sorts.Sorts}
	return true
}
