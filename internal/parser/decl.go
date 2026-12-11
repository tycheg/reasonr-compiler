package parser

import (
	"github.com/tycheg/reasonr-compiler/internal/ast"
	"github.com/tycheg/reasonr-compiler/internal/diag"
	"github.com/tycheg/reasonr-compiler/internal/source"
	"github.com/tycheg/reasonr-compiler/internal/token"
)

func (p *parser) parseFile() *ast.File {
	f := &ast.File{
		Name:      p.file.Name(),
		FileStart: p.file.Pos(0),
		FileEnd:   p.file.Pos(p.file.Size()),
	}
	for !p.at(token.EOF) {
		switch {
		case p.at(token.INDENT):
			p.unexpectedIndent()
			continue
		case p.at(token.DEDENT), p.at(token.NEWLINE):
			p.next()
			continue
		}
		before := p.i
		f.Decls = append(f.Decls, p.parseDecl())
		if p.i == before {
			p.syncLine()
		}
	}
	return f
}

func (p *parser) parseDecl() ast.Decl {
	doc := p.doc(p.tok.Pos)
	anns := p.parseAnnotations()
	doc = anns.doc(doc)
	switch p.tok.Kind {
	case token.APP:
		return p.parseApp(doc, anns)
	case token.SCREEN:
		return p.parseScreen(doc, anns)
	case token.TEST:
		return p.parseTest(doc, anns)
	}
	if p.atWord("demo") && p.peek(1).Kind == token.STRING {
		return p.parseDemo(doc, anns)
	}
	if p.atWord("scope") && p.peek(1).Kind == token.IDENT {
		return p.parseScope(doc, anns)
	}
	var configurable source.Pos
	if p.at(token.ACTOR) {
		if a := anns.take("configurable"); a != nil {
			configurable = a.Pos() // roles as data (plan 0029)
		}
	}
	var marks []*ast.Annotation
	if p.at(token.AGGREGATE) || p.at(token.ACTOR) {
		marks = anns.rest() // @recent, @append, @large (plan 0026)
	}
	anns.done()
	if p.atWord("trait") && p.peek(1).Kind == token.IDENT {
		return p.parseTrait(doc)
	}
	if p.atWord("native") && p.peek(1).Kind == token.IDENT {
		d := &ast.NativeDecl{Doc: doc, Native: p.tok.Pos}
		p.next()
		d.Name = p.parseIdent()
		d.Members = p.parseMemberBlock(d.Pos(), d.Name, whatNative, p.parseNativeFunc)
		d.EndPos = p.prevEnd
		return d
	}
	switch p.tok.Kind {
	case token.ROLE:
		d := &ast.RoleDecl{Doc: doc, Role: p.tok.Pos}
		p.next()
		d.Name = p.parseIdent()
		p.expectNewline()
		return d
	case token.ENUM:
		return p.parseEnum(doc)
	case token.VALUE:
		return p.parseValue(doc)
	case token.AGGREGATE, token.ENTITY, token.ACTOR:
		d := &ast.EntityDecl{Doc: doc, Keyword: p.tok.Pos, IsActor: p.at(token.ACTOR), IsAggregate: p.at(token.AGGREGATE), Configurable: configurable, Marks: marks}
		entity := p.at(token.ENTITY)
		p.next()
		d.Name = p.parseIdent()
		if entity && p.at(token.DOT) {
			p.next()
			d.Owner, d.Name = d.Name, p.parseIdent()
		}
		if !entity && p.at(token.LPAREN) {
			d.Traits = p.parseTraitList()
		}
		d.Members = p.parseMemberBlock(d.Pos(), d.Name, whatEntity, p.parseEntityMember)
		d.EndPos = p.prevEnd
		return d
	case token.PROJECTION:
		d := &ast.ProjectionDecl{Doc: doc, Projection: p.tok.Pos}
		p.next()
		d.Name = p.parseIdent()
		d.Members = p.parseMemberBlock(d.Pos(), d.Name, whatProjection, p.parseEntityMember)
		d.EndPos = p.prevEnd
		return d
	case token.EXTERNAL:
		d := &ast.ExternalDecl{Doc: doc, External: p.tok.Pos}
		p.next()
		d.Access = p.parseAccess()
		d.Name = p.parseIdent()
		d.Members = p.parseMemberBlock(d.Pos(), d.Name, whatExternal, p.parseExternalMember)
		d.EndPos = p.prevEnd
		return d
	case token.PRIMITIVE:
		return p.parsePrimitive(doc)
	case token.TEXTS:
		return p.parseTexts(doc)
	case token.MIGRATION:
		d := &ast.MigrationDecl{Doc: doc, Migration: p.tok.Pos}
		p.next()
		d.Name = p.parseIdent()
		p.expectNewline()
		d.Body = p.parseBlock(headerRange(d.Migration, d.Name), whatMigration)
		return d
	case token.EXTEND:
		return p.parseExtend(doc)
	case token.LET:
		return &ast.LetDecl{Doc: doc, Let: p.parseLet()}
	}
	if p.atDefault() {
		return p.parseDefault(doc)
	}
	if p.atWord("feature") && p.peek(1).Kind == token.IDENT {
		return p.parseFeature(doc)
	}
	if p.atWord("acl") && p.peek(1).Kind == token.IDENT {
		d := &ast.ACLDecl{Doc: doc, ACL: p.tok.Pos}
		p.next()
		d.Source = p.parseIdent()
		d.Members = p.parseMemberBlock(d.Pos(), d.Source, whatACL, p.parseACLMember)
		d.EndPos = p.prevEnd
		return d
	}
	if p.atWord("annotation") && p.peek(1).Kind == token.IDENT {
		d := &ast.AnnotationDecl{Doc: doc, Annotation: p.tok.Pos}
		p.next()
		d.Name = p.parseIdent()
		d.Params = p.parseParams()
		p.expectNewline()
		return d
	}
	if p.atWord("permissions") && p.peek(1).Kind == token.LPAREN {
		d := &ast.PermissionsDecl{Doc: doc, Permissions: p.tok.Pos}
		p.next()
		p.next() // (
		d.Name = p.parseIdent()
		p.expect(token.COMMA)
		d.List = p.parseExpr()
		d.Rparen = p.tok.Pos
		p.expectClose(token.RPAREN)
		p.expectNewline()
		return d
	}
	if p.atWord("exclude") && (p.peek(1).Kind == token.LPAREN || p.peek(1).Kind == token.TEST) {
		return p.parseExclude()
	}
	if p.atWord("fake") && p.peek(1).Kind == token.IDENT {
		d := &ast.FakeDecl{Doc: doc, Fake: p.tok.Pos}
		p.next()
		d.Name = p.parseIdent()
		d.Members = p.parseMemberBlock(d.Pos(), d.Name, whatFake, p.parseFakeMember)
		d.EndPos = p.prevEnd
		return d
	}
	from := p.tok.Pos
	p.errorExpected(wantDecl)
	p.syncLine()
	from, to := p.badSpan(from)
	return &ast.BadDecl{From: from, To: to}
}

