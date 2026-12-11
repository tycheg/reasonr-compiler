package format

import (
	"strings"

	"github.com/tycheg/reasonr-compiler/internal/ast"
	"github.com/tycheg/reasonr-compiler/internal/source"
	"github.com/tycheg/reasonr-compiler/internal/token"
)

func (p *printer) decl(d ast.Decl) doc {
	switch d := d.(type) {
	case *ast.RoleDecl:
		return cat(text("role "), p.ident(d.Name))
	case *ast.FeatureDecl:
		return cat(text("feature "), p.ident(d.Name), text("(since: "), p.lit(d.Date), text(")"))
	case *ast.AnnotationDecl:
		return cat(text("annotation "), p.ident(d.Name), p.params(d.Params))
	case *ast.PermissionsDecl:
		return cat(text("permissions("), p.ident(d.Name), text(", "), p.expr(d.List), text(")"))
	case *ast.EnumDecl:
		return cat(text("enum "), p.ident(d.Name), p.trailing(d.Name.End()),
			body(p, d.Values, func(v *ast.EnumValue) doc {
				if v.Was != nil {
					return cat(text("@was("), p.ident(v.Was), text(") "), p.ident(v.Name))
				}
				return p.ident(v.Name)
			}))
	case *ast.ValueDecl:
		return p.typeDecl("value ", d.Name, d.Members)
	case *ast.EntityDecl:
		switch {
		case d.IsActor:
			kw := cat(p.typeMarks(d.Marks), text("actor "))
			if d.Configurable.IsValid() {
				kw = cat(p.typeMarks(d.Marks), text("@configurable"), hardline, text("actor "))
			}
			return p.traitsDecl(kw, d.Name, nil, d.Traits, d.Members)
		case d.IsAggregate:
			return p.traitsDecl(cat(p.typeMarks(d.Marks), text("aggregate ")), d.Name, nil, d.Traits, d.Members)
		case d.Owner != nil:
			return cat(text("entity "), p.ident(d.Owner), text("."), p.ident(d.Name), p.trailing(d.Name.End()), members(p, d.Members, p.member))
		}
		return p.typeDecl("entity ", d.Name, d.Members)
	case *ast.ProjectionDecl:
		return p.typeDecl("projection ", d.Name, d.Members)
	case *ast.ExternalDecl:
		return cat(text("external"), p.access(d.Access), text(" "), p.ident(d.Name), p.trailing(d.Name.End()), members(p, d.Members, p.member))
	case *ast.FakeDecl:
		return p.typeDecl("fake ", d.Name, d.Members)
	case *ast.ACLDecl:
		return p.typeDecl("acl ", d.Source, d.Members)
	case *ast.AppDecl:
		return p.app(d)
	case *ast.ScreenDecl:
		return p.screen(d)
	case *ast.DefaultDecl:
		return p.defaultDecl(d)
	case *ast.PrimitiveDecl:
		return p.primitive(d)
	case *ast.TextsDecl:
		return p.texts(d)
	case *ast.MigrationDecl:
		return cat(text("migration "), p.ident(d.Name), p.trailing(d.Name.End()), p.stmts(d.Body))
	case *ast.NativeDecl:
		return p.typeDecl("native ", d.Name, d.Members)
	case *ast.TraitDecl:
		return p.traitsDecl(text("trait "), d.Name, d.Params, d.Traits, d.Members)
	case *ast.ScopeDecl:
		var anns doc
		if d.Default {
			anns = cat(text("@default"), hardline)
		}
		head := cat(anns, text("scope "), p.ident(d.Name), p.params(d.Params), text(" "), p.ident(d.Target))
		return cat(head, p.trailing(d.Target.End()), p.stmts(d.Body))
	case *ast.TestDecl:
		return p.test(d)
	case *ast.ExtendDecl:
		if d.IsScreen() {
			// A part per declaration: extend MyOrder.Actions.
			var out concat
			for i, in := range d.Ins {
				if i > 0 {
					out = append(out, hardline, hardline)
				}
				out = append(out, text("extend "), p.ident(d.Name), text("."), p.ident(in.Part), p.trailing(in.Part.End()), p.nodes(in.Nodes))
			}
			return out
		}
		return p.typeDecl("extend ", d.Name, d.Members)
	case *ast.ExcludeDecl:
		return cat(text("exclude(test: "), p.lit(d.Test), text(", reason: "), p.lit(d.Reason), text(")"))
	case *ast.LetDecl:
		return p.stmt(d.Let)
	}
	panic("format: unexpected declaration")
}

