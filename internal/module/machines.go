package module

import (
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/tycheg/reasonr-compiler/internal/ast"
	"github.com/tycheg/reasonr-compiler/internal/diag"
	"github.com/tycheg/reasonr-compiler/internal/model"
	"github.com/tycheg/reasonr-compiler/internal/source"
	"github.com/tycheg/reasonr-compiler/internal/token"
)

// expandMachines lowers the state machines of the program's aggregates,
// actors and inner entities (plan 0031) into the constructs the language
// already has, so that the checker, the interpreter and the engines need
// nothing new:
//
//   - per machine field f a hidden field _fLast (the state the machine has
//     handled), a field per timeout with its timer, the event _fEntered and
//     the private command _fMoved;
//   - _fMoved runs at the end of every command of the type and before each of
//     its returns: it checks the transition from _fLast to f (wrongTransition),
//     cancels the timers of the state left, runs the on leave actions,
//     schedules the timers of the state entered and runs the on enter actions;
//   - @when(…) becomes a check at the start of the command (wrongState);
//   - a timeout with go: is a private command raising the event fTimedOut,
//     one with every: a private command that runs its action and schedules
//     itself again.
//
// The generated members are parsed from text into a file of the type's
// bounded context; the declarations of the program are copies, the module's
// files are not changed.
func (p *Program) expandMachines(bag *diag.Bag) {
	if p.mod == nil || p.mod.fset == nil {
		return
	}
	enums := map[string]*ast.EnumDecl{}
	for _, d := range p.Decls {
		if e, ok := d.(*ast.EnumDecl); ok {
			enums[p.key(e, e.Name.Name)] = e
			if _, dup := enums["\x00"+e.Name.Name]; !dup {
				enums["\x00"+e.Name.Name] = e
			}
		}
	}
	for i, d := range p.Decls {
		e, ok := d.(*ast.EntityDecl)
		if !ok || !hasMachine(e) {
			continue
		}
		if x := p.expandEntity(e, enums, bag); x != nil {
			p.Decls[i] = x
		}
	}
}

func hasMachine(e *ast.EntityDecl) bool {
	for _, m := range e.Members {
		if _, ok := m.(*ast.MachineDecl); ok {
			return true
		}
	}
	return false
}

// machine is a state machine being lowered.
type machine struct {
	decl     *ast.MachineDecl
	field    string
	enum     string // the type name of the field as written
	states   []string
	starts   []string            // the states a record is created in (start:); none — any
	targets  map[string][]string // a key state → the states it may go to
	timeouts []*ast.TimeoutDecl
	enters   map[string][]*ast.OnDecl
	leaves   map[string][]*ast.OnDecl
}

