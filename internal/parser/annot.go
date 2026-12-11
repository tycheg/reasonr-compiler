package parser

import (
	"github.com/tycheg/reasonr-compiler/internal/ast"
	"github.com/tycheg/reasonr-compiler/internal/diag"
	"github.com/tycheg/reasonr-compiler/internal/source"
	"github.com/tycheg/reasonr-compiler/internal/token"
)

// parseAnnotations reads the annotations in front of a declaration, a member
// or a parameter (plan 0025). A line of annotations of its own annotates the
// declaration on the next line.
func (p *parser) parseAnnotations() *annotations {
	a := &annotations{p: p}
	for p.at(token.AT) {
		ann := &ast.Annotation{At: p.tok.Pos}
		p.next()
		ann.Name = p.parseDottedName()
		switch {
		case p.at(token.LPAREN) && p.tok.Pos == ann.Name.End() && ann.Name.Name == "sorts":
			ann.Args = p.parseSortOptions(ann)
		case p.at(token.LPAREN) && p.tok.Pos == ann.Name.End():
			ann.Args = p.parseArgs()
		}
		a.list = append(a.list, ann)
		if !a.start.IsValid() {
			a.start = ann.At
		}
		if p.at(token.NEWLINE) {
			switch p.peek(1).Kind {
			case token.INDENT, token.DEDENT, token.EOF:
			default:
				p.next() // the annotated declaration is on the next line
			}
		}
	}
	return a
}

// parseSortOptions parses the parentheses of @sorts: name: [keys], … (plan 0026).
func (p *parser) parseSortOptions(ann *ast.Annotation) *ast.ArgList {
	l := &ast.ArgList{Lparen: p.tok.Pos}
	p.next()
	for p.at(token.IDENT) {
		o := &ast.SortOption{Name: p.parseIdent()}
		p.expect(token.COLON)
		o.Lbrack = p.expect(token.LBRACK)
		o.Keys = p.parseSortKeys()
		o.Rbrack = p.expectClose(token.RBRACK)
		ann.Sorts = append(ann.Sorts, o)
		if !p.at(token.COMMA) {
			break
		}
		p.next()
	}
	l.Rparen = p.expectClose(token.RPAREN)
	return l
}

// annotations are the annotations read and not yet applied to a node.
type annotations struct {
	p     *parser
	list  []*ast.Annotation
	start source.Pos // the first annotation read, or NoPos
}

// doc is the documentation of the annotated declaration: doc, read at
// the first annotation, or "##" at the end of the line where the
// declaration itself starts — the formatter puts the annotations on lines
// of their own.
func (a *annotations) doc(doc *ast.CommentGroup) *ast.CommentGroup {
	if doc != nil || !a.start.IsValid() {
		return doc
	}
	return a.p.lineDocs[a.p.file.Line(a.p.tok.Pos)]
}

// pos is the start of the annotations, or NoPos.
func (a *annotations) pos() source.Pos {
	if a == nil {
		return source.NoPos
	}
	return a.start
}

// take removes and returns the first annotation with the name, or nil.
func (a *annotations) take(name string) *ast.Annotation {
	if a == nil {
		return nil
	}
	for i, ann := range a.list {
		if ann.Name.Name == name {
			a.list = append(a.list[:i], a.list[i+1:]...)
			return ann
		}
	}
	return nil
}

// language are the annotations of the language: misplaced, they are
// E0023, never the semantic marks of a type or an index.
var language = map[string]bool{
	"auto": true, "cache": true, "configurable": true, "create": true, "default": true, "feature": true, "invariant": true, "language": true,
	"mcp": true, "personal": true, "platforms": true, "sensitive": true, "sorts": true, "text": true, "title": true, "unique": true, "was": true, "when": true,
}

// rest removes and returns the annotations no rule took that are not the
// language's: the marks of a type or an index (plan 0026), which the
// checker reviews. A misplaced language annotation stays for done.
func (a *annotations) rest() []*ast.Annotation {
	if a == nil {
		return nil
	}
	var out, keep []*ast.Annotation
	for _, ann := range a.list {
		if language[ann.Name.Name] {
			keep = append(keep, ann)
		} else {
			out = append(out, ann)
		}
	}
	a.list = keep
	return out
}