// traitsDecl prints a type or a trait with type parameters and traits (plan 0030).
func (p *printer) traitsDecl(kw doc, name *ast.Ident, params []*ast.Ident, traits *ast.TraitList, ms []ast.Member) doc {
	head := cat(kw, p.ident(name))
	end := name.End()
	if len(params) > 0 {
		head = cat(head, text("<"))
		for i, x := range params {
			if i > 0 {
				head = cat(head, text(", "))
			}
			head = cat(head, p.ident(x))
		}
		head = cat(head, text(">"))
		end = params[len(params)-1].End() + 1
	}
	if traits != nil {
		head = cat(head, text("("))
		for i, t := range traits.List {
			if i > 0 {
				head = cat(head, text(", "))
			}
			head = cat(head, p.typ(t))
		}
		head = cat(head, text(")"))
		end = traits.End()
	}
	return cat(head, p.trailing(end), members(p, ms, p.member))
}

// title is @title("…") on its own line above a member, or nothing.
func (p *printer) title(x ast.Expr) doc {
	if x == nil {
		return nil
	}
	return cat(text("@title("), p.expr(x), text(")"), hardline)
}

// mcp prints @mcp("…") or @mcp(hidden) and then sep; nothing without one.
func (p *printer) mcp(m *ast.MCP, sep doc) doc {
	switch {
	case m == nil:
		return nil
	case m.Hidden != nil:
		return cat(text("@mcp(hidden)"), sep)
	}
	return cat(text("@mcp("), p.expr(m.Text), text(")"), sep)
}

func (p *printer) typeDecl(kw string, name *ast.Ident, ms []ast.Member) doc {
	return cat(text(kw), p.ident(name), p.trailing(name.End()), members(p, ms, p.member))
}

