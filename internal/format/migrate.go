package format

import (
	"bytes"
	goscanner "go/scanner"
	gotoken "go/token"
	"strconv"
	"strings"

	"github.com/tycheg/reasonr-compiler/internal/diag"
	legacy "github.com/tycheg/reasonr-compiler/internal/legacy/parser"
	"github.com/tycheg/reasonr-compiler/internal/parser"
	"github.com/tycheg/reasonr-compiler/internal/source"
)

// Migrate rewrites a file from the syntax of v0.2 to the current one (plan
// 0025): the legacy parser builds the tree and the printer prints it in the
// current syntax. A file already in the current syntax is only formatted.
// If the file parses in neither, it returns the source unchanged and the
// diagnostics of the legacy parser.
func Migrate(fset *source.FileSet, name string, src []byte) ([]byte, []*diag.Diagnostic) {
	f := fset.AddFile(name, src)
	if file, diags := parser.Parse(f); !diag.HasErrors(diags) {
		return File(f, file), diags
	}
	old := fset.AddFile(name, src)
	file, diags := legacy.Parse(old)
	if diag.HasErrors(diags) {
		return src, diags
	}
	return File(old, file), diags
}

// MigrateMarkdown migrates the ```rr blocks of a Markdown file. A block
// that parses in neither syntax (an excerpt) stays as it is; skipped counts
// such blocks.
func MigrateMarkdown(src []byte) (out []byte, skipped int) {
	lines := strings.SplitAfter(string(src), "\n")
	var b strings.Builder
	for i := 0; i < len(lines); i++ {
		b.WriteString(lines[i])
		if strings.TrimSpace(lines[i]) != "```rr" {
			continue
		}
		indent := lines[i][:strings.Index(lines[i], "```")]
		var block []string
		j := i + 1
		for ; j < len(lines) && strings.TrimSpace(lines[j]) != "```"; j++ {
			block = append(block, strings.TrimPrefix(lines[j], indent))
		}
		code := []byte(strings.Join(block, ""))
		name := "block" + strconv.Itoa(i) + ".rr"
		if first := strings.TrimSpace(strings.SplitN(string(code), "\n", 2)[0]); strings.HasPrefix(first, "# ") && strings.HasSuffix(first, ".rr") {
			name = strings.TrimPrefix(first, "# ") // the block's file: a .perf.rr has its own checks
		}
		res, diags := Migrate(source.NewFileSet(), name, code)
		if diag.HasErrors(diags) {
			var ok bool
			if res, ok = migrateExcerpt(name, code); !ok {
				skipped++
				res = code
			}
		}
		if len(bytes.TrimSpace(code)) == 0 {
			res = code
		}
		for _, l := range strings.SplitAfter(string(res), "\n") {
			if l != "" {
				b.WriteString(indent + l)
			}
		}
		i = j - 1
	}
	return []byte(b.String()), skipped
}

// MigrateGo migrates the model sources in the raw string literals of a Go
// file (the tests of the compiler and the engine keep models in them). A
// literal is taken when the old parser parses it without errors and the
// result differs; others stay as they are. migrated counts the literals rewritten.
func MigrateGo(src []byte) (out []byte, migrated int) {
	var fs gotoken.FileSet
	file := fs.AddFile("x.go", -1, len(src))
	var s goscanner.Scanner
	s.Init(file, src, nil, 0)
	var b bytes.Buffer
	last := 0
	for {
		pos, tok, lit := s.Scan()
		if tok == gotoken.EOF {
			break
		}
		if tok != gotoken.STRING || !looksLikeModel(lit) {
			continue
		}
		off := file.Offset(pos)
		var repl string
		if strings.HasPrefix(lit, "`") {
			body := lit[1 : len(lit)-1]
			res, ok := migrateBlock(body)
			if !ok || res == body {
				continue
			}
			repl = "`" + res + "`"
		} else {
			// An interpreted string with \n: migrated whole and quoted again.
			body, err := strconv.Unquote(lit)
			if err != nil {
				continue
			}
			res, ok := migrateBlock(body)
			if !ok || res == body {
				continue
			}
			repl = strconv.Quote(res)
		}
		b.Write(src[last:off])
		b.WriteString(repl)
		last = off + len(lit)
		migrated++
	}
	b.Write(src[last:])
	return b.Bytes(), migrated
}

// looksLikeModel reports whether a literal is likely a model source.
func looksLikeModel(lit string) bool {
	if !strings.Contains(lit, "\n") && !strings.Contains(lit, `\n`) {
		return false
	}
	for _, w := range []string{"aggregate ", "actor ", "value ", "enum ", "command", "query", "screen ", "app(", "test \"", "primitive ", "external", "fake ", "acl ", "extend ", "projection ", "role ", "migration ", "texts ", "feature "} {
		if strings.Contains(lit, w) {
			return true
		}
	}
	return false
}

// migrateBlock migrates a source kept with a common indentation: the
// indentation is removed, the source migrated and the indentation put back.
// A leading and a trailing line break stay.
func migrateBlock(body string) (string, bool) {
	lead, set := "", false
	for _, l := range strings.Split(body, "\n") {
		if strings.TrimSpace(l) == "" {
			continue
		}
		ind := l[:len(l)-len(strings.TrimLeft(l, " "))]
		if !set || len(ind) < len(lead) {
			lead, set = ind, true
		}
	}
	var code strings.Builder
	for _, l := range strings.SplitAfter(body, "\n") {
		code.WriteString(strings.TrimPrefix(l, lead))
	}
	src := code.String()
	if strings.Contains(src, "\t") {
		return "", false
	}
	res, diags := Migrate(source.NewFileSet(), "x.rr", []byte(src))
	if diag.HasErrors(diags) {
		return "", false
	}
	out := string(res)
	if !strings.HasSuffix(src, "\n") {
		out = strings.TrimSuffix(out, "\n")
	}
	if strings.HasPrefix(src, "\n") && !strings.HasPrefix(out, "\n") {
		out = "\n" + out
	}
	if lead != "" {
		var b strings.Builder
		for _, l := range strings.SplitAfter(out, "\n") {
			if strings.TrimSpace(l) != "" {
				b.WriteString(lead)
			}
			b.WriteString(l)
		}
		out = b.String()
	}
	if strings.HasSuffix(body, "\n"+lead) && strings.HasSuffix(out, "\n") {
		out += lead[:0]
	}
	return out, true
}

// migrateExcerpt migrates an excerpt of a model (the members of an
// aggregate, or statements) by wrapping it into a declaration and
// unwrapping the result.
func migrateExcerpt(name string, code []byte) ([]byte, bool) {
	wrappers := []struct{ head, ind string }{
		{"aggregate Excerpt\n", "  "},
		{"aggregate Excerpt\n  command Excerpt()\n", "    "},
		{"screen Excerpt\n", "  "},
	}
	for _, w := range wrappers {
		var b strings.Builder
		b.WriteString(w.head)
		for _, l := range strings.SplitAfter(string(code), "\n") {
			if strings.TrimSpace(l) != "" {
				b.WriteString(w.ind)
			}
			b.WriteString(l)
		}
		res, diags := Migrate(source.NewFileSet(), name, []byte(b.String()))
		if diag.HasErrors(diags) {
			continue
		}
		out := strings.TrimPrefix(string(res), w.head)
		if !strings.HasPrefix(string(res), w.head) {
			continue
		}
		var u strings.Builder
		for _, l := range strings.SplitAfter(out, "\n") {
			u.WriteString(strings.TrimPrefix(l, w.ind))
		}
		return []byte(u.String()), true
	}
	return nil, false
}
