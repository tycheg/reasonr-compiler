package module

import (
	"fmt"
	"strings"

	"github.com/tycheg/reasonr-compiler/internal/ast"
	"github.com/tycheg/reasonr-compiler/internal/diag"
)

// FanoutPage is the page size a fan-out reads its rows by.
const FanoutPage = 100

// expandFanouts lowers fanout(over: T.query(…), run: command(…)) in the
// commands of aggregates and actors (plan 0027) onto timers and prepare:
//
//   - the statement becomes a timer of the private command _fanout<N>Step of
//     the calling type, which carries the values of the query's and the
//     command's arguments;
//   - the step reads a page of the query in its prepare, calls the private
//     command _fanout<Type><N>Arm of each row's record, and sets a timer of
//     itself for the next page;
//   - the arm sets a timer of the run command on its own record, so each
//     row runs in its own unit of work, in parallel, and survives a crash.
func (p *Program) expandFanouts(bag *diag.Bag) {
	entities := map[string]int{}
	for i, d := range p.Decls {
		if e, ok := d.(*ast.EntityDecl); ok {
			entities[p.key(e, e.Name.Name)] = i
		}
	}
	arms := map[int][]string{} // the arm commands to add to a type, by its index in Decls
	for i, d := range p.Decls {
		e, ok := d.(*ast.EntityDecl)
		if !ok || !hasFanout(e) {
			continue
		}
		f := &fanouts{p: p, e: e, entities: entities, arms: arms, bag: bag, file: p.FileAt(e.Pos())}
		if x := f.expand(); x != nil {
			p.Decls[i] = x
		}
	}
	for i, texts := range arms {
		t := p.Decls[i].(*ast.EntityDecl)
		members := p.generated(t, "fanout arms", typeHead(t)+"\n"+strings.Join(texts, ""), bag)
		if members == nil {
			continue
		}
		cp := *t
		cp.Members = append(append([]ast.Member(nil), t.Members...), members...)
		p.Decls[i] = &cp
	}
}

// hasFanout reports whether a command of e calls fanout.
func hasFanout(e *ast.EntityDecl) bool {
	found := false
	for _, m := range e.Members {
		if c, ok := m.(*ast.CommandDecl); ok && c.Body != nil {
			ast.Inspect(c.Body, func(n ast.Node) bool {
				if isFanout(n) {
					found = true
				}
				return !found
			})
		}
	}
	return found
}

func isFanout(n ast.Node) bool {
	c, ok := n.(*ast.CallExpr)
	return ok && isCall(c, "fanout")
}

func isCall(c *ast.CallExpr, name string) bool {
	id, ok := c.Fun.(*ast.Ident)
	return ok && id.Name == name
}

// fanouts lowers the fan-outs of one type.
type fanouts struct {
	p        *Program
	e        *ast.EntityDecl
	file     *File
	entities map[string]int
	arms     map[int][]string
	bag      *diag.Bag
	n        int
	members  strings.Builder // the step commands
	starts   []string        // the statements that start each fan-out, in order
}

func (f *fanouts) expand() *ast.EntityDecl {
	out := *f.e
	out.Members = nil
	var stmts []ast.Stmt
	for _, m := range f.e.Members {
		c, ok := m.(*ast.CommandDecl)
		if !ok || c.Body == nil {
			out.Members = append(out.Members, m)
			continue
		}
		cp := *c
		cp.Body = f.walk(c.Body, &stmts)
		out.Members = append(out.Members, &cp)
	}
	if f.n == 0 {
		return &out // every fan-out was reported and dropped
	}
	// cancelFanout(id) ends the run whose id it is, so its next page stops.
	f.members.WriteString("  command _fanoutCancel(fanoutId string)\n")
	for i := 1; i <= f.n; i++ {
		fmt.Fprintf(&f.members, "    if _fanout%dRun == fanoutId\n      _fanout%dEnded()\n", i, i)
	}
	f.members.WriteString("\n")
	// The start statements are parsed in a holder command and put in place.
	var b strings.Builder
	b.WriteString(typeHead(f.e) + "\n" + f.members.String())
	b.WriteString("  command _fanoutStarts()\n")
	for _, s := range f.starts {
		b.WriteString("    " + s + "\n")
	}
	members := f.p.generated(f.e, "fanout", b.String(), f.bag)
	if members == nil {
		return nil
	}
	var holder *ast.CommandDecl
	for _, m := range members {
		if c, ok := m.(*ast.CommandDecl); ok && c.Name.Name == "_fanoutStarts" {
			holder = c
			continue
		}
		out.Members = append(out.Members, m)
	}
	if holder == nil || len(holder.Body.List) != len(stmts) {
		return nil
	}
	for i, s := range stmts {
		switch s := s.(type) {
		case *ast.ExprStmt:
			*s = *holder.Body.List[i].(*ast.ExprStmt)
		case *ast.LetStmt:
			*s = *holder.Body.List[i].(*ast.LetStmt)
		}
	}
	return &out
}

