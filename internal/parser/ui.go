package parser

import (
	"github.com/tycheg/reasonr-compiler/internal/ast"
	"github.com/tycheg/reasonr-compiler/internal/diag"
	"github.com/tycheg/reasonr-compiler/internal/source"
	"github.com/tycheg/reasonr-compiler/internal/token"
)

// UI (RFC §22): apps, screens, layout, primitives, default, texts.

// parseApp reads [@title("…")] [@language(code)] [@platforms(…)] [@auto]
// app(access) Name and its layout.
func (p *parser) parseApp(doc *ast.CommentGroup, anns *annotations) *ast.AppDecl {
	d := &ast.AppDecl{AnnPos: anns.pos(), Doc: doc, App: p.tok.Pos}
	p.next()
	if d.Access = p.parseAccess(); d.Access == nil {
		p.errorExpected(quote("("))
	}
	d.Name = p.parseIdent()
	d.Title = p.titleOf(anns)
	if l := anns.take("language"); l != nil {
		d.Items = append(d.Items, &ast.LanguageItem{Language: l.Name.Pos(), Name: p.annIdent(l, 0)})
	}
	if pl := anns.take("platforms"); pl != nil {
		it := &ast.PlatformsItem{Platforms: pl.Name.Pos()}
		for i := range annArgs(pl) {
			it.Names = append(it.Names, p.annIdent(pl, i))
		}
		d.Items = append(d.Items, it)
	}
	if a := anns.take("auto"); a != nil {
		d.AutoPos = a.Name.Pos()
	}
	anns.done()
	if p.at(token.STRING) || p.atWord("auto") {
		p.oldSyntax("a title or auto after the app", `@title("…") and @auto above it`)
	}
	p.expectNewline()
	if p.at(token.INDENT) || !d.IsAuto() {
		if p.openBody(headerRange(d.App, d.Name), whatApp) {
			p.layout = true
			p.blockLoop(func() { d.Items = append(d.Items, p.parseAppItem()) })
			p.layout = false
			p.expectDedent()
		}
	}
	d.EndPos = p.prevEnd
	return d
}

// titleOf takes @title("…") from the annotations.
func (p *parser) titleOf(anns *annotations) *ast.BasicLit {
	t := anns.take("title")
	if t == nil {
		return nil
	}
	if lit, ok := annArg(t, 0).(*ast.BasicLit); ok && lit.Kind == token.STRING {
		return lit
	}
	p.error(source.Range{Start: t.Pos(), End: t.End()}, diag.E0012, wantString, "@title")
	return nil
}

// memberTitle takes @title("…") of a command, an event, an error or a
// notification: a string, its parameters in braces ("Approved as {callSign}").
func (p *parser) memberTitle(anns *annotations) ast.Expr {
	t := anns.take("title")
	if t == nil {
		return nil
	}
	switch x := annArg(t, 0).(type) {
	case *ast.BasicLit:
		if x.Kind == token.STRING {
			return x
		}
	case *ast.InterpString:
		return x
	}
	p.error(source.Range{Start: t.Pos(), End: t.End()}, diag.E0012, wantString, "@title")
	return nil
}

func (p *parser) parseAppItem() ast.AppItem {
	switch {
	case p.atWord("language") && p.peek(1).Kind == token.IDENT, p.atWord("platforms") && p.peek(1).Kind == token.IDENT:
		p.oldSyntax(p.tok.Text+" inside the app", "@"+p.tok.Text+"(…) above it")
		p.expectNewline()
		return &ast.BadNode{From: p.prevEnd, To: p.prevEnd}
	case p.atDefault():
		return p.parseDefault(p.doc(p.tok.Pos))
	}
	return p.parseNode().(ast.AppItem) // every layout node is also an app line
}

// atDefault: default Type or default with a constraint (enum, value).
func (p *parser) atDefault() bool {
	if !p.atWord("default") {
		return false
	}
	switch p.peek(1).Kind {
	case token.LPAREN, token.IDENT, token.ENUM, token.VALUE:
		return true
	}
	return false
}