func (p *Program) expandEntity(e *ast.EntityDecl, enums map[string]*ast.EnumDecl, bag *diag.Bag) *ast.EntityDecl {
	fields := map[string]*ast.FieldDecl{}
	groups := map[string][]string{}
	var machines []*machine
	var rest []ast.Member
	for _, m := range e.Members {
		switch m := m.(type) {
		case *ast.FieldDecl:
			fields[m.Name.Name] = m
		case *ast.GroupDecl:
			if m.States != nil {
				for _, x := range m.States.Elems {
					if id, ok := x.(*ast.Ident); ok {
						groups[m.Name.Name] = append(groups[m.Name.Name], id.Name)
					}
				}
			}
		}
	}
	for _, m := range e.Members {
		md, ok := m.(*ast.MachineDecl)
		if !ok {
			continue
		}
		f := fields[md.Field.Name]
		var en *ast.EnumDecl
		if f != nil {
			if nt, ok := f.Type.(*ast.NamedType); ok {
				name := nt.Path[len(nt.Path)-1].Name
				en = enums[p.key(e, name)]
				if en == nil {
					en = enums["\x00"+name]
				}
			}
		}
		if en == nil || isOptional(f) {
			bag.Add(diag.E1270, source.Range{Start: md.Field.Pos(), End: md.Field.End()}, md.Field.Name)
			continue
		}
		mc := &machine{decl: md, field: md.Field.Name, enum: ast.TypeString(f.Type), targets: map[string][]string{},
			enters: map[string][]*ast.OnDecl{}, leaves: map[string][]*ast.OnDecl{}}
		for _, v := range en.Values {
			mc.states = append(mc.states, v.Name.Name)
		}
		machines = append(machines, mc)
	}
	if len(machines) == 0 {
		return nil
	}
	byState := func(name string) *machine {
		for _, mc := range machines {
			for _, s := range mc.states {
				if s == name {
					return mc
				}
			}
		}
		if g := groups[name]; len(g) > 0 {
			for _, mc := range machines {
				for _, s := range mc.states {
					if s == g[0] {
						return mc
					}
				}
			}
		}
		return nil
	}
	// expand is the states of a state or a group name; unknown names are E1271.
	expand := func(mc *machine, id *ast.Ident) []string {
		if g := groups[id.Name]; len(g) > 0 {
			var out []string
			for _, s := range g {
				out = append(out, expandOne(mc, s, id, bag)...)
			}
			return out
		}
		return expandOne(mc, id.Name, id, bag)
	}
	for _, mc := range machines {
		if mc.decl.Map == nil {
			continue
		}
		for _, en := range mc.decl.Map.Entries {
			key, ok := en.Key.(*ast.Ident)
			if !ok {
				continue
			}
			var to []string
			if b, ok := en.Value.(*ast.BracketExpr); ok {
				for _, x := range b.Elems {
					if id, ok := x.(*ast.Ident); ok {
						to = append(to, expand(mc, id)...)
					}
				}
			}
			for _, from := range expand(mc, key) {
				mc.targets[from] = append(mc.targets[from], to...)
			}
		}
		if mc.decl.Start != nil {
			for _, x := range mc.decl.Start.Elems {
				if id, ok := x.(*ast.Ident); ok {
					mc.starts = append(mc.starts, expand(mc, id)...)
				}
			}
		}
		reachable(mc, bag)
	}
	for _, m := range e.Members {
		switch m := m.(type) {
		case *ast.TimeoutDecl:
			mc := byState(m.State.Name)
			if mc == nil {
				bag.Add(diag.E1271, source.Range{Start: m.State.Pos(), End: m.State.End()}, m.State.Name, machines[0].field, machines[0].enum)
				continue
			}
			if msg := timeoutError(m); msg != "" {
				bag.Add(diag.E1273, source.Range{Start: m.Pos(), End: m.End()}, m.State.Name, msg)
				continue
			}
			mc.timeouts = append(mc.timeouts, m)
		case *ast.OnDecl:
			if m.State == nil {
				rest = append(rest, m)
				continue
			}
			mc := byState(m.State.Name)
			if mc == nil {
				bag.Add(diag.E1271, source.Range{Start: m.State.Pos(), End: m.State.End()}, m.State.Name, machines[0].field, machines[0].enum)
				continue
			}
			for _, s := range expand(mc, m.State) {
				if m.Event.Name == "enter" {
					mc.enters[s] = append(mc.enters[s], m)
				} else {
					mc.leaves[s] = append(mc.leaves[s], m)
				}
			}
		case *ast.MachineDecl, *ast.GroupDecl:
		default:
			rest = append(rest, m)
		}
	}

	file := p.FileAt(e.Pos())
	gen := &genText{p: p, e: e, file: file, expand: expand, byState: byState, all: machines, bag: bag}
	src, spliced := gen.text(machines, fields)
	name := "machines"
	if file != nil {
		name = file.Rel
	}
	gf, diags := p.Generate(name+"#machines.rr", []byte(src))
	if gf == nil {
		return nil
	}
	if diag.HasErrors(diags) {
		// A bug of the lowering: show the generated text in the diagnostics.
		bag.Append(diags...)
		return nil
	}
	g := *gf
	if file != nil {
		g.Context, g.Dep = file.Context, file.Dep
	}
	p.Files = append(p.Files, &g)
	moved := make([]string, 0, len(machines))
	for _, mc := range machines {
		moved = append(moved, "_"+mc.field+"Moved")
	}
	var genMembers []ast.Member
	if len(g.AST.Decls) == 1 {
		if gd, ok := g.AST.Decls[0].(*ast.EntityDecl); ok {
			genMembers = gd.Members
		}
	}
	// The bodies of on enter and on leave go into their generated commands.
	for _, m := range genMembers {
		if c, ok := m.(*ast.CommandDecl); ok {
			if on := spliced[c.Name.Name]; on != nil {
				// An action may change the state again: it ends with _fMoved too.
				c.Body = withEpilogue(on.Body, moved, on.Pos())
			}
		}
	}
	out := *e
	out.Members = nil
	whenN := 0
	nested := p.ownCallsOnly(e)
	for _, m := range rest {
		c, ok := m.(*ast.CommandDecl)
		if !ok || c.Body == nil {
			out.Members = append(out.Members, m)
			continue
		}
		cp := *c
		var guard []ast.Stmt
		if c.When != nil {
			whenN++
			guard = gen.guardStmts(c, whenN)
		}
		if nested[c.Name.Name] {
			// Only the type's own commands call it: the caller's end checks
			// the machines, so a step before the creating event does not
			// create the record in its first state.
			cp.Body = c.Body
		} else {
			cp.Body = withEpilogue(c.Body, moved, c.Name.Pos())
		}
		if guard != nil {
			b := *cp.Body
			b.List = append(guard, b.List...)
			cp.Body = &b
		}
		if q, ok := p.Prepares[c]; ok {
			// The copy is the command now: the engine runs its prepare.
			delete(p.Prepares, c)
			p.Prepares[&cp] = q
		}
		out.Members = append(out.Members, &cp)
	}
	out.Members = append(out.Members, genMembers...)
	if len(gen.guards) > 0 {
		gf2, d2 := p.Generate(name+"#guards.rr", []byte(gen.guardText()))
		if gf2 != nil && !diag.HasErrors(d2) && len(gf2.AST.Decls) == 1 {
			g2 := *gf2
			if file != nil {
				g2.Context, g2.Dep = file.Context, file.Dep
			}
			p.Files = append(p.Files, &g2)
			out.Members = append(out.Members, gf2.AST.Decls[0].(*ast.EntityDecl).Members...)
		} else {
			bag.Append(d2...)
		}
	}
	if p.Machines == nil {
		p.Machines = map[ast.Decl][]model.MachineInfo{}
	}
	for _, mc := range machines {
		info := model.MachineInfo{Field: mc.field, Guards: gen.whenOf[mc.field]}
		for _, from := range mc.states {
			for _, to := range mc.targets[from] {
				info.Moves = append(info.Moves, model.Move{From: from, To: to})
			}
		}
		p.Machines[&out] = append(p.Machines[&out], info)
	}
	return &out
}