func (p *printer) member(m ast.Member) doc {
	switch m := m.(type) {
	case *ast.IDDecl:
		return cat(text("id "), p.typ(m.Type))
	case *ast.FieldDecl:
		d := cat(p.marks(m.Personal, m.Was), p.ident(m.Name), text(" "), p.typ(m.Type))
		if m.Default != nil {
			d = cat(d, text(" = "), p.expr(m.Default))
		}
		return d
	case *ast.IndexDecl:
		d := cat(text("index "), p.ident(m.Name),
			listNoComma(p, "(", m.Lparen, m.Keys, m.Rparen, ")", p.sortKey))
		if m.Error != nil {
			d = cat(text("@unique("), p.ident(m.Error), text(")"), hardline, d)
		}
		if m.Text.IsValid() {
			d = cat(text("@text"), hardline, d)
		}
		return cat(p.typeMarks(m.Marks), d)
	case *ast.CommandDecl:
		var anns doc
		if m.Create.IsValid() {
			anns = cat(text("@create"), hardline)
		}
		if m.When != nil {
			anns = cat(anns, text("@when"), p.markArgs(m.When.Args), hardline)
		}
		if m.Was != nil {
			anns = cat(anns, text("@was("), p.ident(m.Was), text(")"), hardline)
		}
		anns = cat(anns, p.title(m.Title), p.mcp(m.MCP, hardline))
		head := cat(anns, text("command"), p.access(m.Access), text(" "), p.ident(m.Name), p.params(m.Params))
		return cat(head, p.trailing(m.Params.End()), p.stmts(m.Body))
	case *ast.NativeFunc:
		return cat(p.ident(m.Name), p.params(m.Params), text(" "), p.typ(m.Result))
	case *ast.NativeType:
		return cat(text("type "), p.ident(m.Name))
	case *ast.EventDecl:
		d := cat(p.title(m.Title), text("event "), p.ident(m.Name), p.params(m.Params))
		if m.Body != nil {
			d = cat(d, p.trailing(m.Params.End()), p.stmts(m.Body))
		}
		return d
	case *ast.NotificationDecl:
		return cat(p.title(m.Title), text("notification "), p.ident(m.Name), p.params(m.Params))
	case *ast.ErrorDecl:
		var inv doc
		if m.Invariant.IsValid() {
			inv = cat(text("@invariant"), hardline)
		}
		d := cat(inv, p.title(m.Title), text("error "), p.ident(m.Name))
		if m.Params != nil {
			d = cat(d, p.params(m.Params))
		}
		return d
	case *ast.QueryDecl:
		var anns doc
		if m.Cache != nil {
			anns = cat(text("@cache"), p.markArgs(m.Cache.Args), hardline)
		}
		if m.Sorts != nil {
			anns = cat(anns, p.sorts(m.Sorts), hardline)
		}
		if m.Was != nil {
			anns = cat(anns, text("@was("), p.ident(m.Was), text(")"), hardline)
		}
		anns = cat(anns, p.mcp(m.MCP, hardline))
		head := cat(anns, text("query"), p.access(m.Access), text(" "), p.ident(m.Name), p.params(m.Params),
			text(" "), p.typ(m.Result))
		if m.Body == nil {
			return cat(head, p.trailing(m.Result.End())) // an external query
		}
		return cat(head, p.trailing(m.Result.End()), p.stmts(m.Body))
	case *ast.RuleDecl:
		head := cat(text("rule "), p.ident(m.Name), p.params(m.Params), text(" "), p.typ(m.Result))
		return cat(head, p.trailing(m.Result.End()), p.stmts(m.Body))
	case *ast.OnDecl:
		var head doc = text("on ")
		for _, id := range m.Path {
			head = cat(head, p.ident(id), text("."))
		}
		if m.State != nil {
			// on enter(state), on leave(state) of a state machine
			return cat(head, p.ident(m.Event), text("("), p.ident(m.State), text(")"), p.trailing(m.State.End()), p.stmts(m.Body))
		}
		return cat(head, p.ident(m.Event), p.trailing(m.Event.End()), p.stmts(m.Body))
	case *ast.MachineDecl:
		// "##" at the end of a one-line machine stays on its line: the map does too.
		inline := p.line(m.Machine) == p.line(m.Rparen) && p.docAfter(m.Rparen)
		d := cat(text("machine("), p.ident(m.Field), text(", "), p.machineMap(m.Map, inline))
		if m.Start != nil {
			d = cat(d, text(", start: "), p.expr(m.Start))
		}
		return cat(d, text(")"))
	case *ast.GroupDecl:
		return cat(text("group("), p.ident(m.Name), text(", "), p.expr(m.States), text(")"))
	case *ast.TimeoutDecl:
		d := cat(text("timeout("), p.ident(m.State))
		for _, a := range m.Args {
			d = cat(d, text(", "), p.ident(a.Name), text(": "), p.expr(a.Value))
		}
		return cat(d, text(")"))
	case *ast.ActorAsDecl:
		head := cat(text("actor "), p.ident(m.To), text(" = "))
		for i, id := range m.From {
			if i > 0 {
				head = cat(head, text("."))
			}
			head = cat(head, p.ident(id))
		}
		return head
	case *ast.CheckDecl:
		return cat(text("check("), p.expr(m.Cond), text(")"))
	case *ast.MethodDecl:
		head := cat(p.ident(m.Name), p.params(m.Params), text(" "), p.typ(m.Result))
		return cat(head, p.trailing(m.Result.End()), p.stmts(m.Body))
	case *ast.RequestDecl:
		d := cat(text("request "), p.ident(m.Name), p.params(m.Params))
		if m.Timeout != nil {
			d = cat(d, text(" timeout "), p.expr(m.Timeout))
		}
		if m.Body != nil {
			end := m.Params.End()
			if m.Timeout != nil {
				end = m.Timeout.End()
			}
			d = cat(d, p.trailing(end), p.stmts(m.Body))
		}
		return d
	}
	panic("format: unexpected member")
}

