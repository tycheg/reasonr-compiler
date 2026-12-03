package vm

import (
	"fmt"

	"github.com/tycheg/reasonr-compiler/internal/model"
	"github.com/tycheg/reasonr-compiler/internal/runtime/bytecode"
)

// An entity or projection record in a register is the fields per the
// schema, then the identifier, which rec.id reads. The engine returns Find
// rows the same way.

// load reads record [id] in a query: the record with the identifier or none.
func (r *run) load(t model.TypeRef, id model.Value) (model.Value, error) {
	if id.Kind == model.KindNone {
		return model.None, nil
	}
	state, _, exists, err := r.env.Load(r.ctx, r.a, t, id)
	if err != nil {
		return model.None, fmt.Errorf("Env.Load: %w", err)
	}
	if !exists {
		return model.None, nil
	}
	a := r.a
	m := a.Mark()
	for _, f := range a.Fields(state) {
		a.Push(f)
	}
	a.Push(id)
	return a.End(model.KindRecord, t, m), nil
}

// find runs a search by a template: condition values, the page and the
// limit come from registers. The result is a list of records or a page.
func (r *run) find(fd *bytecode.Find, regs []model.Value) (model.Value, error) {
	conds := r.conds[:0]
	for _, c := range fd.Where {
		if c.Optional && regs[c.Value].Kind == model.KindNone {
			continue // .filter: an absent value does not restrict
		}
		conds = append(conds, model.Cond{Field: c.Field, Op: c.Op, Value: regs[c.Value]})
	}
	r.conds = conds
	s := &r.spec
	*s = model.FindSpec{Type: fd.Type, Index: model.NoIndex, Where: conds, Sort: fd.Sort, Cursor: model.None}
	if fd.Index >= 0 {
		s.Index = model.IndexRef(fd.Index)
	}
	if fd.SortBy != bytecode.NoReg {
		// @sorts: the value chooses the order; none is the first (plan 0026).
		c := fd.Sorts[0]
		if v := regs[fd.SortBy]; v.Kind == model.KindEnum && int(v.Lo) < len(fd.Sorts) {
			c = fd.Sorts[v.Lo]
		}
		s.Sort, s.Index = c.Keys, model.NoIndex
		if c.Index >= 0 {
			s.Index = model.IndexRef(c.Index)
		}
	}
	number := 0
	if fd.Page != bytecode.NoReg {
		pr := r.a.Elems(regs[fd.Page])
		s.Page, s.Size, s.Cursor = true, int(pr[0].Int()), pr[1]
		if s.Size < 1 || s.Size > maxPage {
			return model.None, fmt.Errorf("%w: page size %d", ErrLimit, s.Size)
		}
		if len(pr) > 2 && pr[2].Kind == model.KindInt {
			if number = int(pr[2].Int()); number < 1 {
				return model.None, fmt.Errorf("%w: page number %d", ErrLimit, number)
			}
		}
	}
	if fd.Limit != bytecode.NoReg {
		s.Limit = int(regs[fd.Limit].Int())
		if s.Limit < 0 || s.Limit > maxPage {
			return model.None, fmt.Errorf("%w: limit %d", ErrLimit, s.Limit)
		}
	}
	var rows model.Rows
	var total model.Value
	var err error
	if number > 0 {
		rows, total, err = r.numbered(s, number)
	} else {
		rows, err = r.env.Find(r.ctx, r.a, s)
	}
	if err != nil {
		return model.None, fmt.Errorf("Env.Find: %w", err)
	}
	if rows.Records.Kind != model.KindList {
		rows.Records = r.a.End(model.KindList, 0, r.a.Mark())
	}
	if !s.Page {
		return rows.Records, nil
	}
	var totals model.Value
	if fd.Totals != nil {
		if totals, err = r.totals(s, fd.Totals); err != nil {
			return model.None, err
		}
	}
	m := r.a.Mark()
	r.a.Push(rows.Records)
	r.a.Push(rows.Next)
	if fd.Totals != nil || number > 0 {
		r.a.Push(totals) // none without .totals
	}
	if number > 0 {
		r.a.Push(total)
	}
	return r.a.End(model.KindPage, 0, m), nil
}

// PagesLimit bounds numbered pages: they reach the first 1,000 records of a
// search, and a larger total reads as the limit, as a count of .totals does.
const PagesLimit = TotalsLimit

// numbered reads page number of search s (a table with page numbers): the
// records up to its end, bounded by PagesLimit, without the cursor's
// keyset; the page has no next cursor and its total is the records' count
// under the same conditions.
func (r *run) numbered(s *model.FindSpec, number int) (model.Rows, model.Value, error) {
	start := (number - 1) * s.Size
	q := *s
	q.Page, q.Cursor, q.Limit = false, model.None, min(start+s.Size, PagesLimit)
	found, err := r.env.Find(r.ctx, r.a, &q)
	if err != nil {
		return model.Rows{}, model.None, err
	}
	var all []model.Value
	if found.Records.Kind == model.KindList {
		all = r.a.Elems(found.Records)
	}
	count := len(all)
	if count == q.Limit && q.Limit < PagesLimit {
		// The page is full: the count reads on to the limit.
		q.Limit = PagesLimit
		more, err := r.env.Find(r.ctx, r.a, &q)
		if err != nil {
			return model.Rows{}, model.None, err
		}
		if more.Records.Kind == model.KindList {
			count = len(r.a.Elems(more.Records))
		}
	}
	m := r.a.Mark()
	for i := start; i < len(all); i++ {
		r.a.Push(all[i])
	}
	return model.Rows{Records: r.a.End(model.KindList, 0, m), Next: model.None}, model.Int(int64(count)), nil
}

// TotalsLimit bounds each count of .totals (plan 0026): a larger count
// reads as the limit, so a board never scans a table.
const TotalsLimit = 1000

// totals counts the records of search s by each value of the enumeration
// field path, under the same conditions and without the page.
func (r *run) totals(s *model.FindSpec, path model.FieldPath) (model.Value, error) {
	ti := r.m.schema.Type(s.Type)
	if ti == nil || len(path) != 1 || int(path[0]) >= len(ti.Fields) {
		return model.None, fmt.Errorf("%w: totals by field %v", ErrInternal, path)
	}
	et := ti.Fields[path[0]].Type
	en := r.m.schema.Type(et.Ref)
	if et.Kind != model.KindEnum || en == nil {
		return model.None, fmt.Errorf("%w: totals by a field that is not an enumeration", ErrInternal)
	}
	counts := make([]int, len(en.Enum))
	for i := range en.Enum {
		q := *s
		q.Where = append(append([]model.Cond(nil), s.Where...), model.Cond{Field: path, Op: model.OpEq, Value: model.Enum(et.Ref, i)})
		q.Page, q.Size, q.Cursor, q.Limit = false, 0, model.None, TotalsLimit
		rows, err := r.env.Find(r.ctx, r.a, &q)
		if err != nil {
			return model.None, fmt.Errorf("Env.Find: %w", err)
		}
		if rows.Records.Kind == model.KindList {
			counts[i] = len(r.a.Elems(rows.Records))
		}
	}
	m := r.a.Mark()
	for i, v := range en.Enum {
		r.a.Push(r.a.String(v))
		r.a.Push(model.Int(int64(counts[i])))
	}
	return r.a.End(model.KindMap, 0, m), nil
}
