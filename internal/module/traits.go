package module

import (
	"bytes"
	"regexp"
	"strconv"
	"strings"

	"github.com/tycheg/reasonr-compiler/internal/ast"
	"github.com/tycheg/reasonr-compiler/internal/diag"
	"github.com/tycheg/reasonr-compiler/internal/source"
)

// expandTraits includes the traits of aggregates and actors into them and
// removes the traits from Decls (plan 0030). A trait's members are its
// source text with Self and the type parameters substituted, parsed again
// for each including type, so the type checker sees ordinary members.
func (p *Program) expandTraits(bag *diag.Bag) {
	traits := map[string]*ast.TraitDecl{}
	decls := p.Decls[:0]
	// The project's traits (traits/) first: every bounded context sees them.
	for _, d := range p.Decls {
		if t, ok := d.(*ast.TraitDecl); ok && p.projectTrait(t) {
			key := projectKey(t.Name.Name)
			if prev := traits[key]; prev != nil {
				bag.Add(diag.E0101, rangeOf(t.Name), t.Name.Name, "a trait name is unique in the project's traits").
					Note(rangeOf(prev.Name), "declared here")
				continue
			}
			traits[key] = t
		}
	}
	for _, d := range p.Decls {
		t, ok := d.(*ast.TraitDecl)
		if !ok {
			decls = append(decls, d)
			continue
		}
		if p.projectTrait(t) {
			continue
		}
		key := p.key(t, t.Name.Name)
		prev := traits[key]
		if prev == nil {
			prev = traits[projectKey(t.Name.Name)]
		}
		if prev != nil {
			bag.Add(diag.E0101, rangeOf(t.Name), t.Name.Name, "a trait name is unique in its bounded context and the project's traits").
				Note(rangeOf(prev.Name), "declared here")
			continue
		}
		traits[key] = t
	}
	p.Decls = decls
	p.addStdTraits(traits, bag)
	p.traits = traits
	for i, d := range p.Decls {
		if e, ok := d.(*ast.EntityDecl); ok && e.Traits != nil {
			if x := p.includeTraits(e, traits, bag); x != nil {
				p.Decls[i] = x
			}
		}
	}
}

// includeTraits returns a copy of e with the members of its traits first.
func (p *Program) includeTraits(e *ast.EntityDecl, traits map[string]*ast.TraitDecl, bag *diag.Bag) *ast.EntityDecl {
	var b traitBuilder
	kw := "aggregate"
	if e.IsActor {
		kw = "actor"
	}
	b.write(kw+" "+e.Name.Name+"\n", nil, 0)
	ok := true
	for _, t := range e.Traits.List {
		if !p.traitText(&b, e, t, map[string]string{"Self": e.Name.Name}, traits, nil, bag) {
			ok = false
		}
	}
	if !ok {
		return nil
	}
	name := "traits"
	file := p.FileAt(e.Pos())
	if file != nil {
		name = file.Rel
	}
	gf, diags := p.Generate(name+"#"+e.Name.Name+" traits.rr", []byte(b.String()))
	if gf == nil {
		return nil
	}
	if p.traitLines == nil {
		p.traitLines = map[string][]source.Pos{}
	}
	p.traitLines[name+"#"+e.Name.Name+" traits.rr"] = b.lines
	if diag.HasErrors(diags) {
		bag.Append(diags...)
		return nil
	}
	g := *gf
	if file != nil {
		g.Context, g.Dep = file.Context, file.Dep
	}
	p.Files = append(p.Files, &g)
	var included []ast.Member
	if len(g.AST.Decls) == 1 {
		if gd, ok := g.AST.Decls[0].(*ast.EntityDecl); ok {
			included = gd.Members
		}
	}
	own := map[string]ast.Member{}
	for _, m := range e.Members {
		if n := memberName(m); n != "" {
			own[n] = m
		}
	}
	out := *e
	out.Members = nil
	seen := map[string]bool{}
	for _, m := range included {
		n := memberName(m)
		if o, clash := own[n]; clash && n != "" {
			_, r1 := m.(*ast.RuleDecl)
			_, r2 := o.(*ast.RuleDecl)
			if r1 && r2 {
				continue // the type overrides the trait's rule
			}
			bag.Add(diag.E1261, rangeOf(memberIdent(o)), "\""+n+"\" is declared by a trait of "+e.Name.Name+" too: rename it or leave it to the trait")
			continue
		}
		if seen[n] && n != "" {
			bag.Add(diag.E1261, rangeOf(e.Traits), "two traits of "+e.Name.Name+" declare \""+n+"\"")
			continue
		}
		seen[n] = true
		out.Members = append(out.Members, m)
	}
	out.Members = append(out.Members, e.Members...)
	return &out
}