func expandOne(mc *machine, name string, at *ast.Ident, bag *diag.Bag) []string {
	for _, s := range mc.states {
		if s == name {
			return []string{s}
		}
	}
	bag.Add(diag.E1271, source.Range{Start: at.Pos(), End: at.End()}, name, mc.field, mc.enum)
	return nil
}

// reachable reports the states no transition leads to from the start
// states, or from the first state when the machine names none (W1270).
func reachable(mc *machine, bag *diag.Bag) {
	if len(mc.states) == 0 {
		return
	}
	starts := mc.starts
	if len(starts) == 0 {
		starts = mc.states[:1]
	}
	seen := map[string]bool{}
	queue := []string{}
	for _, s := range starts {
		if !seen[s] {
			seen[s] = true
			queue = append(queue, s)
		}
	}
	for len(queue) > 0 {
		s := queue[0]
		queue = queue[1:]
		for _, t := range mc.targets[s] {
			if !seen[t] {
				seen[t] = true
				queue = append(queue, t)
			}
		}
	}
	for _, s := range mc.states {
		if !seen[s] {
			bag.Add(diag.W1270, source.Range{Start: mc.decl.Pos(), End: mc.decl.End()}, s, mc.field, strings.Join(starts, ", "))
		}
	}
}

// timeoutError checks the arguments of a timeout: one of after, at, every and
// one of run, go; every needs run.
func timeoutError(t *ast.TimeoutDecl) string {
	when := 0
	for _, n := range []string{"after", "at", "every"} {
		if t.Arg(n) != nil {
			when++
		}
	}
	what := 0
	for _, n := range []string{"run", "go"} {
		if t.Arg(n) != nil {
			what++
		}
	}
	for _, a := range t.Args {
		switch {
		case a.Name == nil:
			return "the arguments after the state are named"
		case !strings.Contains(" after at every run go ", " "+a.Name.Name+" "):
			return "unknown argument " + a.Name.Name + ": after, at, every, run or go"
		}
	}
	switch {
	case when != 1:
		return "one of after:, at: or every: says when"
	case what != 1:
		return "one of run: or go: says what"
	case t.Arg("every") != nil && t.Arg("run") == nil:
		return "every: repeats a command: run:"
	}
	if g := t.Arg("go"); g != nil {
		if _, ok := g.Value.(*ast.Ident); !ok {
			return "go: names a state"
		}
	}
	if r := t.Arg("run"); r != nil {
		if c, ok := r.Value.(*ast.CallExpr); !ok {
			return "run: calls a command of this aggregate: run: remind()"
		} else if _, ok := c.Fun.(*ast.Ident); !ok {
			return "run: calls a command of this aggregate: run: remind()"
		}
	}
	return ""
}