func headerRange(start source.Pos, name *ast.Ident) source.Range {
	return source.Range{Start: start, End: name.End()}
}

func (p *parser) parseEnum(doc *ast.CommentGroup) *ast.EnumDecl {
	d := &ast.EnumDecl{Doc: doc, Enum: p.tok.Pos}
	p.next()
	d.Name = p.parseIdent()
	p.expectNewline()
	if p.openBody(headerRange(d.Enum, d.Name), whatEnum) {
		p.blockLoop(func() {
			doc := p.doc(p.tok.Pos)
			anns := p.parseAnnotations()
			doc = anns.doc(doc)
			v := &ast.EnumValue{AnnPos: anns.pos(), Doc: doc, Name: p.parseIdent()}
			if w := anns.take("was"); w != nil {
				v.Was = p.annIdent(w, 0)
			}
			anns.done()
			if p.atWord("was") && p.peek(1).Kind == token.IDENT {
				p.oldSyntax("was after the value", "@was(old) before it")
			}
			d.Values = append(d.Values, v)
			p.expectNewline()
		})
		p.expectDedent()
	}
	d.EndPos = p.prevEnd
	return d
}

func (p *parser) parseValue(doc *ast.CommentGroup) *ast.ValueDecl {
	d := &ast.ValueDecl{Doc: doc, Value: p.tok.Pos}
	p.next()
	d.Name = p.parseIdent()
	d.Members = p.parseMemberBlock(d.Value, d.Name, whatValue, p.parseValueMember)
	d.EndPos = p.prevEnd
	return d
}