// parseDefault reads default(Type, Primitive(args)).
func (p *parser) parseDefault(doc *ast.CommentGroup) *ast.DefaultDecl {
	d := &ast.DefaultDecl{Doc: doc, Default: p.tok.Pos}
	p.next()
	if !p.at(token.LPAREN) {
		p.oldSyntax("default Type Primitive", "default(Type, Primitive(…))")
		p.expectNewline()
		d.Type = &ast.BadType{From: p.prevEnd, To: p.prevEnd}
		d.Prim = &ast.Ident{NamePos: p.prevEnd}
		return d
	}
	p.next()
	p.uiTypes = true
	d.Type = p.parseType()
	p.uiTypes = false
	p.expect(token.COMMA)
	d.Prim = p.parseIdent()
	if p.at(token.LPAREN) {
		d.Args = p.parseArgs()
	}
	d.Rparen = p.expectClose(token.RPAREN)
	p.expectNewline()
	return d
}

// parseScreen reads [@title("…")] screen Name[(params)] and its layout.
func (p *parser) parseScreen(doc *ast.CommentGroup, anns *annotations) *ast.ScreenDecl {
	d := &ast.ScreenDecl{AnnPos: anns.pos(), Doc: doc, Screen: p.tok.Pos}
	p.next()
	d.Name = p.parseIdent()
	if p.at(token.LPAREN) {
		d.Params = p.parseParams()
	}
	d.Title = p.titleOf(anns)
	anns.done()
	if p.at(token.STRING) {
		p.oldSyntax("a title after the screen", `@title("…") above it`)
	}
	p.expectNewline()
	if p.openBody(headerRange(d.Screen, d.Name), whatScreen) {
		p.layout = true
		d.Nodes = p.parseNodeList()
		p.layout = false
		p.expectDedent()
	}
	d.EndPos = p.prevEnd
	return d
}

// parseNodeList reads layout lines to the end of the block.
func (p *parser) parseNodeList() []ast.UINode {
	var list []ast.UINode
	p.blockLoop(func() { list = append(list, p.parseNode()) })
	return list
}

// parseNode parses a layout line: a primitive, a part or a screen (capital
// letter) or a field (lowercase), with its properties in parentheses:
//
//	Edit(Order.LeaveTip, label: "Tip", visible: tips && status == paid, onDone: MyOrder)
//	price(Money, label: "Price")
func (p *parser) parseNode() ast.UINode {
	switch {
	case p.atWord("on") && p.peek(1).Kind == token.IDENT:
		from := p.tok.Pos
		p.oldSyntax("on event Screen", "the property onEvent: Screen of the node")
		p.expectNewline()
		from, to := p.badSpan(from)
		return &ast.BadNode{From: from, To: to}
	case p.at(token.IDENT) && isUpper(p.tok.Text):
		return p.parsePrimNode()
	case p.at(token.IDENT):
		return p.parseFieldNode()
	}
	from := p.tok.Pos
	p.errorExpected(wantNode)
	p.syncLine()
	from, to := p.badSpan(from)
	return &ast.BadNode{From: from, To: to}
}

// nodeProps are the properties of a layout node read from its parentheses.
type nodeProps struct {
	first  ast.Expr // the positional argument: a binding, or a field's primitive
	args   *ast.ArgList
	label  *ast.BasicLit
	ifPos  source.Pos
	cond   ast.Expr
	events []ast.UINode // *ast.OnNode
	rparen source.Pos   // or NoPos without parentheses
}

// parseNodeProps reads (binding, prop: value, …) of a node.
func (p *parser) parseNodeProps() *nodeProps {
	np := &nodeProps{}
	if !p.at(token.LPAREN) {
		return np
	}
	lp := p.tok.Pos
	p.next()
	var rest []*ast.Arg
	for !p.at(token.RPAREN) && !p.atLineEnd() {
		if p.at(token.IDENT) && p.peek(1).Kind == token.COLON {
			name := p.parseIdent()
			colon := p.tok.Pos
			p.next()
			switch {
			case name.Name == "visible":
				np.ifPos, np.cond = name.Pos(), p.parseExpr()
			case len(name.Name) > 2 && name.Name[:2] == "on" && isUpper(name.Name[2:]):
				np.events = append(np.events, p.eventProp(name))
			default:
				x := p.parseExpr()
				if lit, ok := x.(*ast.BasicLit); ok && lit.Kind == token.STRING && name.Name == "label" {
					np.label = lit
				} else {
					rest = append(rest, &ast.Arg{Name: name, Colon: colon, Value: x})
				}
			}
		} else {
			x := p.parseExpr()
			if np.first == nil && len(rest) == 0 && np.label == nil && np.cond == nil && len(np.events) == 0 {
				np.first = x
			} else {
				p.error(source.Range{Start: x.Pos(), End: x.End()}, diag.E0010, "a layout node")
			}
		}
		if !p.at(token.COMMA) {
			break
		}
		p.next()
	}
	np.rparen = p.expectClose(token.RPAREN)
	if len(rest) > 0 {
		// The arguments share the parentheses with the binding and the
		// properties: they have no parentheses of their own.
		np.args = &ast.ArgList{Args: rest}
	}
	_ = lp
	return np
}

