package vm

import (
	"encoding/json"
	"fmt"
	"strings"
	"unicode"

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
			case "text":
				a.Push(a.String(eventText(r.m.schema.Type(owner), e)))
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

// eventText is what happened as people read it: the event's @title with
// its arguments, or its name in words (movedToBase: Moved to base).
func eventText(owner *model.TypeInfo, e *model.HistoryEntry) string {
	title := ""
	if owner != nil {
		for i := range owner.Methods {
			if mi := &owner.Methods[i]; mi.Kind == model.MethodEvent && mi.Name == e.Event {
				title = mi.Title
			}
		}
	}
	if title == "" {
		return Words(e.Event[strings.LastIndex(e.Event, ".")+1:])
	}
	args := map[string]string{}
	for _, arg := range e.Args {
		// A history argument is a string as it is, other values canonical
		// JSON: an identifier or a date reads without its quotes.
		v := arg.Value
		var s string
		if strings.HasPrefix(v, `"`) && json.Unmarshal([]byte(v), &s) == nil {
			v = s
		}
		args[arg.Name] = v
	}
	return Fill(title, func(name string) (string, bool) {
		v, ok := args[name]
		return v, ok
	})
}

// Fill substitutes the {parameter} placeholders of a @title text; a
// placeholder value does not know stays as it is.
func Fill(text string, value func(name string) (string, bool)) string {
	var b strings.Builder
	for {
		i := strings.IndexByte(text, '{')
		j := strings.IndexByte(text[i+1:], '}')
		if i < 0 || j < 0 {
			b.WriteString(text)
			return b.String()
		}
		name := text[i+1 : i+1+j]
		b.WriteString(text[:i])
		if v, ok := value(name); ok {
			b.WriteString(v)
		} else {
			b.WriteString("{" + name + "}")
		}
		text = text[i+j+2:]
	}
}

// Words is a name in words: movedToBase — Moved to base.
func Words(name string) string {
	var b strings.Builder
	for i, c := range name {
		switch {
		case i == 0:
			b.WriteRune(unicode.ToUpper(c))
		case unicode.IsUpper(c):
			b.WriteByte(' ')
			b.WriteRune(unicode.ToLower(c))
		default:
			b.WriteRune(c)
		}
	}
	return b.String()
}