// parseMemberBlock reads the end of a heading and the block of members.
func (p *parser) parseMemberBlock(start source.Pos, name *ast.Ident, what string, member func() ast.Member) []ast.Member {
	p.expectNewline()
	if !p.openBody(headerRange(start, name), what) {
		return nil
	}
	var list []ast.Member
	p.blockLoop(func() {
		if m := member(); m != nil {
			list = append(list, m)
		}
	})
	p.expectDedent()
	return list
}

// badSpan is the range of a bad node from from to what is read; when
// nothing is read (a bare "@" before a line end) the node is empty at the
// end of what is read, inside its parent.
func (p *parser) badSpan(from source.Pos) (source.Pos, source.Pos) {
	if p.prevEnd < from {
		return p.prevEnd, p.prevEnd
	}
	return from, p.prevEnd
}

func (p *parser) badMember(from source.Pos, what string) ast.Member {
	p.errorExpected(what)
	p.syncLine()
	from, to := p.badSpan(from)
	return &ast.BadMember{From: from, To: to}
}

// parseEntityMember parses a member of an entity, actor, projection or extension.
func (p *parser) parseEntityMember() ast.Member {
	doc := p.doc(p.tok.Pos)
	anns := p.parseAnnotations()
	doc = anns.doc(doc)
	defer anns.done()
	switch p.tok.Kind {
	case token.INDEX:
		return p.parseIndex(doc, anns)
	case token.COMMAND:
		return p.parseCommand(doc, anns)
	case token.EVENT:
		m := p.parseEvent(doc)
		m.Title = p.memberTitle(anns)
		return m
	case token.NOTIFICATION:
		m := &ast.NotificationDecl{Doc: doc, Title: p.memberTitle(anns), Notification: p.tok.Pos}
		p.next()
		m.Name = p.parseIdent()
		m.Params = p.parseParams()
		p.expectNewline()
		return m
	case token.ERROR:
		m := &ast.ErrorDecl{Doc: doc}
		if inv := anns.take("invariant"); inv != nil {
			m.Invariant = inv.Name.Pos()
		}
		m.Title, m.Error = p.memberTitle(anns), p.tok.Pos
		p.next()
		m.Name = p.parseIdent()
		if p.at(token.LPAREN) {
			m.Params = p.parseParams()
		}
		p.expectNewline()
		return m
	case token.QUERY:
		return p.parseQuery(doc, anns)
	case token.RULE:
		m := &ast.RuleDecl{Doc: doc, Rule: p.tok.Pos}
		p.next()
		m.Name = p.parseIdent()
		m.Params = p.parseParams()
		m.Result = p.parseType()
		p.expectNewline()
		m.Body = p.parseBlock(headerRange(m.Rule, m.Name), whatRule)
		return m
	case token.IDENT:
		switch {
		case p.atWord("id") && p.peek(1).Kind == token.IDENT:
			m := &ast.IDDecl{Doc: doc, ID: p.tok.Pos}
			p.next()
			m.Type = p.parseType()
			p.expectNewline()
			return m
		case p.atWord("on") && p.onHeader():
			return p.parseOnDecl(doc)
		case p.atWord("on") && (isWord(p.peek(1), "enter") || isWord(p.peek(1), "leave")) && p.peek(2).Kind == token.LPAREN:
			return p.parseOnState(doc)
		case p.atWord("check"):
			return p.parseCheck(doc)
		case p.atWord("machine") && p.peek(1).Kind == token.LPAREN:
			return p.parseMachine(doc)
		case p.atWord("group") && p.peek(1).Kind == token.LPAREN:
			return p.parseGroup(doc)
		case p.atWord("timeout") && p.peek(1).Kind == token.LPAREN:
			return p.parseTimeout(doc)
		case p.peek(1).Kind == token.LPAREN:
			return p.parseMethod(doc)
		}
		return p.parseField(doc, anns)
	}
	return p.badMember(p.tok.Pos, wantMember)
}

// parseOnDecl parses a reaction: on event or on Context.Entity.event.
func (p *parser) parseOnDecl(doc *ast.CommentGroup) *ast.OnDecl {
	m := &ast.OnDecl{Doc: doc, On: p.tok.Pos}
	p.next()
	m.Event = p.parseIdent()
	for p.at(token.DOT) {
		p.next()
		m.Path = append(m.Path, m.Event)
		m.Event = p.parseIdent()
	}
	p.expectNewline()
	m.Body = p.parseBlock(headerRange(m.On, m.Event), whatOn)
	return m
}

