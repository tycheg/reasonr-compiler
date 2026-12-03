package lsp

import (
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/tycheg/reasonr-compiler/internal/ast"
	"github.com/tycheg/reasonr-compiler/internal/parser"
	"github.com/tycheg/reasonr-compiler/internal/source"
)

// workspace/symbol (Cmd+T in VS Code): the declarations of every *.rr file
// under the workspace folders by name — types, their fields, commands,
// queries, events and errors, systems, roles, screens, apps and primitives.
// A file is parsed, not checked: a symbol is found even in a module with
// errors or one no open document belongs to. Open documents count with
// their unsaved text.

// LSP symbol kinds (SymbolKind).
const (
	symModule    = 2
	symNamespace = 3
	symClass     = 5
	symMethod    = 6
	symProperty  = 7
	symField     = 8
	symEnum      = 10
	symInterface = 11
	symFunction  = 12
	symConstant  = 14
	symKey       = 20
	symEnumValue = 22
	symStruct    = 23
	symEvent     = 24
)

// maxSymbols bounds an answer: the editor asks again as the query grows.
const maxSymbols = 500

// symbolsFresh is how long the list of files stays: a new file is found
// at the next query after it.
const symbolsFresh = 3 * time.Second

type workspaceSymbolParams struct {
	Query string `json:"query"`
}

// SymbolInformation is a declaration found by name.
type SymbolInformation struct {
	Name          string   `json:"name"`
	Kind          int      `json:"kind"`
	Location      Location `json:"location"`
	ContainerName string   `json:"containerName,omitempty"`
}

// symbolIndex keeps the parsed files: a file is parsed again when it changes.
type symbolIndex struct {
	listed time.Time
	paths  []string
	files  map[string]*fileSymbols
}

type fileSymbols struct {
	mod     time.Time
	size    int64
	version int // of an open document; -1 for a file read from disk
	list    []SymbolInformation
}

func (s *server) workspaceSymbol(params json.RawMessage) (any, *rpcError) {
	var p workspaceSymbolParams
	if err := decode(params, &p); err != nil {
		return nil, err
	}
	if s.symbols == nil {
		s.symbols = &symbolIndex{files: map[string]*fileSymbols{}}
	}
	idx := s.symbols
	if time.Since(idx.listed) > symbolsFresh {
		idx.paths = s.rrFiles()
		idx.listed = time.Now()
	}
	out := []SymbolInformation{}
	for _, path := range idx.paths {
		for _, sym := range s.fileSymbols(path) {
			if matchSymbol(p.Query, sym.Name) {
				out = append(out, sym)
			}
		}
	}
	q := strings.ToLower(p.Query)
	sort.SliceStable(out, func(i, j int) bool {
		a, b := strings.HasPrefix(strings.ToLower(out[i].Name), q), strings.HasPrefix(strings.ToLower(out[j].Name), q)
		if a != b {
			return a
		}
		return len(out[i].Name) < len(out[j].Name)
	})
	if len(out) > maxSymbols {
		out = out[:maxSymbols]
	}
	return out, nil
}

// rrFiles lists the *.rr files under the workspace folders, and of the
// modules of open documents. Hidden directories, node_modules and testdata
// are skipped.
func (s *server) rrFiles() []string {
	roots := append([]string(nil), s.roots...)
	for dir := range s.ws.modules {
		roots = append(roots, dir)
	}
	seen := map[string]bool{}
	var out []string
	for _, root := range roots {
		_ = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return nil
			}
			name := d.Name()
			if d.IsDir() {
				if path != root && (strings.HasPrefix(name, ".") || name == "node_modules" || name == "testdata") {
					return filepath.SkipDir
				}
				return nil
			}
			if strings.HasSuffix(name, ".rr") && !seen[path] {
				seen[path] = true
				out = append(out, path)
			}
			return nil
		})
	}
	for path := range s.ws.docs {
		if strings.HasSuffix(path, ".rr") && !seen[path] {
			seen[path] = true
			out = append(out, path)
		}
	}
	sort.Strings(out)
	return out
}

// fileSymbols are a file's declarations, parsed once per change.
func (s *server) fileSymbols(path string) []SymbolInformation {
	idx := s.symbols
	old := idx.files[path]
	if d := s.ws.docs[path]; d != nil {
		if old != nil && old.version == d.version {
			return old.list
		}
		idx.files[path] = &fileSymbols{version: d.version, list: declared(path, d.text)}
		return idx.files[path].list
	}
	st, err := os.Stat(path)
	if err != nil {
		delete(idx.files, path)
		return nil
	}
	if old != nil && old.version < 0 && old.mod.Equal(st.ModTime()) && old.size == st.Size() {
		return old.list
	}
	src, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	idx.files[path] = &fileSymbols{mod: st.ModTime(), size: st.Size(), version: -1, list: declared(path, src)}
	return idx.files[path].list
}

