package format

import (
	"strings"

	"github.com/tycheg/reasonr-compiler/internal/ast"
	"github.com/tycheg/reasonr-compiler/internal/source"
)

// UI: apps, screens, layout, primitives, default, texts.

// app prints the annotations of an app (title, language, platforms, auto)
// on the line above it, and its layout.
func (p *printer) app(d *ast.AppDecl) doc {
	var anns []doc
	if d.Title != nil {
		anns = append(anns, cat(text("@title("), p.lit(d.Title), text(")")))
	}
	var items []ast.AppItem
	for _, it := range d.Items {
		switch it := it.(type) {
		case *ast.LanguageItem:
			anns = append(anns, cat(text("@language("), p.ident(it.Name), text(")")))
		case *ast.PlatformsItem:
			var names concat
			for i, id := range it.Names {
				if i > 0 {
					names = append(names, text(", "))
				}
				names = append(names, p.ident(id))
			}
			anns = append(anns, cat(text("@platforms("), names, text(")")))
		default:
			items = append(items, it)
		}
	}
	if d.IsAuto() {
		anns = append(anns, text("@auto"))
	}
	head := cat(annLine(anns), text("app"), p.access(d.Access), text(" "), p.ident(d.Name))
	if len(items) == 0 {
		return head
	}
	return cat(head, p.trailing(d.Name.End()), body(p, items, p.appItem))
}

// annLine is annotations on one line above a declaration.
func annLine(anns []doc) doc {
	if len(anns) == 0 {
		return nil
	}
	var d concat
	for i, a := range anns {
		if i > 0 {
			d = append(d, text(" "))
		}
		d = append(d, a)
	}
	return cat(d, hardline)
}

func (p *printer) appItem(it ast.AppItem) doc {
	switch it := it.(type) {
	case *ast.DefaultDecl:
		return p.defaultDecl(it)
	case ast.UINode:
		return p.node(it)
	}
	panic("format: unexpected app line")
}

func (p *printer) defaultDecl(d *ast.DefaultDecl) doc {
	out := cat(text("default("), p.typ(d.Type), text(", "), p.ident(d.Prim))
	if d.Args != nil {
		out = cat(out, p.args(d.Args))
	}
	return cat(out, text(")"))
}

func (p *printer) screen(d *ast.ScreenDecl) doc {
	var anns []doc
	if d.Title != nil {
		anns = append(anns, cat(text("@title("), p.lit(d.Title), text(")")))
	}
	head := cat(annLine(anns), text("screen "), p.ident(d.Name))
	end := d.Name.End()
	if d.Params != nil {
		head = cat(head, p.params(d.Params))
		end = d.Params.End()
	}
	return cat(head, p.trailing(end), p.nodes(d.Nodes))
}

// nodes prints the children of a node: the transitions are its properties, not lines.
func (p *printer) nodes(list []ast.UINode) doc {
	var lines []ast.UINode
	for _, n := range list {
		if _, ok := n.(*ast.OnNode); !ok {
			lines = append(lines, n)
		}
	}
	if len(lines) == 0 {
		return nil
	}
	return body(p, lines, p.node)
}

// props prints the parentheses of a node: the binding or the primitive
// first, then the arguments, the label, the condition and the transitions.
func (p *printer) props(first doc, args *ast.ArgList, label *ast.BasicLit, cond ast.Expr, children []ast.UINode) doc {
	var parts []doc
	if first != nil {
		parts = append(parts, first)
	}
	if args != nil {
		for _, a := range args.Args {
			if a.Name == nil {
				parts = append(parts, p.expr(a.Value))
			} else {
				parts = append(parts, cat(p.ident(a.Name), text(": "), p.expr(a.Value)))
			}
		}
	}
	if label != nil {
		parts = append(parts, cat(text("label: "), p.lit(label)))
	}
	if cond != nil {
		parts = append(parts, cat(text("visible: "), p.expr(cond)))
	}
	for _, c := range children {
		on, ok := c.(*ast.OnNode)
		if !ok {
			continue
		}
		ev := on.Event.Name
		name := "on" + strings.ToUpper(ev[:1]) + ev[1:]
		var to doc = text("back")
		if !on.IsBack() {
			to = p.ident(on.Screen)
			if on.Args != nil {
				to = cat(to, p.args(on.Args))
			}
		}
		parts = append(parts, cat(text(name+": "), to))
	}
	if len(parts) == 0 {
		return nil
	}
	var joined concat
	for i, d := range parts {
		if i > 0 {
			joined = append(joined, text(","), spaceline)
		}
		joined = append(joined, d)
	}
	return grp(text("("), indent(softline, joined, &ifBreak{brk: text(",")}), softline, text(")"))
}