// parseACLMember parses an ACL member: an on reaction to a source event or
// actor Source.Actor as Actor.
func (p *parser) parseACLMember() ast.Member {
	doc := p.doc(p.tok.Pos)
	switch {
	case p.at(token.QUERY):
		// An ACL query (plan 0026): a private query of this context over the source's.
		return p.parseQuery(doc, nil)
	case p.atWord("on") && p.onHeader():
		return p.parseOnDecl(doc)
	case p.at(token.ACTOR):
		// actor Customer = Auth.User
		m := &ast.ActorAsDecl{Doc: doc, Actor: p.tok.Pos}
		p.next()
		m.To = p.parseIdent()
		if p.at(token.DOT) || p.atWord("as") {
			p.oldSyntax("actor Source.Actor as Actor", "actor Actor = Source.Actor")
			p.expectNewline()
			return &ast.BadMember{From: m.Actor, To: p.prevEnd}
		}
		p.expect(token.ASSIGN)
		m.From = append(m.From, p.parseIdent())
		for p.at(token.DOT) {
			p.next()
			m.From = append(m.From, p.parseIdent())
		}
		p.expectNewline()
		return m
	}
	return p.badMember(p.tok.Pos, wantACLMember)
}

// parseValueMember parses a value object member.
func (p *parser) parseValueMember() ast.Member {
	doc := p.doc(p.tok.Pos)
	anns := p.parseAnnotations()
	doc = anns.doc(doc)
	defer anns.done()
	if p.at(token.IDENT) {
		switch {
		case p.atWord("check"):
			return p.parseCheck(doc)
		case p.peek(1).Kind == token.LPAREN:
			return p.parseMethod(doc)
		}
		return p.parseField(doc, anns)
	}
	return p.badMember(p.tok.Pos, wantValueMember)
}

func (p *parser) parseExternalMember() ast.Member {
	doc := p.doc(p.tok.Pos)
	anns := p.parseAnnotations()
	doc = anns.doc(doc)
	if p.at(token.QUERY) {
		// An external query (plan 0026): the engine calls the system synchronously.
		m := &ast.QueryDecl{AnnPos: anns.pos(), Doc: doc, Query: p.tok.Pos, Cache: anns.take("cache")}
		anns.done()
		p.next()
		m.Name = p.parseIdent()
		m.Params = p.parseParams()
		m.Result = p.parseType()
		p.expectNewline()
		return m
	}
	anns.done()
	if !p.at(token.REQUEST) {
		return p.badMember(p.tok.Pos, wantRequest)
	}
	return p.parseRequest(false)
}

// parseFakeMember parses a fake member: a field, an event, a command or a
// request implementation.
func (p *parser) parseFakeMember() ast.Member {
	doc := p.doc(p.tok.Pos)
	anns := p.parseAnnotations()
	doc = anns.doc(doc)
	defer anns.done()
	switch p.tok.Kind {
	case token.COMMAND:
		return p.parseCommand(doc, anns)
	case token.EVENT:
		return p.parseEvent(doc)
	case token.REQUEST:
		return p.parseRequest(true)
	case token.QUERY:
		return p.parseQuery(doc, anns) // an external query's implementation (plan 0026)
	case token.IDENT:
		if p.peek(1).Kind != token.LPAREN {
			return p.parseField(doc, anns)
		}
	}
	return p.badMember(p.tok.Pos, wantFakeMember)
}

// parseRequest parses a request; body is an implementation with a body in a fake.
func (p *parser) parseRequest(body bool) *ast.RequestDecl {
	m := &ast.RequestDecl{Doc: p.doc(p.tok.Pos), Request: p.tok.Pos}
	p.next()
	m.Name = p.parseIdent()
	m.Params = p.parseParams()
	if p.atWord("timeout") {
		m.TimeoutPos = p.tok.Pos
		p.next()
		m.Timeout = p.parseExpr()
	}
	p.expectNewline()
	if body {
		m.Body = p.parseBlock(headerRange(m.Request, m.Name), whatRequest)
	}
	return m
}