// withEpilogue returns a copy of a command body with calls of the machines'
// _fMoved before every return and at the end.
func withEpilogue(b *ast.Block, moved []string, pos source.Pos) *ast.Block {
	calls := func(at source.Pos) []ast.Stmt {
		var out []ast.Stmt
		for _, name := range moved {
			out = append(out, &ast.ExprStmt{X: &ast.CallExpr{
				Fun:  &ast.Ident{NamePos: at, Name: name},
				Args: &ast.ArgList{Lparen: at, Rparen: at},
			}})
		}
		return out
	}
	var walk func(b *ast.Block, last bool) *ast.Block
	walk = func(b *ast.Block, last bool) *ast.Block {
		out := *b
		out.List = nil
		for _, s := range b.List {
			switch s := s.(type) {
			case *ast.ReturnStmt:
				out.List = append(out.List, calls(s.Pos())...)
				out.List = append(out.List, s)
			case *ast.IfStmt:
				out.List = append(out.List, ifCopy(s, walk))
			case *ast.ForStmt:
				cp := *s
				cp.Body = walk(s.Body, false)
				out.List = append(out.List, &cp)
			case *ast.WhileStmt:
				cp := *s
				cp.Body = walk(s.Body, false)
				out.List = append(out.List, &cp)
			case *ast.MatchStmt:
				cp := *s
				cp.Arms = nil
				for _, a := range s.Arms {
					ac := *a
					ac.Body = walk(a.Body, false)
					cp.Arms = append(cp.Arms, &ac)
				}
				if s.Else != nil {
					cp.Else = walk(s.Else, false)
				}
				out.List = append(out.List, &cp)
			default:
				out.List = append(out.List, s)
			}
		}
		if last {
			end := pos
			if len(b.List) > 0 {
				end = b.List[len(b.List)-1].End()
			}
			out.List = append(out.List, calls(end)...)
		}
		return &out
	}
	return walk(b, true)
}

func ifCopy(s *ast.IfStmt, walk func(*ast.Block, bool) *ast.Block) *ast.IfStmt {
	cp := *s
	cp.Body = walk(s.Body, false)
	switch e := s.Else.(type) {
	case *ast.IfStmt:
		cp.Else = ifCopy(e, walk)
	case *ast.Block:
		cp.Else = walk(e, false)
	}
	return &cp
}