// walk copies a block, lowering its fan-out statements; stmts collects the
// copies the start statements replace.
func (f *fanouts) walk(b *ast.Block, stmts *[]ast.Stmt) *ast.Block {
	if b == nil {
		return nil
	}
	cp := *b
	cp.List = make([]ast.Stmt, 0, len(b.List))
	for _, s := range b.List {
		switch s := s.(type) {
		case *ast.ExprStmt:
			if isFanout(s.X) {
				// A reported fan-out is dropped, so the checker does not repeat it.
				if f.lower(s.X.(*ast.CallExpr), "") {
					x := *s
					*stmts = append(*stmts, &x)
					cp.List = append(cp.List, &x)
				}
				continue
			}
			if c, ok := s.X.(*ast.CallExpr); ok && isCall(c, "cancelFanout") && len(c.Args.Args) == 1 {
				// cancelFanout(id) calls the type's generated _fanoutCancel.
				x := *s
				at := c.Pos()
				x.X = &ast.CallExpr{Fun: &ast.Ident{NamePos: at, Name: "_fanoutCancel"}, Args: &ast.ArgList{Lparen: c.Args.Lparen, Rparen: c.Args.Rparen,
					Args: []*ast.Arg{{Name: &ast.Ident{NamePos: at, Name: "fanoutId"}, Colon: at, Value: c.Args.Args[0].Value}}}}
				cp.List = append(cp.List, &x)
				continue
			}
		case *ast.LetStmt:
			if isFanout(s.Value) {
				// let id = fanout(…): the run's id, then the start.
				if f.lower(s.Value.(*ast.CallExpr), s.Name.Name) {
					l := *s
					x := &ast.ExprStmt{X: s.Value}
					*stmts = append(*stmts, &l, x)
					cp.List = append(cp.List, &l, x)
				}
				continue
			}
		case *ast.IfStmt:
			cp.List = append(cp.List, f.ifCopy(s, stmts))
			continue
		case *ast.ForStmt:
			x := *s
			x.Body = f.walk(s.Body, stmts)
			cp.List = append(cp.List, &x)
			continue
		case *ast.WhileStmt:
			x := *s
			x.Body = f.walk(s.Body, stmts)
			cp.List = append(cp.List, &x)
			continue
		}
		ast.Inspect(s, func(n ast.Node) bool {
			if isFanout(n) {
				f.bag.Add(diag.E1280, rangeOf(n), "fanout(over:, run:) is a statement of a command, or the value of a let: let id = fanout(…)")
			}
			return true
		})
		cp.List = append(cp.List, s)
	}
	return &cp
}

func (f *fanouts) ifCopy(s *ast.IfStmt, stmts *[]ast.Stmt) *ast.IfStmt {
	x := *s
	x.Body = f.walk(s.Body, stmts)
	switch e := s.Else.(type) {
	case *ast.IfStmt:
		x.Else = f.ifCopy(e, stmts)
	case *ast.Block:
		x.Else = f.walk(e, stmts)
	}
	return &x
}

