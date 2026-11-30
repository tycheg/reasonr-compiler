package module

import (
	"github.com/tycheg/reasonr-compiler/internal/ast"
	"github.com/tycheg/reasonr-compiler/internal/diag"
)

// TypeMarks are the semantic annotations of aggregates and actors (plan
// 0026): @recent — queried mostly by the newest records; @append — written
// once, rarely changed; @large — grows without bound.
var TypeMarks = map[string]bool{"recent": true, "append": true, "large": true}

// IndexMarks are the semantic annotations of indexes: @recent.
var IndexMarks = map[string]bool{"recent": true}

// checkMarks reviews the semantic annotations of types and indexes: an
// unknown one is a warning, since it changes no behavior and a model stays
// valid on any engine; the standard ones take no arguments.
func (p *Program) checkMarks(bag *diag.Bag) {
	check := func(list []*ast.Annotation, known map[string]bool, what string) {
		for _, a := range list {
			switch {
			case !known[a.Name.Name]:
				bag.Add(diag.W1290, rangeOf(a), a.Name.Name, what)
			case a.Args != nil:
				bag.Add(diag.E1290, rangeOf(a), a.Name.Name)
			}
		}
	}
	for _, d := range p.Decls {
		e, ok := d.(*ast.EntityDecl)
		if !ok {
			continue
		}
		check(e.Marks, TypeMarks, "a type")
		for _, m := range e.Members {
			if ix, ok := m.(*ast.IndexDecl); ok {
				check(ix.Marks, IndexMarks, "an index")
			}
		}
	}
}