// genText builds the text of the generated members.
type genText struct {
	p       *Program
	e       *ast.EntityDecl
	file    *File
	expand  func(*machine, *ast.Ident) []string
	byState func(string) *machine
	all     []*machine
	bag     *diag.Bag
	b       strings.Builder
	guards  []string // the rules and commands of @when guards
	// when are the @when guards by machine field: the UI hides a command
	// in the other states.
	whenOf map[string][]model.Guard
}

// src is the text of n in the file it is in: the parts of an aggregate
// declared across files (§10.8) are in different files.
func (g *genText) src(n ast.Node) string {
	f := g.p.FileAt(n.Pos())
	if f == nil {
		f = g.file
	}
	if f == nil || !f.Src.Contains(n.Pos()) {
		return ""
	}
	s := f.Src.Source()
	return string(s[f.Src.Offset(n.Pos()):f.Src.Offset(n.End())])
}

func (g *genText) line(format string, args ...any) {
	fmt.Fprintf(&g.b, format, args...)
	g.b.WriteByte('\n')
}

// head is the declaration line of the type: aggregate Job, actor Driver, entity Trip.Offer.
func (g *genText) head() string {
	e := g.e
	switch {
	case e.Owner != nil:
		return "entity " + e.Owner.Name + "." + e.Name.Name
	case e.IsActor:
		return "actor " + e.Name.Name
	}
	return "aggregate " + e.Name.Name
}