func (p *printer) access(a *ast.AccessList) doc {
	if a == nil {
		return nil
	}
	return list(p, "(", a.Lparen, a.Names, a.Rparen, ")", p.ident)
}

func (p *printer) params(l *ast.ParamList) doc {
	return list(p, "(", l.Lparen, l.List, l.Rparen, ")", p.param)
}

func (p *printer) param(prm *ast.Param) doc {
	d := cat(p.marks(prm.Personal, prm.Was), p.mcp(prm.MCP, text(" ")), p.ident(prm.Name), text(" "), p.typ(prm.Type))
	if prm.Default != nil {
		d = cat(d, text(" = "), p.expr(prm.Default))
	}
	return d
}

// marks prints the annotations in front of a field or a parameter: @sensitive, @was(old);
// @personal of v0.7 is printed as @sensitive.
func (p *printer) marks(pers *ast.Personal, was *ast.Ident) doc {
	var d doc
	if pers != nil {
		if pers.Subject == nil {
			d = text("@sensitive ")
		} else {
			d = text("@sensitive(" + pers.Subject.String() + ") ")
		}
	}
	if was != nil {
		d = cat(d, text("@was("), p.ident(was), text(") "))
	}
	return d
}

// date prints a feature's date as a date literal: the string of v0.2 becomes date"…".

// typeMarks prints semantic annotations, each on its own line (plan 0026).
func (p *printer) typeMarks(list []*ast.Annotation) doc {
	var d doc
	for _, a := range list {
		d = cat(d, text("@"+a.Name.Name))
		if a.Args != nil {
			d = cat(d, p.markArgs(a.Args))
		}
		d = cat(d, hardline)
	}
	return d
}

// sorts prints @sorts(name: [keys], …) on one line.
func (p *printer) sorts(a *ast.Annotation) doc {
	var opts []string
	for _, o := range a.Sorts {
		var keys []string
		for _, k := range o.Keys {
			if k.Desc() {
				keys = append(keys, "desc("+k.Path.String()+")")
			} else {
				keys = append(keys, k.Path.String())
			}
		}
		opts = append(opts, o.Name.Name+": ["+strings.Join(keys, ", ")+"]")
	}
	return text("@sorts(" + strings.Join(opts, ", ") + ")")
}

func (p *printer) sortKey(k *ast.SortKey) doc {
	if k.Desc() {
		return text("desc(" + k.Path.String() + ")")
	}
	return text(k.Path.String())
}

// ---------------------------------------------------------------------------
// Tests

func (p *printer) test(d *ast.TestDecl) doc {
	var items []ast.Node
	var anns doc
	if d.Features != nil {
		var names concat
		for i, name := range d.Features.Names {
			if i > 0 {
				names = append(names, text(", "))
			}
			names = append(names, p.ident(name))
		}
		anns = cat(text("@feature("), names, text(")"), hardline)
	}
	if d.Demo {
		var steps []ast.TestStep
		if d.Given != nil {
			steps = d.Given.Steps
		}
		return cat(text("demo "), p.lit(d.Name), p.trailing(d.Name.End()), body(p, steps, p.testStep))
	}
	for _, s := range d.Setup {
		items = append(items, s)
	}
	if d.Given != nil {
		items = append(items, d.Given)
	}
	if d.When != nil {
		items = append(items, d.When)
	}
	if d.Then != nil {
		items = append(items, d.Then)
	}
	return cat(anns, text("test "), p.lit(d.Name), p.trailing(d.Name.End()), body(p, items, p.testItem))
}