// traitText appends the members of trait ref (its own traits first) with
// the substitutions; stack catches cycles.
func (p *Program) traitText(b *traitBuilder, at ast.Node, ref ast.TypeExpr, subst map[string]string,
	traits map[string]*ast.TraitDecl, stack []string, bag *diag.Bag) bool {
	name := traitName(ref)
	var args []ast.TypeExpr
	if g, ok := ref.(*ast.GenericType); ok {
		args = g.Args
	}
	if name == nil {
		bag.Add(diag.E1261, rangeOf(ref), "a trait is named by its name, with type arguments if it has parameters: Catalog<Row>")
		return false
	}
	t := lookupTrait(traits, p.key(at, name.Name), name.Name)
	if t == nil {
		bag.Add(diag.E1261, rangeOf(name), "unknown trait "+name.Name)
		return false
	}
	for _, s := range stack {
		if s == name.Name {
			bag.Add(diag.E1261, rangeOf(name), "trait "+name.Name+" includes itself: "+strings.Join(append(stack, name.Name), " → "))
			return false
		}
	}
	if len(args) != len(t.Params) {
		bag.Add(diag.E1261, rangeOf(ref), "trait "+name.Name+" takes "+plural(len(t.Params), "type argument")+", given "+plural(len(args), ""))
		return false
	}
	inner := map[string]string{"Self": subst["Self"]}
	for i, prm := range t.Params {
		inner[prm.Name] = substitute(ast.TypeString(args[i]), subst)
	}
	stack = append(stack, name.Name)
	if t.Traits != nil {
		for _, r := range t.Traits.List {
			if !p.traitText(b, at, r, inner, traits, stack, bag) {
				return false
			}
		}
	}
	src, f, start := p.traitBody(t)
	text := substitute(src, inner)
	if !strings.HasSuffix(text, "\n") {
		text += "\n"
	}
	b.write(text, f, start)
	return true
}

// traitBody is the source text of a trait's members: the lines after its
// header, the file and the offset they start at.
func (p *Program) traitBody(t *ast.TraitDecl) (string, *source.File, int) {
	if p.mod == nil || p.mod.fset == nil || len(t.Members) == 0 {
		return "", nil, 0
	}
	f := p.mod.fset.File(t.Pos())
	if f == nil {
		return "", nil, 0
	}
	src := f.Source()
	start := f.Offset(t.Pos())
	if i := bytes.IndexByte(src[start:], '\n'); i >= 0 {
		start += i + 1
	}
	end := f.Offset(t.End())
	if end < start || end > len(src) {
		return "", nil, 0
	}
	return string(src[start:end]), f, start
}

// traitBuilder is the text of a type's copy of its traits' members and the
// trait source line each of its lines comes from.
type traitBuilder struct {
	strings.Builder
	lines []source.Pos // by line of the copy; NoPos for the header
}

// write appends text that starts at offset start of trait file f (nil: no source).
func (b *traitBuilder) write(text string, f *source.File, start int) {
	b.WriteString(text)
	off := start
	for range strings.Count(text, "\n") {
		pos := source.NoPos
		if f != nil && off < f.Size() {
			pos = f.Pos(off)
			if i := bytes.IndexByte(f.Source()[off:], '\n'); i >= 0 {
				off += i + 1
			} else {
				off = f.Size()
			}
		}
		b.lines = append(b.lines, pos)
	}
}

