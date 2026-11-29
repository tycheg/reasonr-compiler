package main

import (
	"flag"
	"fmt"
	"io"
	"sort"
	"strings"

	"github.com/tycheg/reasonr-compiler/internal/ast"
)

// statesCmd is reasonr states [Type] [module]: the state machines of the
// model's types (plan 0031) as Mermaid state diagrams.
func statesCmd(args []string, stdout, stderr io.Writer) int {
	fl := flag.NewFlagSet("states", flag.ContinueOnError)
	fl.SetOutput(stderr)
	if err := fl.Parse(args); err != nil {
		return 2
	}
	only, rest := "", fl.Args()
	if len(rest) > 0 && !strings.ContainsAny(rest[0], "/.") || len(rest) > 1 {
		only, rest = rest[0], rest[1:]
	}
	path, ok := onePath(rest, "states", stderr)
	if !ok {
		return 2
	}
	m, code := loadModel(path, "", false, stderr)
	if m == nil {
		return code
	}
	found := false
	for _, f := range m.Program.Files {
		for _, d := range f.AST.Decls {
			e, ok := d.(*ast.EntityDecl)
			if !ok || only != "" && e.Name.Name != only {
				continue
			}
			for _, mem := range e.Members {
				md, ok := mem.(*ast.MachineDecl)
				if !ok || md.Map == nil {
					continue
				}
				found = true
				fmt.Fprintf(stdout, "%%%% %s.%s\nstateDiagram-v2\n", e.Name.Name, md.Field.Name)
				var finals []string
				keys := map[string]bool{}
				for _, en := range md.Map.Entries {
					key := identName(en.Key)
					keys[key] = true
					if b, ok := en.Value.(*ast.BracketExpr); ok {
						for _, x := range b.Elems {
							to := identName(x)
							fmt.Fprintf(stdout, "  %s --> %s\n", key, to)
							finals = append(finals, to)
						}
					}
				}
				sort.Strings(finals)
				seen := map[string]bool{}
				for _, s := range finals {
					if !keys[s] && !seen[s] {
						seen[s] = true
						fmt.Fprintf(stdout, "  %s --> [*]\n", s)
					}
				}
				fmt.Fprintln(stdout)
			}
		}
	}
	if !found {
		fmt.Fprintln(stderr, "reasonr: no state machines")
		return 1
	}
	return 0
}

func identName(x ast.Expr) string {
	if id, ok := x.(*ast.Ident); ok {
		return id.Name
	}
	return "?"
}