// eventProp turns onDone: Screen(args) or onDone: back into a transition.
func (p *parser) eventProp(name *ast.Ident) *ast.OnNode {
	ev := name.Name[2:]
	n := &ast.OnNode{On: name.Pos(), Event: &ast.Ident{NamePos: name.Pos() + 2, Name: string(ev[0]|0x20) + ev[1:]}}
	x := p.parseExpr()
	switch x := x.(type) {
	case *ast.Ident:
		if x.Name == "back" {
			n.BackPos = x.Pos()
		} else {
			n.Screen = x
		}
	case *ast.CallExpr:
		if id, ok := x.Fun.(*ast.Ident); ok {
			n.Screen, n.Args = id, x.Args
		}
	}
	if n.Screen == nil && !n.BackPos.IsValid() {
		p.error(source.Range{Start: x.Pos(), End: x.End()}, diag.E0012, wantScreen, "an expression")
	}
	return n
}

// bindingOf turns the positional argument of a node into a binding:
// Type.Method(args), [target].Method(args) or Screen(args).
func (p *parser) bindingOf(x ast.Expr) *ast.Binding {
	b := &ast.Binding{}
	if c, ok := x.(*ast.CallExpr); ok {
		b.Args = c.Args
		x = c.Fun
	}
	switch x := x.(type) {
	case *ast.Ident:
		b.Type = x
		return b
	case *ast.SelectorExpr:
		if x.Safe {
			break
		}
		b.Dot, b.Method = x.Dot, x.Sel
		switch t := x.X.(type) {
		case *ast.Ident:
			b.Type = t
			return b
		case *ast.BracketExpr:
			if len(t.Elems) == 1 {
				b.Target = t
				return b
			}
		}
	}
	p.error(source.Range{Start: x.Pos(), End: x.End()}, diag.E0012, wantMethod, "an expression")
	return nil
}

func (p *parser) parsePrimNode() *ast.PrimNode {
	n := &ast.PrimNode{Name: p.parseIdent()}
	np := p.parseNodeProps()
	if np.first != nil {
		n.Binding = p.bindingOf(np.first)
	}
	n.Args, n.Label, n.IfPos, n.Cond, n.Rparen = np.args, np.label, np.ifPos, np.cond, np.rparen
	p.oldNodeTail()
	p.expectNewline()
	n.Children = append(p.parseNodeChildren(), np.events...) // transitions last, as the lines of v0.2: the node numbers stay
	n.EndPos = p.prevEnd
	return n
}

func (p *parser) parseFieldNode() *ast.FieldNode {
	n := &ast.FieldNode{Name: p.parseIdent()}
	np := p.parseNodeProps()
	switch x := np.first.(type) {
	case nil:
	case *ast.Ident:
		n.Prim = x
	case *ast.CallExpr:
		if id, ok := x.Fun.(*ast.Ident); ok {
			n.Prim, n.PrimArgs = id, x.Args
		}
	}
	if np.first != nil && n.Prim == nil {
		p.error(source.Range{Start: np.first.Pos(), End: np.first.End()}, diag.E0012, wantPrimitive, "an expression")
	}
	if np.args != nil {
		p.error(source.Range{Start: np.args.Pos(), End: np.args.End()}, diag.E0012, wantPrimitive, "arguments")
	}
	n.Label, n.IfPos, n.Cond, n.Rparen = np.label, np.ifPos, np.cond, np.rparen
	p.oldNodeTail()
	p.expectNewline()
	n.Children = append(p.parseNodeChildren(), np.events...) // transitions last, as the lines of v0.2: the node numbers stay
	n.EndPos = p.prevEnd
	return n
}