// text returns the generated members and the on enter and on leave
// reactions whose bodies become the generated commands named by the keys.
func (g *genText) text(machines []*machine, fields map[string]*ast.FieldDecl) (string, map[string]*ast.OnDecl) {
	spliced := map[string]*ast.OnDecl{}
	g.line("# Generated from the state machines of %s (plan 0031).", g.e.Name.Name)
	g.line("%s", g.head())
	declared := map[string]bool{}
	for _, m := range g.e.Members {
		if er, ok := m.(*ast.ErrorDecl); ok {
			declared[er.Name.Name] = true
		}
	}
	guarded := false
	for _, m := range g.e.Members {
		if c, ok := m.(*ast.CommandDecl); ok && c.When != nil {
			guarded = true
		}
	}
	if guarded && !declared["wrongState"] {
		g.line("  error wrongState(machine string, current string)")
	}
	if !declared["wrongTransition"] {
		g.line("  error wrongTransition(machine string, from string, next string)")
	}
	for _, mc := range machines {
		f, T := mc.field, mc.enum
		g.line("  _%sLast %s?", f, T)
		var tparams, tassign []string
		for i := range mc.timeouts {
			g.line("  _%sT%d Timer.Id?", f, i)
			tparams = append(tparams, fmt.Sprintf("t%d Timer.Id?", i))
			tassign = append(tassign, fmt.Sprintf("    _%sT%d = t%d", f, i, i))
		}
		g.line("  event _%sEntered(from %s?, next %s%s)", f, T, T, prefixed(", ", tparams))
		g.line("    _%sLast = next", f)
		for _, a := range tassign {
			g.line("%s", a)
		}
		hasGo := false
		for i, t := range mc.timeouts {
			if t.Arg("every") != nil {
				g.line("  event _%sTimer%d(t Timer.Id?)", f, i)
				g.line("    _%sT%d = t", f, i)
			}
			if t.Arg("go") != nil {
				hasGo = true
			}
		}
		if hasGo {
			g.line("  event %sTimedOut(from %s, next %s)", f, T, T)
			g.line("    %s = next", f)
		}
		// _fMoved: the transition the commands made.
		g.line("  command _%sMoved()", f)
		g.line("    if hasErrors || _%sLast == %s", f, f)
		g.line("      return")
		// Nothing has happened to the record yet (a private command called
		// before the creating event): it is not created in its first state.
		g.line("    if _%sLast == none && ![id]", f)
		g.line("      return")
		var bad []string
		for _, s := range mc.states {
			to := uniq(mc.targets[s])
			if len(to) == 0 {
				bad = append(bad, fmt.Sprintf("_%sLast == %s", f, mc.q(s)))
			} else {
				bad = append(bad, fmt.Sprintf("_%sLast == %s && %s !in [%s]", f, mc.q(s), f, mc.qs(to)))
			}
		}
		g.line("    if _%sLast != none", f)
		g.line("      if %s", strings.Join(bad, " || "))
		g.line("        wrongTransition(machine: %q, from: string(_%sLast), next: string(%s))", f, f, f)
		g.line("        return")
		if len(mc.starts) > 0 {
			// Created: the record begins in one of the start states.
			g.line("    if _%sLast == none && %s !in [%s]", f, f, mc.qs(mc.starts))
			g.line("      wrongTransition(machine: %q, from: \"\", next: string(%s))", f, f)
			g.line("      return")
		}
		for i := range mc.timeouts {
			g.line("    cancel(_%sT%d)", f, i)
		}
		for i := range mc.timeouts {
			g.line("    let t%d Timer.Id? = none", i)
		}
		for i, t := range mc.timeouts {
			states := g.expand(mc, t.State)
			if len(states) == 0 {
				continue
			}
			g.line("    if %s in [%s]", f, mc.qs(states))
			g.line("      t%d = schedule(at: %s, run: %s)", i, g.when(t, i), g.action(mc, t, i))
		}
		var targs []string
		for i := range mc.timeouts {
			targs = append(targs, fmt.Sprintf("t%d: t%d", i, i))
		}
		g.line("    _%sEntered(from: _%sLast, next: %s%s)", f, f, f, prefixed(", ", targs))
		// The actions run in a reaction to _fEntered, after the command:
		// they may call commands, which end with _fMoved again.
		var react []string
		for _, s := range mc.states {
			for k := range mc.leaves[s] {
				name := fmt.Sprintf("_%sLeave%s%d", f, upper(s), k)
				react = append(react, fmt.Sprintf("    if from == %s\n      %s()", mc.q(s), name))
				spliced[name] = mc.leaves[s][k]
			}
		}
		for _, s := range mc.states {
			for k := range mc.enters[s] {
				name := fmt.Sprintf("_%sEnter%s%d", f, upper(s), k)
				react = append(react, fmt.Sprintf("    if next == %s\n      %s()", mc.q(s), name))
				spliced[name] = mc.enters[s][k]
			}
		}
		if len(react) > 0 {
			g.line("  on _%sEntered", f)
			for _, r := range react {
				g.line("%s", r)
			}
		}
		for name := range spliced {
			if strings.HasPrefix(name, "_"+f) {
				g.line("  command %s()", name)
				g.line("    return") // the body is the reaction's, spliced after parsing
			}
		}
		for i, t := range mc.timeouts {
			states := g.expand(mc, t.State)
			switch {
			case t.Arg("go") != nil:
				g.line("  command _%sTimeout%d()", f, i)
				g.line("    if %s in [%s]", f, mc.qs(states))
				g.line("      %sTimedOut(from: %s, next: %s)", f, f, mc.q(g.src(t.Arg("go").Value)))
				g.line("    _%sMoved()", f)
			case t.Arg("every") != nil:
				g.line("  command _%sEvery%d()", f, i)
				g.line("    if %s !in [%s]", f, mc.qs(states))
				g.line("      return")
				g.line("    %s", g.src(t.Arg("run").Value))
				g.line("    let t = schedule(at: now + %s, run: _%sEvery%d())", g.src(t.Arg("every").Value), f, i)
				g.line("    _%sTimer%d(t: t)", f, i)
				g.line("    _%sMoved()", f)
			}
		}
	}
	_ = fields
	return g.b.String(), spliced
}

// when is the time of a timeout's timer.
func (g *genText) when(t *ast.TimeoutDecl, i int) string {
	switch {
	case t.Arg("after") != nil:
		return "now + " + g.src(t.Arg("after").Value)
	case t.Arg("at") != nil:
		return g.src(t.Arg("at").Value)
	}
	return "now + " + g.src(t.Arg("every").Value)
}