// parseField reads a field: [@personal[(subject)]] [@was(old)] name Type [= default].
func (p *parser) parseField(doc *ast.CommentGroup, anns *annotations) *ast.FieldDecl {
	if anns == nil {
		anns = p.parseAnnotations()
		defer anns.done()
	}
	m := &ast.FieldDecl{AnnPos: anns.pos(), Doc: doc, Name: p.parseIdent()}
	m.Type = p.parseType()
	if p.at(token.ASSIGN) {
		p.next()
		m.Default = p.parseExpr()
	}
	p.oldMarks()
	m.Personal = p.sensitiveOf(anns)
	if w := anns.take("was"); w != nil {
		m.WasPos = w.Name.Pos()
		m.Was = p.annIdent(w, 0)
	}
	p.expectNewline()
	return m
}

// parseCheck reads check(expression).
func (p *parser) parseCheck(doc *ast.CommentGroup) *ast.CheckDecl {
	m := &ast.CheckDecl{Doc: doc, Check: p.tok.Pos}
	p.next()
	if !p.at(token.LPAREN) {
		p.oldSyntax("check without parentheses", "check(expression)")
		m.Cond = &ast.BadExpr{From: m.Check, To: p.prevEnd}
		p.expectNewline()
		return m
	}
	p.next()
	m.Cond = p.parseExpr()
	p.expectClose(token.RPAREN)
	p.expectNewline()
	return m
}

func (p *parser) parseMethod(doc *ast.CommentGroup) *ast.MethodDecl {
	m := &ast.MethodDecl{Doc: doc, Name: p.parseIdent()}
	m.Params = p.parseParams()
	m.Result = p.parseType()
	p.expectNewline()
	m.Body = p.parseBlock(headerRange(m.Name.Pos(), m.Name), whatMethod)
	return m
}

// parseIndex reads [@unique(error)] index name(keys).
func (p *parser) parseIndex(doc *ast.CommentGroup, anns *annotations) *ast.IndexDecl {
	m := &ast.IndexDecl{AnnPos: anns.pos(), Doc: doc, Index: p.tok.Pos}
	p.next()
	m.Name = p.parseIdent()
	m.Lparen = p.expect(token.LPAREN)
	if !p.at(token.RPAREN) && !p.atLineEnd() {
		m.Keys = p.parseSortKeys()
	}
	m.Rparen = p.expectClose(token.RPAREN)
	if u := anns.take("unique"); u != nil {
		m.UniquePos = u.Name.Pos()
		m.Error = p.annIdent(u, 0)
	}
	if t := anns.take("text"); t != nil {
		m.Text = t.Name.Pos()
	}
	m.Marks = anns.rest() // @recent (plan 0026)
	if p.atWord("unique") {
		p.oldSyntax("unique after the index", "@unique(error) above it")
	}
	p.expectNewline()
	return m
}

// parseCommand reads [@create] [@was(Old)] command[(access)] Name(params) and the body.
func (p *parser) parseCommand(doc *ast.CommentGroup, anns *annotations) *ast.CommandDecl {
	m := &ast.CommandDecl{AnnPos: anns.pos(), Doc: doc, Command: p.tok.Pos}
	p.next()
	m.Access = p.parseAccess()
	if c := anns.take("create"); c != nil {
		m.Create = c.Name.Pos()
	}
	m.When = anns.take("when")
	m.Title = p.memberTitle(anns)
	m.MCP = p.mcpOf(anns)
	if p.atWord("create") && p.peek(1).Kind == token.IDENT {
		p.error(p.tokRange(), diag.E0022, "command create", "@create above the command")
		p.next()
	}
	m.Name = p.parseIdent()
	m.Params = p.parseParams()
	if w := anns.take("was"); w != nil {
		m.Was = p.annIdent(w, 0)
	}
	if p.atWord("was") {
		p.oldSyntax("was after the command", "@was(Old) above it")
	}
	p.expectNewline()
	m.Body = p.parseBlock(headerRange(m.Command, m.Name), whatCommand)
	return m
}

func (p *parser) parseEvent(doc *ast.CommentGroup) *ast.EventDecl {
	m := &ast.EventDecl{Doc: doc, Event: p.tok.Pos}
	p.next()
	m.Name = p.parseIdent()
	m.Params = p.parseParams()
	p.expectNewline()
	if p.at(token.INDENT) {
		m.Body = p.parseBlock(headerRange(m.Event, m.Name), whatEvent)
	}
	return m
}

