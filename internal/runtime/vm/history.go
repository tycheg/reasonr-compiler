package vm

import (
	"fmt"
	"strings"

	"github.com/tycheg/reasonr-compiler/internal/model"
	"github.com/tycheg/reasonr-compiler/internal/runtime/bytecode"
)

// historyFunc is the number of the history built-in (plan 0028).
var historyFunc = bytecode.IntrinsicIndex("history")

// history runs history(id, pageReq) in a query of entity owner: a page of
// rows of the value type s.Type, filled by field name (name, at, args).
func (r *run) history(owner model.TypeRef, s *bytecode.Site, regs []model.Value) (model.Value, error) {
	he, ok := r.env.(model.HistoryEnv)
	if !ok {
		return model.None, fmt.Errorf("%w: history", ErrUnsupported)
	}
	id, req := regs[s.Args[0]], regs[s.Args[1]]
	paged := req.Kind == model.KindPageRequest
	size, cursor := 0, ""
	if paged {
		pr := r.a.Elems(req)
		size = int(pr[0].Int())
		if pr[1].Kind == model.KindString {
			cursor = r.a.Text(pr[1])
		}
	} else {
		size = int(req.Int())
	}
	if size < 1 || size > maxPage {
		return model.None, fmt.Errorf("%w: history size %d", ErrLimit, size)
	}
	entries, next, err := he.History(r.ctx, r.a, owner, id, size, cursor)
	if err != nil {
		return model.None, fmt.Errorf("Env.History: %w", err)
	}
	row := r.m.schema.Type(s.Type)
	if row == nil {
		return model.None, fmt.Errorf("%w: history row type %d", ErrInternal, s.Type)
	}
	a := r.a
	page := a.Mark()
	list := a.Mark()
	for i := range entries {
		e := &entries[i]
		if strings.HasPrefix(e.Event, "_") {
			continue // the generated code's own events (a machine's _statusEntered) are not history
		}
		rec := a.Mark()
		for _, f := range row.Fields {
			switch f.Name {
			case "name":
				a.Push(a.String(e.Event))
			case "at":
				a.Push(model.Timestamp(e.At))
			case "args":
				m := a.Mark()
				for _, arg := range e.Args {
					a.Push(a.String(arg.Name))
					a.Push(a.String(arg.Value))
				}
				a.Push(a.End(model.KindMap, 0, m))
			default:
				a.Push(model.None)
			}
		}
		a.Push(a.End(model.KindRecord, s.Type, rec))
	}
	rows := a.End(model.KindList, 0, list)
	if !paged {
		return rows, nil
	}
	a.Push(rows)
	if next == "" {
		a.Push(model.None)
	} else {
		a.Push(a.String(next))
	}
	return a.End(model.KindPage, 0, page), nil
}