// action is the command a timeout's timer runs.
func (g *genText) action(mc *machine, t *ast.TimeoutDecl, i int) string {
	switch {
	case t.Arg("go") != nil:
		return fmt.Sprintf("_%sTimeout%d()", mc.field, i)
	case t.Arg("every") != nil:
		return fmt.Sprintf("_%sEvery%d()", mc.field, i)
	}
	return g.src(t.Arg("run").Value)
}

// guardStmts are the statements of a @when guard at the start of a command:
// if !_whenK(…) → _wrongK(); return.
func (g *genText) guardStmts(c *ast.CommandDecl, k int) []ast.Stmt {
	type cond struct {
		mc     *machine
		states []string
	}
	var conds []cond
	add := func(mc *machine, x ast.Expr) {
		var ids []*ast.Ident
		switch x := x.(type) {
		case *ast.Ident:
			ids = []*ast.Ident{x}
		case *ast.BracketExpr:
			for _, e := range x.Elems {
				if id, ok := e.(*ast.Ident); ok {
					ids = append(ids, id)
				}
			}
		}
		var states []string
		for _, id := range ids {
			states = append(states, g.expand(mc, id)...)
		}
		// The states listed for one machine are alternatives:
		// @when(booked, assigned) is @when(status: [booked, assigned]).
		for i := range conds {
			if conds[i].mc == mc {
				conds[i].states = append(conds[i].states, states...)
				return
			}
		}
		conds = append(conds, cond{mc, states})
	}
	if c.When.Args != nil {
		for _, a := range c.When.Args.Args {
			if a.Name == nil {
				// @when(confirmed): the machine of the state.
				var first *ast.Ident
				switch x := a.Value.(type) {
				case *ast.Ident:
					first = x
				case *ast.BracketExpr:
					if len(x.Elems) > 0 {
						first, _ = x.Elems[0].(*ast.Ident)
					}
				}
				if first == nil {
					continue
				}
				if mc := g.byState(first.Name); mc != nil {
					add(mc, a.Value)
				} else {
					g.bag.Add(diag.E1274, source.Range{Start: a.Pos(), End: a.End()}, "no machine has state "+first.Name)
				}
				continue
			}
			found := false
			for _, mc := range g.machines() {
				if mc.field == a.Name.Name {
					add(mc, a.Value)
					found = true
				}
			}
			if !found {
				g.bag.Add(diag.E1274, source.Range{Start: a.Pos(), End: a.End()}, a.Name.Name+" is not a machine of this type")
			}
		}
	}
	if len(conds) == 0 {
		return nil
	}
	var params, args, tests []string
	if g.whenOf == nil {
		g.whenOf = map[string][]model.Guard{}
	}
	for i, cd := range conds {
		g.whenOf[cd.mc.field] = append(g.whenOf[cd.mc.field], model.Guard{Command: c.Name.Name, States: cd.states})
		params = append(params, fmt.Sprintf("v%d %s", i, cd.mc.enum))
		args = append(args, fmt.Sprintf("v%d: %s", i, cd.mc.field))
		tests = append(tests, fmt.Sprintf("v%d in [%s]", i, cd.mc.qs(cd.states)))
	}
	rule := fmt.Sprintf("_when%d", k)
	wrong := fmt.Sprintf("_wrong%d", k)
	var w strings.Builder
	fmt.Fprintf(&w, "  rule %s(%s) bool\n    return %s\n", rule, strings.Join(params, ", "), strings.Join(tests, " && "))
	fmt.Fprintf(&w, "  command %s()\n", wrong)
	for i, cd := range conds {
		fmt.Fprintf(&w, "    if %s !in [%s]\n      wrongState(machine: %q, current: string(%s))\n", cd.mc.field, cd.mc.qs(cd.states), cd.mc.field, cd.mc.field)
		_ = i
	}
	g.guards = append(g.guards, w.String())
	at := c.When.Pos()
	call := func(name string, a []string) *ast.CallExpr {
		l := &ast.ArgList{Lparen: at, Rparen: at}
		for _, s := range a {
			n, v, _ := strings.Cut(s, ": ")
			l.Args = append(l.Args, &ast.Arg{Name: &ast.Ident{NamePos: at, Name: n}, Colon: at, Value: &ast.Ident{NamePos: at, Name: v}})
		}
		return &ast.CallExpr{Fun: &ast.Ident{NamePos: at, Name: name}, Args: l}
	}
	return []ast.Stmt{&ast.IfStmt{
		If:   at,
		Cond: &ast.UnaryExpr{OpPos: at, Op: token.NOT, X: call(rule, args)},
		Body: &ast.Block{Start: at, EndPos: at, List: []ast.Stmt{
			&ast.ExprStmt{X: call(wrong, nil)},
			&ast.ReturnStmt{Return: at},
		}},
	}}
}