// Trait returns the trait named name in the bounded context of node at; nil if there is none.
func (p *Program) Trait(at ast.Node, name string) *ast.TraitDecl {
	return lookupTrait(p.traits, p.key(at, name), name)
}

// lookupTrait finds a trait by name: a standard one (std.Role), one of the
// bounded context (key), or one of the project's traits/.
func lookupTrait(traits map[string]*ast.TraitDecl, key, name string) *ast.TraitDecl {
	if strings.HasPrefix(name, stdPrefix) {
		return traits[name]
	}
	if t := traits[key]; t != nil {
		return t
	}
	return traits[projectKey(name)]
}

// projectKey is the key of a trait of the project's traits/ part.
func projectKey(name string) string { return "\x00traits\x00" + name }

// projectTrait reports whether a trait is declared in the project's traits/.
func (p *Program) projectTrait(t *ast.TraitDecl) bool {
	f := p.FileAt(t.Pos())
	return f != nil && f.Traits
}

// TraitOrigin returns where a name in a type's copy of its traits' members
// comes from: the same name on the trait's source line, or the start of the
// line when type arguments renamed it. Elsewhere it returns pos.
func (p *Program) TraitOrigin(pos source.Pos, name string) source.Pos {
	if p.mod == nil || p.mod.fset == nil {
		return pos
	}
	f := p.mod.fset.File(pos)
	if f == nil {
		return pos
	}
	lines := p.traitLines[f.Name()]
	if lines == nil {
		return pos
	}
	line := f.Line(pos)
	if line < 1 || line > len(lines) || !lines[line-1].IsValid() {
		return pos
	}
	origin := lines[line-1]
	tf := p.mod.fset.File(origin)
	// The how-many-th occurrence of the name on the line it is.
	k := len(wordsAt(f.LineText(line), name, f.Offset(pos)-f.Offset(f.LineStart(line))))
	at := wordsAt(tf.LineText(tf.Line(origin)), name, -1)
	if k < len(at) {
		return tf.Pos(tf.Offset(origin) + at[k])
	}
	return origin
}

// wordsAt returns the offsets of whole-word occurrences of name in line
// before offset before (all of them if before < 0).
func wordsAt(line, name string, before int) []int {
	var out []int
	for _, loc := range identRe.FindAllStringIndex(line, -1) {
		if before >= 0 && loc[0] >= before {
			break
		}
		if line[loc[0]:loc[1]] == name {
			out = append(out, loc[0])
		}
	}
	return out
}

var identRe = regexp.MustCompile(`[A-Za-z_][A-Za-z0-9_]*`)

// substitute replaces whole identifiers by subst outside strings and comments.
func substitute(src string, subst map[string]string) string {
	var out strings.Builder
	inString, inComment := false, false
	last := 0
	for _, loc := range identRe.FindAllStringIndex(src, -1) {
		// Track strings and comments between the previous identifier and this one.
		for i := last; i < loc[0]; i++ {
			switch c := src[i]; {
			case inComment:
				if c == '\n' {
					inComment = false
				}
			case inString:
				if c == '\\' {
					i++
				} else if c == '"' {
					inString = false
				}
			case c == '"':
				inString = true
			case c == '#':
				inComment = true
			}
		}
		out.WriteString(src[last:loc[0]])
		word := src[loc[0]:loc[1]]
		if r, ok := subst[word]; ok && !inString && !inComment && (loc[0] == 0 || src[loc[0]-1] != '.') {
			word = r
		}
		out.WriteString(word)
		last = loc[1]
	}
	out.WriteString(src[last:])
	return out.String()
}

func plural(n int, what string) string {
	s := strings.TrimSpace(strconv.Itoa(n) + " " + what)
	if n != 1 && what != "" {
		s += "s"
	}
	return s
}