// declared parses a file and lists its declarations.
func declared(path string, src []byte) []SymbolInformation {
	fset := source.NewFileSet()
	f, _ := parser.ParseFile(fset, filepath.ToSlash(path), src)
	place := contextOf(path)
	var out []SymbolInformation
	add := func(id *ast.Ident, kind int, container string) {
		if id == nil || id.Name == "" {
			return
		}
		if loc, ok := location(fset, id); ok {
			out = append(out, SymbolInformation{Name: id.Name, Kind: kind, Location: loc, ContainerName: container})
		}
	}
	in := func(name string) string {
		if place == "" {
			return name
		}
		return place + "." + name
	}
	for _, d := range f.Decls {
		var owner string
		var members []ast.Member
		switch d := d.(type) {
		case *ast.EntityDecl:
			if d.Name == nil {
				continue
			}
			owner = d.Name.Name
			if d.Owner != nil {
				owner = d.Owner.Name + "." + owner
			}
			add(d.Name, symClass, place)
			members = d.Members
		case *ast.ValueDecl:
			add(d.Name, symStruct, place)
			owner, members = nameOf(d.Name), d.Members
		case *ast.ProjectionDecl:
			add(d.Name, symClass, place)
			owner, members = nameOf(d.Name), d.Members
		case *ast.EnumDecl:
			add(d.Name, symEnum, place)
			for _, v := range d.Values {
				add(v.Name, symEnumValue, in(nameOf(d.Name)))
			}
		case *ast.TraitDecl:
			add(d.Name, symInterface, place)
			owner, members = nameOf(d.Name), d.Members
		case *ast.ExternalDecl:
			add(d.Name, symInterface, place)
			owner, members = nameOf(d.Name), d.Members
		case *ast.ExtendDecl:
			owner, members = nameOf(d.Name), d.Members
		case *ast.NativeDecl:
			add(d.Name, symModule, place)
			owner, members = nameOf(d.Name), d.Members
		case *ast.ACLDecl:
			owner, members = "acl "+nameOf(d.Source), d.Members
		case *ast.RoleDecl:
			add(d.Name, symKey, place)
		case *ast.ScopeDecl:
			add(d.Name, symFunction, place)
		case *ast.PermissionsDecl:
			add(d.Name, symConstant, place)
		case *ast.ScreenDecl:
			add(d.Name, symNamespace, place)
		case *ast.AppDecl:
			add(d.Name, symModule, place)
		case *ast.PrimitiveDecl:
			add(d.Name, symFunction, place)
		}
		if owner == "" {
			continue
		}
		// Members, also those inside a state machine's groups.
		for _, m := range members {
			ast.Inspect(m, func(n ast.Node) bool {
				switch n := n.(type) {
				case *ast.FieldDecl:
					add(n.Name, symField, in(owner))
				case *ast.IndexDecl:
					add(n.Name, symProperty, in(owner))
				case *ast.CommandDecl:
					add(n.Name, symMethod, in(owner))
				case *ast.QueryDecl:
					add(n.Name, symFunction, in(owner))
				case *ast.RequestDecl:
					add(n.Name, symFunction, in(owner))
				case *ast.MethodDecl:
					add(n.Name, symMethod, in(owner))
				case *ast.EventDecl:
					add(n.Name, symEvent, in(owner))
				case *ast.NotificationDecl:
					add(n.Name, symEvent, in(owner))
				case *ast.ErrorDecl:
					add(n.Name, symConstant, in(owner))
				case *ast.Block:
					return false // bodies declare nothing
				}
				return true
			})
		}
	}
	return out
}

func nameOf(id *ast.Ident) string {
	if id == nil {
		return ""
	}
	return id.Name
}

// contextOf is the project part of a file: the bounded context of
// contexts/<Context>/, the app of apps/<App>/; "" elsewhere.
func contextOf(path string) string {
	parts := strings.Split(filepath.ToSlash(path), "/")
	for i := len(parts) - 3; i >= 0; i-- {
		if parts[i] == "contexts" || parts[i] == "apps" {
			return parts[i+1]
		}
	}
	return ""
}

// matchSymbol reports whether the query's characters come in the name in
// order, ignoring case: "RateRo" and "rrow" find RateRow.
func matchSymbol(query, name string) bool {
	q, n := []rune(strings.ToLower(query)), []rune(strings.ToLower(name))
	i := 0
	for _, r := range n {
		if i < len(q) && r == q[i] {
			i++
		}
	}
	return i == len(q)
}