// oldNodeTail reports the label, the condition or the binding after a node of v0.2.
func (p *parser) oldNodeTail() {
	switch {
	case p.at(token.STRING):
		p.oldSyntax("a label after the node", `label: "…" in its parentheses`)
	case p.at(token.IF):
		p.oldSyntax("if after the node", "visible: condition in its parentheses")
	case p.at(token.IDENT), p.at(token.LBRACK):
		p.oldSyntax("a binding after the node", "the binding as the first argument: Card(Order.Card)")
	}
}

func (p *parser) parseNodeChildren() []ast.UINode {
	if !p.at(token.INDENT) {
		return nil
	}
	p.next()
	list := p.parseNodeList()
	p.expectDedent()
	return list
}

// ---------------------------------------------------------------------------
// Primitives

func (p *parser) parsePrimitive(doc *ast.CommentGroup) *ast.PrimitiveDecl {
	d := &ast.PrimitiveDecl{Doc: doc, Primitive: p.tok.Pos}
	p.next()
	d.Name = p.parseIdent()
	p.uiTypes = true
	defer func() { p.uiTypes = false }()
	if p.at(token.LT) {
		d.TypeParams = p.parseTypeParams()
	}
	if p.at(token.LPAREN) {
		d.Params = p.parsePrimParams()
	}
	p.expectNewline()
	if p.at(token.INDENT) {
		p.next()
		p.blockLoop(func() { d.Items = append(d.Items, p.parsePrimItem()) })
		p.expectDedent()
	}
	d.EndPos = p.prevEnd
	return d
}

func (p *parser) parseTypeParams() *ast.TypeParamList {
	l := &ast.TypeParamList{Lt: p.tok.Pos}
	p.next()
	for !p.at(token.GT) && !p.atLineEnd() {
		tp := &ast.TypeParam{Name: p.parseIdent()}
		if p.atWord("id") || p.at(token.ENUM) || p.at(token.VALUE) {
			tp.Constraint = &ast.Ident{NamePos: p.tok.Pos, Name: p.tok.Text}
			p.next()
		}
		l.List = append(l.List, tp)
		if !p.at(token.COMMA) {
			break
		}
		p.next()
	}
	l.Gt = p.expectClose(token.GT)
	return l
}

func (p *parser) parsePrimParams() *ast.PrimParamList {
	l := &ast.PrimParamList{Lparen: p.tok.Pos}
	p.next()
	for !p.at(token.RPAREN) && !p.atLineEnd() {
		pp := &ast.PrimParam{Name: p.parseIdent()}
		if p.at(token.LPAREN) {
			pp.Query = p.parseParams()
		}
		pp.Type = p.parseTypeUnion()
		if p.at(token.ASSIGN) {
			p.next()
			if p.atWord("auto") {
				pp.AutoPos = p.tok.Pos
				p.next()
			} else {
				pp.Default = p.parseExpr()
			}
		}
		l.List = append(l.List, pp)
		if !p.at(token.COMMA) {
			break
		}
		p.next()
	}
	l.Rparen = p.expectClose(token.RPAREN)
	return l
}

// parseTypeUnion reads a type or variants A | B.
func (p *parser) parseTypeUnion() ast.TypeExpr {
	t := p.parseType()
	if !p.at(token.PIPE) {
		return t
	}
	u := &ast.UnionType{Types: []ast.TypeExpr{t}}
	for p.at(token.PIPE) {
		p.next()
		u.Types = append(u.Types, p.parseType())
	}
	return u
}