func (p *printer) testItem(n ast.Node) doc {
	switch n := n.(type) {
	case *ast.GivenBlock:
		return p.section("given", n.Given, n.Steps)
	case *ast.WhenBlock:
		return p.section("when", n.When, n.Steps)
	case *ast.ThenBlock:
		return cat(text("then"), p.trailing(n.Then+source.Pos(len("then"))), body(p, n.Items, p.thenItem))
	case *ast.TestFeatures:
		var d doc = text("feature ")
		for i, name := range n.Names {
			if i > 0 {
				d = cat(d, text(", "))
			}
			d = cat(d, p.ident(name))
		}
		return d
	case ast.Stmt:
		return p.stmt(n)
	}
	panic("format: unexpected test part")
}

func (p *printer) section(word string, pos source.Pos, steps []ast.TestStep) doc {
	return cat(text(word), p.trailing(pos+source.Pos(len(word))), body(p, steps, p.testStep))
}

func (p *printer) testStep(s ast.TestStep) doc {
	switch s := s.(type) {
	case *ast.TestCall:
		return p.testCall(s)
	case *ast.TimeOffset:
		return p.timeOffset(s)
	case *ast.TestStmt:
		return p.stmt(s.Stmt)
	case *ast.Meanwhile:
		return p.section("meanwhile", s.Meanwhile, s.Steps)
	}
	panic("format: unexpected test step")
}

// timeOffset prints a clock shift with a sign: clock(+20s), clock(-30d) (RFC §27.5).
func (p *printer) timeOffset(s *ast.TimeOffset) doc {
	if u, ok := s.Duration.(*ast.UnaryExpr); ok && u.Op == token.SUB {
		return cat(text("clock("), p.expr(s.Duration), text(")"))
	}
	return cat(text("clock(+"), p.expr(s.Duration), text(")"))
}

func (p *printer) testCall(c *ast.TestCall) doc {
	d := p.expr(c.Call)
	if c.As != nil {
		d = cat(d, text(".as("), p.ident(c.As), text(")"))
	}
	return d
}

func (p *printer) thenItem(t ast.ThenItem) doc {
	switch t := t.(type) {
	case *ast.ThenExpr:
		return p.expr(t.X)
	case *ast.ThenNotification:
		d := cat(text("notification("), p.ident(t.Name))
		if t.Args != nil {
			d = cat(d, p.args(t.Args))
		}
		if t.To != nil {
			d = cat(d, text(", to: "), p.expr(t.To))
		}
		return cat(d, text(")"))
	case *ast.ThenError:
		d := cat(text("error("), p.ident(t.Name))
		if t.Args != nil {
			d = cat(d, p.args(t.Args))
		}
		return cat(d, text(")"))
	case *ast.ThenRequest:
		d := cat(text("request("), p.ident(t.System), text("."), p.ident(t.Name))
		if t.Args != nil {
			d = cat(d, p.args(t.Args))
		}
		return cat(d, text(")"))
	case *ast.ThenMatches:
		d := cat(text(t.Word()), p.args(t.Fields))
		if t.Call != nil {
			d = cat(p.testCall(t.Call), text("."), d)
		}
		return d
	}
	panic("format: unexpected test check")
}

// machineMap prints the transitions of a machine: one state per line.
// machineValue prints the states of a machine entry, [a, b]: a "##"
// after the map belongs to no list in it, the map is never joined.
func (p *printer) machineValue(x ast.Expr) doc {
	b, ok := x.(*ast.BracketExpr)
	if !ok || p.hasComments(b.Lbrack, b.Rbrack) {
		return p.expr(x)
	}
	return listOf(p, true, false, "[", b.Lbrack, b.Elems, b.Rbrack, "]", p.expr)
}

func (p *printer) machineMap(m *ast.MapLit, inline bool) doc {
	if m == nil || len(m.Entries) == 0 {
		return text("[:]")
	}
	if inline {
		var parts concat
		for i, e := range m.Entries {
			if i > 0 {
				parts = append(parts, text(", "))
			}
			parts = append(parts, p.expr(e.Key), text(": "), p.machineValue(e.Value))
		}
		return cat(text("["), parts, text("]"))
	}
	var lines concat
	for _, e := range m.Entries {
		lines = append(lines, hardline, p.expr(e.Key), text(": "), p.machineValue(e.Value), text(","))
	}
	return cat(text("["), indent(lines), hardline, text("]"))
}