// headerEnd is the end of a layout line: its trailing comment follows the
// properties, which may span lines.
func headerEnd(name *ast.Ident, rparen source.Pos) source.Pos {
	if rparen.IsValid() {
		return rparen + 1
	}
	return name.End()
}

// node prints a layout line and its children.
func (p *printer) node(n ast.UINode) doc {
	switch n := n.(type) {
	case *ast.PrimNode:
		var first doc
		if n.Binding != nil {
			first = p.binding(n.Binding)
		}
		d := cat(p.ident(n.Name), p.props(first, n.Args, n.Label, n.Cond, n.Children))
		return cat(d, p.trailing(headerEnd(n.Name, n.Rparen)), p.nodes(n.Children))
	case *ast.FieldNode:
		var first doc
		if n.Prim != nil {
			first = p.ident(n.Prim)
			if n.PrimArgs != nil {
				first = cat(first, p.args(n.PrimArgs))
			}
		}
		d := cat(p.ident(n.Name), p.props(first, nil, n.Label, n.Cond, n.Children))
		return cat(d, p.trailing(headerEnd(n.Name, n.Rparen)), p.nodes(n.Children))
	}
	panic("format: unexpected layout line")
}

func (p *printer) binding(b *ast.Binding) doc {
	var d doc
	if b.Target != nil {
		d = cat(listNoComma(p, "[", b.Target.Lbrack, b.Target.Elems, b.Target.Rbrack, "]", p.expr), text("."), p.ident(b.Method))
	} else {
		d = p.ident(b.Type)
		if b.Method != nil {
			d = cat(d, text("."), p.ident(b.Method))
		}
	}
	if b.Args != nil {
		d = cat(d, p.args(b.Args))
	}
	return d
}

// ---------------------------------------------------------------------------
// Primitives

func (p *printer) primitive(d *ast.PrimitiveDecl) doc {
	head := cat(text("primitive "), p.ident(d.Name))
	end := d.Name.End()
	if l := d.TypeParams; l != nil {
		head = cat(head, list(p, "<", l.Lt, l.List, l.Gt, ">", func(tp *ast.TypeParam) doc {
			if tp.Constraint == nil {
				return p.ident(tp.Name)
			}
			return cat(p.ident(tp.Name), text(" "), p.ident(tp.Constraint))
		}))
		end = l.End()
	}
	if l := d.Params; l != nil {
		head = cat(head, list(p, "(", l.Lparen, l.List, l.Rparen, ")", p.primParam))
		end = l.End()
	}
	if len(d.Items) == 0 {
		return head
	}
	return cat(head, p.trailing(end), body(p, d.Items, p.primItem))
}

func (p *printer) primParam(pp *ast.PrimParam) doc {
	d := p.ident(pp.Name)
	if pp.Query != nil {
		d = cat(d, p.params(pp.Query))
	}
	d = cat(d, text(" "), p.typ(pp.Type))
	switch {
	case pp.IsAuto():
		d = cat(d, text(" = auto"))
	case pp.Default != nil:
		d = cat(d, text(" = "), p.expr(pp.Default))
	}
	return d
}

func (p *printer) primItem(it ast.PrimItem) doc {
	switch it := it.(type) {
	case *ast.BindsItem:
		return cat(text("binds("), bindWhat(p, it.Kind, it.Type), text(")"))
	case *ast.PartItem:
		var d doc = text("children")
		if !it.Children {
			d = cat(text("part "), p.ident(it.Name))
		}
		if it.BindsPos.IsValid() {
			d = cat(d, text("("), bindWhat(p, it.Kind, it.Type), text(")"))
		}
		return d
	case *ast.PrimEvent:
		d := cat(text("event "), p.ident(it.Name))
		if it.Params != nil {
			d = cat(d, p.params(it.Params))
		}
		return d
	}
	panic("format: unexpected primitive line")
}

// bindWhat prints what a primitive or a part binds: a kind word, a type, or both.
func bindWhat(p *printer, kind string, t ast.TypeExpr) doc {
	switch {
	case kind != "" && t != nil:
		return cat(text(kind+" "), p.typ(t))
	case kind != "":
		return text(kind)
	case t != nil:
		return p.typ(t)
	}
	return nil
}

// ---------------------------------------------------------------------------
// Texts

func (p *printer) texts(d *ast.TextsDecl) doc {
	return cat(text("texts "), p.ident(d.Lang), p.trailing(d.Lang.End()), body(p, d.Entries, func(e *ast.TextEntry) doc {
		return cat(text(e.Key.String()+" "), p.expr(e.Value))
	}))
}