// done reports every annotation that no rule took: it is not allowed where it stands.
func (a *annotations) done() {
	if a == nil {
		return
	}
	for _, ann := range a.list {
		a.p.error(source.Range{Start: ann.Pos(), End: ann.End()}, diag.E0023, ann.Name.Name)
	}
	a.list = nil
}

// annArgs is the number of arguments of an annotation; @name without
// parentheses has none.
func annArgs(ann *ast.Annotation) int {
	if ann == nil || ann.Args == nil {
		return 0
	}
	return len(ann.Args.Args)
}

// arg returns the i-th argument of an annotation, or nil.
func annArg(ann *ast.Annotation, i int) ast.Expr {
	if ann == nil || ann.Args == nil || i >= len(ann.Args.Args) {
		return nil
	}
	return ann.Args.Args[i].Value
}

// annIdent returns the i-th argument of an annotation as a name; a missing or
// non-name argument is an error.
func (p *parser) annIdent(ann *ast.Annotation, i int) *ast.Ident {
	x := annArg(ann, i)
	if id, ok := x.(*ast.Ident); ok {
		return id
	}
	end := ann.End()
	p.error(source.Range{Start: ann.Pos(), End: end}, diag.E0012, wantName, "@"+ann.Name.Name)
	if x != nil {
		end = x.Pos() // in its place, before the next arguments
	}
	return &ast.Ident{NamePos: end}
}

// sensitiveOf takes @sensitive or @sensitive(subject) and turns it into the
// node; @personal, its name of v0.7, is taken too and marked Old (E0907).
func (p *parser) sensitiveOf(anns *annotations) *ast.Personal {
	ann, old := anns.take("sensitive"), false
	if ann == nil {
		ann, old = anns.take("personal"), true
	}
	if ann == nil {
		return nil
	}
	pers := &ast.Personal{PersonalPos: ann.Name.Pos(), Old: old}
	if x := annArg(ann, 0); x != nil {
		pers.Subject = exprPath(x)
		if pers.Subject == nil {
			p.error(source.Range{Start: x.Pos(), End: x.End()}, diag.E0012, wantName, describeExpr(x))
		}
		pers.Rparen = ann.Args.Rparen
	}
	return pers
}

// mcpOf takes @mcp("…") or @mcp(hidden); any other argument is E0012.
func (p *parser) mcpOf(anns *annotations) *ast.MCP {
	ann := anns.take("mcp")
	if ann == nil {
		return nil
	}
	m := &ast.MCP{At: ann.Pos(), Rparen: ann.End() - 1}
	if annArgs(ann) == 1 {
		switch x := annArg(ann, 0).(type) {
		case *ast.BasicLit:
			if x.Kind == token.STRING {
				m.Text = x
				return m
			}
		case *ast.Ident:
			if x.Name == "hidden" {
				m.Hidden = x
				return m
			}
		}
	}
	p.error(source.Range{Start: ann.Pos(), End: ann.End()}, diag.E0012, wantMCP, "@mcp")
	return nil
}

// exprPath turns a name or a chain of selectors into a path, or nil.
func exprPath(x ast.Expr) *ast.Path {
	switch x := x.(type) {
	case *ast.Ident:
		return &ast.Path{Elems: []*ast.Ident{x}}
	case *ast.SelectorExpr:
		if x.Safe {
			return nil
		}
		if base := exprPath(x.X); base != nil {
			base.Elems = append(base.Elems, x.Sel)
			return base
		}
	}
	return nil
}

func describeExpr(x ast.Expr) string { return "an expression" }

// oldSyntax reports a construct of v0.2 and skips the rest of the line.
func (p *parser) oldSyntax(what, instead string) {
	p.error(p.tokRange(), diag.E0022, what, instead)
	for !p.atLineEnd() {
		p.next()
	}
}