// lower generates the step of one fan-out and its start statement, and
// the arm of its target type; false when it is reported.
func (f *fanouts) lower(call *ast.CallExpr, let string) bool {
	fail := func(n ast.Node, msg string) bool {
		f.bag.Add(diag.E1280, rangeOf(n), msg)
		return false
	}
	var over, run *ast.CallExpr
	for _, a := range call.Args.Args {
		x, _ := a.Value.(*ast.CallExpr)
		switch {
		case a.Name != nil && a.Name.Name == "over":
			over = x
		case a.Name != nil && a.Name.Name == "run":
			run = x
		default:
			return fail(a.Value, "fanout takes over: Type.query(…) and run: command(…)")
		}
	}
	if over == nil || run == nil {
		return fail(call, "fanout takes over: Type.query(…) and run: command(…)")
	}
	sel, ok := over.Fun.(*ast.SelectorExpr)
	typ, ok2 := exprName(sel)
	if !ok || !ok2 {
		return fail(over, "over is a query of a type: Unit.offline(base: base)")
	}
	ti, ok := f.entities[f.p.key(f.e, typ.Name)]
	if !ok {
		return fail(typ, "no aggregate or actor "+typ.Name+" in this bounded context")
	}
	t := f.p.Decls[ti].(*ast.EntityDecl)
	q := queryOf(t, sel.Sel.Name)
	if q == nil {
		return fail(sel.Sel, typ.Name+" has no query "+sel.Sel.Name)
	}
	row, pageReq, ok := pageRow(q)
	if !ok {
		return fail(sel.Sel, sel.Sel.Name+" returns page<Row> and takes a PageRequest, so a fan-out pages it")
	}
	idField := f.idField(t, row)
	if idField == "" {
		return fail(sel.Sel, "the rows of "+sel.Sel.Name+" have no field of type "+typ.Name+".Id: a fan-out runs a command on each row's record")
	}
	runName, ok := run.Fun.(*ast.Ident)
	if !ok {
		return fail(run, "run is a command of "+typ.Name+": deliver(…)")
	}
	cmd := commandOf(t, runName.Name)
	if cmd == nil {
		return fail(runName, typ.Name+" has no command "+runName.Name)
	}
	f.n++
	n := f.n
	// The step's parameters: the cursor, the query's arguments, the command's.
	var params, passed, again []string
	qargs := map[string]ast.Expr{}
	for _, a := range over.Args.Args {
		if a.Name != nil {
			qargs[a.Name.Name] = a.Value
		}
	}
	var call1 []string
	for _, prm := range q.Params.List {
		if prm.Name.Name == pageReq {
			call1 = append(call1, pageReq+": pageRequest(size: "+fmt.Sprint(FanoutPage)+", cursor: _cursor)")
			continue
		}
		v, given := qargs[prm.Name.Name]
		if !given {
			if prm.Default != nil {
				continue
			}
			return fail(over, "the argument "+prm.Name.Name+" of "+typ.Name+"."+q.Name.Name+" is not passed")
		}
		name := "_q" + prm.Name.Name
		params = append(params, name+" "+f.textOf(prm.Type))
		passed = append(passed, name+": "+f.textOf(v))
		again = append(again, name+": "+name)
		call1 = append(call1, prm.Name.Name+": "+name)
	}
	rargs := map[string]ast.Expr{}
	for _, a := range run.Args.Args {
		if a.Name != nil {
			rargs[a.Name.Name] = a.Value
		}
	}
	var armParams, armPass, runPass []string
	for _, prm := range cmd.Params.List {
		v, given := rargs[prm.Name.Name]
		if !given {
			if prm.Default != nil {
				continue
			}
			return fail(run, "the argument "+prm.Name.Name+" of "+runName.Name+" is not passed")
		}
		name := "_r" + prm.Name.Name
		typeText := f.textOf(prm.Type)
		params = append(params, name+" "+typeText)
		passed = append(passed, name+": "+f.textOf(v))
		again = append(again, name+": "+name)
		armParams = append(armParams, prm.Name.Name+" "+typeText)
		armPass = append(armPass, prm.Name.Name+": "+name)
		runPass = append(runPass, prm.Name.Name+": "+prm.Name.Name)
	}
	step := fmt.Sprintf("_fanout%dStep", n)
	start := fmt.Sprintf("_fanout%dStart", n)
	arm := fmt.Sprintf("_fanout%s%dArm", f.e.Name.Name, n)
	w := &f.members
	// The run: its id is in a field while it runs; ending or cancelling
	// clears it, and a step of another run stops.
	fmt.Fprintf(w, "  _fanout%dRun string\n\n", n)
	fmt.Fprintf(w, "  event _fanout%dStarted(_r string)\n    _fanout%dRun = _r\n\n", n, n)
	fmt.Fprintf(w, "  event _fanout%dEnded()\n    _fanout%dRun = \"\"\n\n", n, n)
	stepParams := append([]string{"_run string", "_done int", "_cursor string?"}, params...)
	fmt.Fprintf(w, "  command %s(%s)\n", start, strings.Join(append([]string{"_run string"}, params...), ", "))
	fmt.Fprintf(w, "    _fanout%dStarted(_r: _run)\n", n)
	fmt.Fprintf(w, "    schedule(at: now, run: %s(%s))\n\n", step, strings.Join(append([]string{"_run: _run", "_done: 0", "_cursor: none"}, again...), ", "))
	fmt.Fprintf(w, "  command %s(%s)\n", step, strings.Join(stepParams, ", "))
	fmt.Fprintf(w, "    prepare\n      let _rows page<%s> = %s.%s(%s)\n", f.textOf(row), typ.Name, q.Name.Name, strings.Join(call1, ", "))
	fmt.Fprintf(w, "    if _fanout%dRun != _run\n      return\n", n)
	fmt.Fprintf(w, "    for _row in _rows.items\n      [_row.%s].%s(%s)\n", idField, arm, strings.Join(armPass, ", "))
	fmt.Fprintf(w, "    let _n = _done + _rows.items.count\n")
	fmt.Fprintf(w, "    if _rows.next != none\n      schedule(at: now, run: %s(%s))\n",
		step, strings.Join(append([]string{"_run: _run", "_done: _n", "_cursor: _rows.next"}, again...), ", "))
	fmt.Fprintf(w, "    else\n      _fanout%dEnded()\n", n)
	if commandOf(f.e, "fanoutProgress") != nil {
		// The calling type hears of each page (plan 0027): the rows started so far.
		fmt.Fprintf(w, "    fanoutProgress(fanoutId: _run, done: _n, failed: 0)\n")
	}
	w.WriteString("\n")
	runID := fmt.Sprintf(`"%d@" + string(now)`, n)
	if let != "" {
		f.starts = append(f.starts, "let "+let+" = "+runID)
		runID = let
	}
	f.starts = append(f.starts, fmt.Sprintf("%s(%s)", start, strings.Join(append([]string{"_run: " + runID}, passed...), ", ")))
	f.arms[ti] = append(f.arms[ti], fmt.Sprintf("  command %s(%s)\n    schedule(at: now, run: %s(%s))\n\n",
		arm, strings.Join(armParams, ", "), runName.Name, strings.Join(runPass, ", ")))
	return true
}