func (p *parser) parseQuery(doc *ast.CommentGroup, anns *annotations) *ast.QueryDecl {
	m := &ast.QueryDecl{AnnPos: anns.pos(), Doc: doc, Query: p.tok.Pos, Sorts: anns.take("sorts"), MCP: p.mcpOf(anns)}
	p.next()
	m.Access = p.parseAccess()
	m.Name = p.parseIdent()
	m.Params = p.parseParams()
	m.Result = p.parseType()
	if w := anns.take("was"); w != nil {
		m.Was = p.annIdent(w, 0)
	}
	if p.atWord("was") {
		p.oldSyntax("was after the query", "@was(Old) above it")
	}
	p.expectNewline()
	m.Body = p.parseBlock(headerRange(m.Query, m.Name), whatQuery)
	return m
}

// ---------------------------------------------------------------------------
// Extensions

func (p *parser) parseExtend(doc *ast.CommentGroup) *ast.ExtendDecl {
	d := &ast.ExtendDecl{Doc: doc, Extend: p.tok.Pos}
	p.next()
	if p.at(token.SCREEN) {
		p.oldSyntax("extend screen with in", "extend Screen.Part")
		p.syncLine()
		d.Name = &ast.Ident{NamePos: p.prevEnd}
		d.EndPos = p.prevEnd
		return d
	}
	d.Name = p.parseIdent()
	if p.at(token.DOT) {
		// extend MyOrder.Actions: the lines a screen extension adds to a part.
		d.ScreenPos = d.Name.Pos()
		in := &ast.ExtendIn{In: p.tok.Pos}
		p.next()
		in.Part = p.parseIdent()
		p.expectNewline()
		if p.openBody(headerRange(d.Extend, in.Part), whatExtend) {
			p.layout = true
			in.Nodes = p.parseNodeList()
			p.layout = false
			p.expectDedent()
		}
		in.EndPos = p.prevEnd
		d.Ins = []*ast.ExtendIn{in}
		d.EndPos = p.prevEnd
		return d
	}
	d.Members = p.parseMemberBlock(d.Extend, d.Name, whatExtend, p.parseEntityMember)
	d.EndPos = p.prevEnd
	return d
}

// parseExclude reads exclude(test: "name", reason: "why").
func (p *parser) parseExclude() *ast.ExcludeDecl {
	d := &ast.ExcludeDecl{Exclude: p.tok.Pos}
	p.next()
	if p.at(token.TEST) {
		p.oldSyntax("exclude test … because …", `exclude(test: "…", reason: "…")`)
		p.expectNewline()
		d.Test = &ast.BasicLit{ValuePos: p.prevEnd, Kind: token.STRING}
		d.Reason = d.Test
		return d
	}
	p.expect(token.LPAREN)
	d.TestPos = p.tok.Pos
	p.namedArg("test")
	d.Test = p.parseStringLit()
	p.expect(token.COMMA)
	d.Because = p.tok.Pos
	p.namedArg("reason")
	d.Reason = p.parseStringLit()
	p.expectClose(token.RPAREN)
	p.expectNewline()
	return d
}

// namedArg reads "name:" of a fixed argument.
func (p *parser) namedArg(name string) {
	if !p.atWord(name) && !(name == "test" && p.at(token.TEST)) {
		p.errorExpected(quote(name + ":"))
		return
	}
	p.next()
	p.expect(token.COLON)
}

// parseFeature reads feature name(since: date"YYYY-MM-DD").
func (p *parser) parseFeature(doc *ast.CommentGroup) *ast.FeatureDecl {
	d := &ast.FeatureDecl{Doc: doc, Feature: p.tok.Pos}
	p.next()
	d.Name = p.parseIdent()
	if p.at(token.STRING) {
		p.oldSyntax(`feature name "date"`, `feature name(since: date"YYYY-MM-DD")`)
		d.Date = &ast.BasicLit{ValuePos: p.prevEnd, Kind: token.DATE}
		p.expectNewline()
		return d
	}
	p.expect(token.LPAREN)
	p.namedArg("since")
	if p.at(token.DATE) || p.at(token.STRING) {
		d.Date = p.parseStringOrDate()
	} else {
		p.errorExpected(`a date: date"YYYY-MM-DD"`)
		d.Date = &ast.BasicLit{ValuePos: p.missing(), Kind: token.DATE}
	}
	p.expectClose(token.RPAREN)
	p.expectNewline()
	return d
}

