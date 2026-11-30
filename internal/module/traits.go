package module

import (
	"bytes"
	"regexp"
	"strconv"
	"strings"

	"github.com/tycheg/reasonr-compiler/internal/ast"
	"github.com/tycheg/reasonr-compiler/internal/diag"
)

// expandTraits includes the traits of aggregates and actors into them and
// removes the traits from Decls (plan 0030). A trait's members are its
// source text with Self and the type parameters substituted, parsed again
// for each including type, so the type checker sees ordinary members.
func (p *Program) expandTraits(bag *diag.Bag) {
	traits := map[string]*ast.TraitDecl{}
	decls := p.Decls[:0]
	for _, d := range p.Decls {
		if t, ok := d.(*ast.TraitDecl); ok {
			key := p.key(t, t.Name.Name)
			if prev := traits[key]; prev != nil {
				bag.Add(diag.E0101, rangeOf(t.Name), t.Name.Name, "a trait name is unique in its bounded context").
					Note(rangeOf(prev.Name), "declared here")
				continue
			}
			traits[key] = t
			continue
		}
		decls = append(decls, d)
	}
	p.Decls = decls
	p.addStdTraits(traits, bag)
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
	var b strings.Builder
	kw := "aggregate"
	if e.IsActor {
		kw = "actor"
	}
	b.WriteString(kw + " " + e.Name.Name + "\n")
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
func (p *Program) traitText(b *strings.Builder, at ast.Node, ref ast.TypeExpr, subst map[string]string,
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
	t := traits[p.key(at, name.Name)]
	if strings.HasPrefix(name.Name, stdPrefix) {
		t = traits[name.Name]
	}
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
	src := p.traitBody(t)
	b.WriteString(substitute(src, inner))
	if !strings.HasSuffix(src, "\n") {
		b.WriteString("\n")
	}
	return true
}

// traitBody is the source text of a trait's members: the lines after its header.
func (p *Program) traitBody(t *ast.TraitDecl) string {
	if p.mod == nil || p.mod.fset == nil || len(t.Members) == 0 {
		return ""
	}
	f := p.mod.fset.File(t.Pos())
	if f == nil {
		return ""
	}
	src := f.Source()
	start := f.Offset(t.Pos())
	if i := bytes.IndexByte(src[start:], '\n'); i >= 0 {
		start += i + 1
	}
	end := f.Offset(t.End())
	if end < start || end > len(src) {
		return ""
	}
	return string(src[start:end])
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