// idField is the first field of the row value whose type is t's identifier.
func (f *fanouts) idField(t *ast.EntityDecl, row ast.TypeExpr) string {
	nt, ok := row.(*ast.NamedType)
	if !ok || len(nt.Path) != 1 {
		return ""
	}
	want := t.Name.Name + ".Id"
	for _, d := range f.p.Decls {
		v, ok := d.(*ast.ValueDecl)
		if !ok || v.Name.Name != nt.Path[0].Name || f.p.key(v, v.Name.Name) != f.p.key(t, v.Name.Name) {
			continue
		}
		for _, m := range v.Members {
			if fd, ok := m.(*ast.FieldDecl); ok && ast.TypeString(fd.Type) == want {
				return fd.Name.Name
			}
		}
	}
	return ""
}

func exprName(sel *ast.SelectorExpr) (*ast.Ident, bool) {
	if sel == nil {
		return nil, false
	}
	id, ok := sel.X.(*ast.Ident)
	return id, ok
}

func queryOf(t *ast.EntityDecl, name string) *ast.QueryDecl {
	for _, m := range t.Members {
		if q, ok := m.(*ast.QueryDecl); ok && q.Name.Name == name && q.Body != nil {
			return q
		}
	}
	return nil
}

func commandOf(t *ast.EntityDecl, name string) *ast.CommandDecl {
	for _, m := range t.Members {
		if c, ok := m.(*ast.CommandDecl); ok && c.Name.Name == name {
			return c
		}
	}
	return nil
}

// pageRow is the row type of a query returning page<Row> and the name of
// its PageRequest parameter.
func pageRow(q *ast.QueryDecl) (ast.TypeExpr, string, bool) {
	g, ok := q.Result.(*ast.GenericType)
	if !ok || g.Name.Name != "page" || len(g.Args) != 1 {
		return nil, "", false
	}
	for _, prm := range q.Params.List {
		if ast.TypeString(prm.Type) == "PageRequest" {
			return g.Args[0], prm.Name.Name, true
		}
	}
	return nil, "", false
}

// textOf is the source text of a node in the file that holds it: a type
// declared in parts has its members, and the statements, in several files.
func (f *fanouts) textOf(n ast.Node) string {
	if n == nil {
		return ""
	}
	return text(f.p.FileAt(n.Pos()), n)
}

// text is the source text of a node in its file.
func text(file *File, n ast.Node) string {
	if file == nil || n == nil {
		return ""
	}
	src := file.Src.Source()
	return string(src[file.Src.Offset(n.Pos()):file.Src.Offset(n.End())])
}

// typeHead is the declaration line of a type: aggregate Job, actor Driver.
func typeHead(e *ast.EntityDecl) string {
	switch {
	case e.Owner != nil:
		return "entity " + e.Owner.Name + "." + e.Name.Name
	case e.IsActor:
		return "actor " + e.Name.Name
	}
	return "aggregate " + e.Name.Name
}

// generated parses the members of a type from generated text into a file of
// the type's bounded context; nil when the text has errors (reported).
func (p *Program) generated(e *ast.EntityDecl, what, src string, bag *diag.Bag) []ast.Member {
	file := p.FileAt(e.Pos())
	name := "generated"
	if file != nil {
		name = file.Rel
	}
	gf, diags := p.Generate(name+"#"+e.Name.Name+" "+what+".rr", []byte(src))
	if gf == nil || diag.HasErrors(diags) || len(gf.AST.Decls) != 1 {
		bag.Append(diags...)
		return nil
	}
	g := *gf
	if file != nil {
		g.Context, g.Dep = file.Context, file.Dep
	}
	p.Files = append(p.Files, &g)
	ed, ok := g.AST.Decls[0].(*ast.EntityDecl)
	if !ok {
		return nil
	}
	return ed.Members
}