// parseStringLit reads a string without interpolation (a test name, a reason).
func (p *parser) parseStringLit() *ast.BasicLit {
	if !p.at(token.STRING) {
		p.errorExpected(wantString)
		return &ast.BasicLit{ValuePos: p.missing(), Kind: token.STRING}
	}
	x := p.parseOperand()
	if lit, ok := x.(*ast.BasicLit); ok {
		return lit
	}
	p.error(source.Range{Start: x.Pos(), End: x.End()}, diag.E0008, "interpolation is not allowed here")
	return &ast.BasicLit{ValuePos: x.Pos(), Kind: token.STRING, Raw: string(p.file.Source()[p.file.Offset(x.Pos()):p.file.Offset(x.End())])}
}

// onHeader reports whether the current on starts a reaction heading:
// on name{.name} NEWLINE INDENT.
func (p *parser) onHeader() bool {
	i := 1
	for {
		if p.peek(i).Kind != token.IDENT {
			return false
		}
		if p.peek(i+1).Kind != token.DOT {
			break
		}
		i += 2
	}
	return p.peek(i+1).Kind == token.NEWLINE && p.peek(i+2).Kind == token.INDENT
}

// parseStringOrDate reads a date literal, or a string that sema reports as not a date.
func (p *parser) parseStringOrDate() *ast.BasicLit {
	if p.at(token.STRING) {
		return p.parseStringLit()
	}
	return p.parseOperand().(*ast.BasicLit)
}

// parseOnState parses on enter(state) and on leave(state) of a state machine.
func (p *parser) parseOnState(doc *ast.CommentGroup) *ast.OnDecl {
	m := &ast.OnDecl{Doc: doc, On: p.tok.Pos}
	p.next()
	m.Event = p.parseIdent()
	p.expect(token.LPAREN)
	m.State = p.parseIdent()
	p.expectClose(token.RPAREN)
	p.expectNewline()
	m.Body = p.parseBlock(headerRange(m.On, m.State), whatOn)
	return m
}

// parseMachine parses machine(field, [state: [targets], …]).
func (p *parser) parseMachine(doc *ast.CommentGroup) *ast.MachineDecl {
	m := &ast.MachineDecl{Doc: doc, Machine: p.tok.Pos}
	p.next()
	p.expect(token.LPAREN)
	m.Field = p.parseIdent()
	p.expect(token.COMMA)
	if x, ok := p.parseExpr().(*ast.MapLit); ok {
		m.Map = x
	} else {
		p.error(source.Range{Start: m.Machine, End: p.prevEnd}, diag.E0012, "the transitions: a map [state: [states], …]", "an expression")
	}
	if p.tok.Kind == token.COMMA {
		p.next()
		if p.tok.Kind != token.RPAREN {
			name := p.parseIdent()
			p.expect(token.COLON)
			x, ok := p.parseExpr().(*ast.BracketExpr)
			if name.Name != "start" || !ok {
				p.error(source.Range{Start: name.Pos(), End: p.prevEnd}, diag.E0012, "start: [states], the states a record is created in", "an argument")
			} else {
				m.Start = x
			}
		}
	}
	m.Rparen = p.expectClose(token.RPAREN)
	p.expectNewline()
	return m
}

// parseGroup parses group(name, [states]).
func (p *parser) parseGroup(doc *ast.CommentGroup) *ast.GroupDecl {
	m := &ast.GroupDecl{Doc: doc, Group: p.tok.Pos}
	p.next()
	p.expect(token.LPAREN)
	m.Name = p.parseIdent()
	p.expect(token.COMMA)
	if x, ok := p.parseExpr().(*ast.BracketExpr); ok {
		m.States = x
	} else {
		p.error(source.Range{Start: m.Group, End: p.prevEnd}, diag.E0012, "the states: a list [state, …]", "an expression")
	}
	m.Rparen = p.expectClose(token.RPAREN)
	p.expectNewline()
	return m
}

