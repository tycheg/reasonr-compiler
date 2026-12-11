package check

import (
	"strings"

	"github.com/tycheg/reasonr-compiler/internal/ast"
	"github.com/tycheg/reasonr-compiler/internal/diag"
	"github.com/tycheg/reasonr-compiler/internal/source"
	"github.com/tycheg/reasonr-compiler/internal/types"
)

// Agents checks the descriptions for agents (RFC §31.3.2, plan 0040):
// @mcp("…") or @mcp(hidden) stands only on a public command or query an
// agent can call, and on its parameters; a type whose callable methods
// have no @mcp gets one warning, whose fix copies each one's ## text.
var Agents = &Analyzer{
	Name:  "agents",
	Doc:   "@mcp only on public commands, queries and their parameters; public methods without @mcp are a warning",
	Codes: []diag.Code{"E0023", "W1011"},
	Run:   runAgents,
}

func runAgents(pass *Pass) any {
	tools := map[ast.Node]bool{} // the commands and queries an agent can call
	systems := map[string]bool{} // the roles external systems answer with
	for _, d := range pass.Info.DeclList {
		if d.Kind == types.ExternalDecl && d.Role != "" {
			systems[d.Role] = true
		}
	}
	for _, d := range pass.Info.DeclList {
		var missing []*types.Method
		for _, m := range d.Methods {
			if !agentTool(pass, d, m) {
				continue
			}
			tools[m.Node] = true
			if mcpOf(m.Node) == nil && !forSystems(m.Node, systems) && own(pass, m.Node) {
				missing = append(missing, m)
			}
		}
		if len(missing) > 0 {
			reportNoMCP(pass, d, missing)
		}
	}
	misplaced := func(m *ast.MCP) {
		if m != nil {
			pass.Report(diag.E0023, rangeOf(m), "mcp")
		}
	}
	for _, d := range pass.Program.Decls {
		ast.Inspect(d, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.CommandDecl:
				if !tools[n] {
					misplaced(n.MCP)
					params(n.Params, misplaced)
				}
				return false
			case *ast.QueryDecl:
				if !tools[n] {
					misplaced(n.MCP)
					params(n.Params, misplaced)
				}
				return false
			case *ast.Param:
				misplaced(n.MCP)
			}
			return true
		})
	}
	return nil
}

// agentTool reports whether a method is a tool of the model's MCP: a public
// command, or a public query with a result, of a model type, written by the
// model rather than generated.
func agentTool(pass *Pass, d *types.Decl, m *types.Method) bool {
	if d.Kind == types.ExternalDecl || !m.Public() || pass.Program.FromFake(m.Node) {
		return false
	}
	if q, ok := m.Node.(*ast.QueryDecl); ok && (q.ScopeActor != nil || m.Result == nil || isVoid(m.Result)) {
		return false
	}
	if generated, _ := pass.Program.MemberOrigin(m.Node); generated {
		return false
	}
	_, isCmd := m.Node.(*ast.CommandDecl)
	_, isQuery := m.Node.(*ast.QueryDecl)
	return isCmd || isQuery
}

// own reports whether a member is this program's to describe: a
// dependency's methods are its authors', the base model's are checked once,
// without an extension, and a trait's copy is described in the trait.
func own(pass *Pass, n ast.Member) bool {
	if _, trait := pass.Program.MemberOrigin(n); trait != "" {
		return false
	}
	f := pass.Program.FileAt(n.Pos())
	return f != nil && f.Dep == "" && (pass.Program.Extension == "" || strings.HasPrefix(f.Rel, "extensions/"))
}

// forSystems reports whether only external systems may call a method: its
// access names only their roles, so no agent acting for a person calls it.
func forSystems(n ast.Member, systems map[string]bool) bool {
	var access *ast.AccessList
	switch n := n.(type) {
	case *ast.CommandDecl:
		access = n.Access
	case *ast.QueryDecl:
		access = n.Access
	}
	if access == nil || len(access.Names) == 0 {
		return false
	}
	for _, name := range access.Names {
		if !systems[name.Name] {
			return false
		}
	}
	return true
}

func mcpOf(n ast.Member) *ast.MCP {
	switch n := n.(type) {
	case *ast.CommandDecl:
		return n.MCP
	case *ast.QueryDecl:
		return n.MCP
	}
	return nil
}

func params(l *ast.ParamList, f func(*ast.MCP)) {
	if l == nil {
		return
	}
	for _, p := range l.List {
		f(p.MCP)
	}
}

// reportNoMCP reports W1011 once for a type, at its first method without
// @mcp; the fix gives each method with ## documentation @mcp of its text.
func reportNoMCP(pass *Pass, d *types.Decl, missing []*types.Method) {
	names := make([]string, len(missing))
	var edits []diag.Edit
	for i, m := range missing {
		names[i] = m.Name
		doc, kw := docOf(m.Node)
		if doc == "" {
			continue
		}
		f := pass.File(kw)
		if f == nil {
			continue
		}
		indent := strings.Repeat(" ", f.Position(kw).Column-1)
		edits = append(edits, diag.Edit{Range: source.Range{Start: kw, End: kw}, NewText: "@mcp(" + quote(doc) + ")\n" + indent})
	}
	r := pass.Report(diag.W1011, rangeOf(memberIdent(missing[0])), d.Name, strings.Join(names, ", "))
	if len(edits) > 0 {
		r.Fix(diag.Message{Format: "describe them for agents with the text of ##"}, edits...)
	}
}

// docOf returns the ## text of a command or query as one line, and the
// position of its keyword, where @mcp goes.
func docOf(n ast.Member) (string, source.Pos) {
	var doc *ast.CommentGroup
	var kw source.Pos
	switch n := n.(type) {
	case *ast.CommandDecl:
		doc, kw = n.Doc, n.Command
	case *ast.QueryDecl:
		doc, kw = n.Doc, n.Query
	}
	return strings.Join(strings.Fields(doc.Text()), " "), kw
}

// quote writes a text as a string literal of the language: with no
// interpolation, so braces are doubled.
func quote(s string) string {
	r := strings.NewReplacer(`\`, `\\`, `"`, `\"`, "{", "{{", "}", "}}")
	return `"` + r.Replace(s) + `"`
}

func isVoid(t types.Type) bool {
	_, ok := t.(*types.Void)
	return ok
}