func (g *genText) machines() []*machine { return g.all }

// q is a state as the generated code writes it: qualified by its enum, so
// a field of the same name does not hide it (E0105).
func (mc *machine) q(state string) string { return mc.enum + "." + state }

// qs is states as the generated code writes them, comma-separated.
func (mc *machine) qs(states []string) string {
	out := make([]string, len(states))
	for i, s := range states {
		out[i] = mc.q(s)
	}
	return strings.Join(out, ", ")
}

func (g *genText) guardText() string {
	return "# Generated from the @when guards of " + g.e.Name.Name + " (plan 0031).\n" + g.head() + "\n" + strings.Join(g.guards, "")
}

func prefixed(sep string, list []string) string {
	if len(list) == 0 {
		return ""
	}
	return sep + strings.Join(list, ", ")
}

func uniq(list []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, s := range list {
		if !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	sort.Strings(out)
	return out
}

func upper(s string) string {
	if s == "" {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}

var _ = strconv.Itoa

func isOptional(f *ast.FieldDecl) bool {
	_, ok := f.Type.(*ast.OptionalType)
	return ok
}

// ownCallsOnly is the private commands of e that only e's own commands
// call, by name (check(…)): a timer or a fan-out of e (schedule(run: …),
// timeout(run: …), fanout(run: …)) and a call by an identifier ([x].check)
// anywhere in the program — another entity, an ACL, a fake — call them
// from outside. Their callers check the machines at their own end.
func (p *Program) ownCallsOnly(e *ast.EntityDecl) map[string]bool {
	private := map[string]bool{}
	for _, m := range e.Members {
		if c, ok := m.(*ast.CommandDecl); ok && c.Name.Name != "" && c.Name.Name[0] >= 'a' && c.Name.Name[0] <= 'z' {
			private[c.Name.Name] = false
		}
	}
	if len(private) == 0 {
		return nil
	}
	outside := map[string]bool{}
	// runs marks the commands a run: argument names.
	runs := func(args *ast.ArgList) {
		if args == nil {
			return
		}
		for _, a := range args.Args {
			if a.Name != nil && a.Name.Name == "run" {
				if x, ok := a.Value.(*ast.CallExpr); ok {
					if id, ok := x.Fun.(*ast.Ident); ok {
						outside[id.Name] = true
					}
				}
			}
		}
	}
	for _, d := range p.Decls {
		mine := d == ast.Decl(e)
		ast.Inspect(d, func(n ast.Node) bool {
			switch x := n.(type) {
			case *ast.TimeoutDecl:
				if mine {
					runs(&ast.ArgList{Args: x.Args})
				}
			case *ast.CallExpr:
				switch f := x.Fun.(type) {
				case *ast.SelectorExpr:
					outside[f.Sel.Name] = true
				case *ast.Ident:
					if mine && (f.Name == "schedule" || f.Name == "fanout") {
						runs(x.Args)
					} else if mine {
						if _, ok := private[f.Name]; ok {
							private[f.Name] = true
						}
					}
				}
			}
			return true
		})
	}
	out := map[string]bool{}
	for name, called := range private {
		if called && !outside[name] {
			out[name] = true
		}
	}
	return out
}