func (p *parser) parsePrimItem() ast.PrimItem {
	switch {
	case p.atWord("binds"):
		it := &ast.BindsItem{Binds: p.tok.Pos}
		p.next()
		if !p.at(token.LPAREN) {
			p.oldSyntax("binds without parentheses", "binds(what)")
			p.expectNewline()
			return it
		}
		p.next()
		switch {
		case p.at(token.COMMAND), p.at(token.SCREEN):
			it.KindPos, it.Kind = p.tok.Pos, p.tok.Text
			p.next()
		case (p.atWord(ast.BindField) || p.atWord(ast.BindInput)) && startsType(p.peek(1).Kind):
			it.KindPos, it.Kind = p.tok.Pos, p.tok.Text
			p.next()
			it.Type = p.parseTypeUnion()
		case startsType(p.tok.Kind):
			it.Type = p.parseTypeUnion()
		default:
			p.errorExpected(wantBindKind)
		}
		p.expectClose(token.RPAREN)
		p.expectNewline()
		return it
	case p.atWord("children") && isWord(p.peek(1), "binds"), p.atWord("part") && p.peek(1).Kind == token.IDENT && isWord(p.peek(2), "binds"):
		from := p.tok.Pos
		p.oldSyntax(p.tok.Text+" … binds", "children(what) or part Name(what)")
		p.expectNewline()
		from, to := p.badSpan(from)
		return &ast.BadNode{From: from, To: to}
	case p.atWord("children") && p.peek(1).Kind == token.LPAREN:
		it := &ast.PartItem{Part: p.tok.Pos, Children: true}
		p.next()
		p.parsePartBinds(it)
		p.expectNewline()
		return it
	case p.atWord("part"):
		it := &ast.PartItem{Part: p.tok.Pos}
		p.next()
		it.Name = p.parseIdent()
		if p.at(token.LPAREN) {
			p.parsePartBinds(it)
		}
		p.expectNewline()
		return it
	case p.at(token.EVENT):
		it := &ast.PrimEvent{Event: p.tok.Pos}
		p.next()
		it.Name = p.parseIdent()
		if p.at(token.LPAREN) {
			it.Params = p.parseParams()
		}
		p.expectNewline()
		return it
	}
	from := p.tok.Pos
	p.errorExpected(wantPrimItem)
	p.syncLine()
	from, to := p.badSpan(from)
	return &ast.BadNode{From: from, To: to}
}

// parsePartBinds reads "(what)" of a part; the current token is "(".
func (p *parser) parsePartBinds(it *ast.PartItem) {
	it.BindsPos = p.tok.Pos
	p.next()
	switch {
	case p.atWord(ast.PartParams), p.atWord(ast.PartInputs), p.atWord(ast.PartScreens):
		it.KindPos, it.Kind = p.tok.Pos, p.tok.Text
		p.next()
	case startsType(p.tok.Kind):
		it.Type = p.parseType()
	default:
		p.errorExpected(wantPartKind)
	}
	it.Rparen = p.expectClose(token.RPAREN)
}

func startsType(k token.Kind) bool {
	return k == token.IDENT || k == token.ENUM || k == token.VALUE
}

// ---------------------------------------------------------------------------
// Texts

func (p *parser) parseTexts(doc *ast.CommentGroup) *ast.TextsDecl {
	d := &ast.TextsDecl{Doc: doc, Texts: p.tok.Pos}
	p.next()
	d.Lang = p.parseIdent()
	p.expectNewline()
	if p.openBody(headerRange(d.Texts, d.Lang), whatTexts) {
		p.blockLoop(func() {
			if !p.at(token.IDENT) {
				p.errorExpected(wantTextKey)
				p.syncLine()
				return
			}
			e := &ast.TextEntry{Key: p.parseTextKey()}
			if p.at(token.STRING) {
				e.Value = p.parseString()
			} else {
				p.errorExpected(wantString)
				e.Value = &ast.BasicLit{ValuePos: p.missing(), Kind: token.STRING}
			}
			d.Entries = append(d.Entries, e)
			p.expectNewline()
		})
		p.expectDedent()
	}
	d.EndPos = p.prevEnd
	return d
}

func (p *parser) parseTextKey() *ast.TextKey {
	k := &ast.TextKey{Path: p.parsePath()}
	if p.at(token.COLON) {
		k.Colon = p.tok.Pos
		p.next()
		k.Node = p.parsePath()
	}
	if p.at(token.HASH) {
		k.Hash = p.tok.Pos
		p.next()
		if p.at(token.INT) {
			k.N = p.basicLit()
		} else {
			p.errorExpected("a node number")
		}
	}
	return k
}