// parseTimeout parses timeout(state, after:/at:/every: …, run:/go: …).
func (p *parser) parseTimeout(doc *ast.CommentGroup) *ast.TimeoutDecl {
	m := &ast.TimeoutDecl{Doc: doc, Timeout: p.tok.Pos}
	p.next()
	args := p.parseArgs()
	m.Rparen = args.Rparen
	if len(args.Args) > 0 && args.Args[0].Name == nil {
		if id, ok := args.Args[0].Value.(*ast.Ident); ok {
			m.State = id
		}
	}
	if m.State == nil {
		p.error(source.Range{Start: m.Timeout, End: args.End()}, diag.E0012, "a state as the first argument", "arguments")
		m.State = &ast.Ident{NamePos: m.Timeout}
	} else {
		m.Args = args.Args[1:]
	}
	p.expectNewline()
	return m
}

// parseScope reads scope Name(me Actor) Type and its body (plan 0029).
func (p *parser) parseScope(doc *ast.CommentGroup, anns *annotations) *ast.ScopeDecl {
	d := &ast.ScopeDecl{Doc: doc, AnnPos: anns.pos(), Default: anns.take("default") != nil, Scope: p.tok.Pos}
	anns.done()
	p.next()
	d.Name = p.parseIdent()
	d.Params = p.parseParams()
	d.Target = p.parseIdent()
	p.expectNewline()
	d.Body = p.parseBlock(headerRange(d.Scope, d.Target), whatScope)
	return d
}

// parseTraitList reads (Trait, Generic<T>, …) after a type name (plan 0030).
func (p *parser) parseTraitList() *ast.TraitList {
	l := &ast.TraitList{Lparen: p.tok.Pos}
	p.next()
	for !p.at(token.RPAREN) && !p.atLineEnd() {
		if p.at(token.IDENT) && p.peek(1).Kind == token.DOT && p.peek(2).Kind == token.IDENT && p.peek(3).Kind == token.LT {
			// A module's generic trait: std.Role<Admin>.
			first := p.parseIdent()
			p.next() // .
			second := p.parseIdent()
			g := &ast.GenericType{Name: &ast.Ident{NamePos: first.Pos(), Name: first.Name + "." + second.Name}, Lt: p.tok.Pos}
			p.next() // <
			for !p.at(token.GT) && !p.atLineEnd() {
				g.Args = append(g.Args, p.parseType())
				if !p.at(token.COMMA) {
					break
				}
				p.next()
			}
			g.Gt = p.expectClose(token.GT)
			l.List = append(l.List, g)
		} else {
			l.List = append(l.List, p.parseType())
		}
		if !p.at(token.COMMA) {
			break
		}
		p.next()
	}
	l.Rparen = p.expectClose(token.RPAREN)
	return l
}

// parseTrait reads trait Name[<T, …>][(Traits)] and its members (plan 0030).
func (p *parser) parseTrait(doc *ast.CommentGroup) *ast.TraitDecl {
	d := &ast.TraitDecl{Doc: doc, Trait: p.tok.Pos}
	p.next()
	d.Name = p.parseIdent()
	if p.at(token.LT) {
		d.Lt = p.tok.Pos
		p.next()
		for p.at(token.IDENT) {
			d.Params = append(d.Params, p.parseIdent())
			if !p.at(token.COMMA) {
				break
			}
			p.next()
		}
		d.Gt = p.expectClose(token.GT)
	}
	if p.at(token.LPAREN) {
		d.Traits = p.parseTraitList()
	}
	d.Members = p.parseMemberBlock(d.Pos(), d.Name, whatTrait, p.parseEntityMember)
	d.EndPos = p.prevEnd
	return d
}

// parseNativeFunc reads a function of a native module: name(params) Result.
func (p *parser) parseNativeFunc() ast.Member {
	doc := p.doc(p.tok.Pos)
	if !p.at(token.IDENT) {
		return p.badMember(p.tok.Pos, wantNativeFunc)
	}
	if p.atWord("type") && p.peek(1).Kind == token.IDENT {
		t := &ast.NativeType{Doc: doc, Type: p.tok.Pos}
		p.next()
		t.Name = p.parseIdent()
		p.expectNewline()
		return t
	}
	f := &ast.NativeFunc{Doc: doc, Name: p.parseIdent()}
	f.Params = p.parseParams()
	f.Result = p.parseType()
	p.expectNewline()
	return f
}
