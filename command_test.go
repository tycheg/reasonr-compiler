package reasonr_test

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"testing/fstest"

	reasonr "github.com/tycheg/reasonr-compiler"
	"github.com/tycheg/reasonr-compiler/internal/agentdocs"
	"github.com/tycheg/reasonr-compiler/internal/rfcblocks"
)

// The commands that need the public package (reasonr build -o) are tested
// through it: internal/cli is under it.

var examples = rfcblocks.Examples()

func TestBuild(t *testing.T) {
	var out, errOut bytes.Buffer
	taxi := filepath.Join(examples, "taxi")
	if code := reasonr.Command([]string{"build", "--extension", "acme", taxi}, &out, &errOut); code != 0 || !strings.Contains(out.String(), "IR sha256") {
		t.Fatalf("build: code %d\n%s%s", code, out.String(), errOut.String())
	}
	out.Reset()
	file := filepath.Join(t.TempDir(), "taxi.rrm")
	if code := reasonr.Command([]string{"build", "--dump-ir", "--test", "-o", file, taxi}, &out, &errOut); code != 0 || !strings.Contains(out.String(), "func command Ordering.Order.place(") {
		t.Fatalf("build --dump-ir: code %d\n%s", code, errOut.String())
	}
	m, err := reasonr.Open(file)
	if err != nil {
		t.Fatalf("the written model file does not open: %v", err)
	}
	if !m.Test() || len(m.Tests()) == 0 {
		t.Fatalf("build --test -o: the model file has no tests")
	}
	// Several modules and a module with errors.
	if code := reasonr.Command([]string{"build", examples}, &out, &errOut); code != 2 {
		t.Fatalf("several modules: code %d", code)
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "m.rr"), []byte("aggregate A\n  id uuid\n  x Nope\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	errOut.Reset()
	if code := reasonr.Command([]string{"build", dir}, &out, &errOut); code != 1 || !strings.Contains(errOut.String(), "E0107") {
		t.Fatalf("a module with errors: code %d\n%s", code, errOut.String())
	}
}

var rrBlock = regexp.MustCompile("(?ms)^```rr\\n(.*?)^```$")

// TestDocsSamplesBuild builds every rr block of the pack's pages but the
// cheat sheet, whose blocks the parser's tests check: a block is a module,
// split into files by "# file:" lines.
func TestDocsSamplesBuild(t *testing.T) {
	n := 0
	for _, tp := range agentdocs.Topics() {
		if tp.Name == "cheatsheet" {
			continue
		}
		for i, m := range rrBlock.FindAllStringSubmatch(tp.Text, -1) {
			n++
			name := fmt.Sprintf("%s#%d", tp.Name, i+1)
			fsys := fstest.MapFS{}
			file := "m.rr"
			for _, line := range strings.SplitAfter(m[1], "\n") {
				if f, ok := strings.CutPrefix(strings.TrimSpace(line), "# file:"); ok {
					file = strings.TrimSpace(f)
					continue
				}
				data := fsys[file]
				if data == nil {
					data = &fstest.MapFile{}
					fsys[file] = data
				}
				data.Data = append(data.Data, line...)
			}
			mod, err := reasonr.LoadFS(fsys, ".")
			if err == nil {
				_, err = mod.Build(reasonr.Options{Test: true})
				for _, ext := range mod.Extensions() {
					if err != nil {
						break
					}
					_, err = mod.Build(reasonr.Options{Test: true, Extension: ext})
				}
			}
			var model *reasonr.Errors
			if errors.As(err, &model) {
				t.Errorf("%s does not build:\n%s", name, model.Text)
			} else if err != nil {
				t.Errorf("%s: %v", name, err)
			}
		}
	}
	if n < 20 {
		t.Errorf("only %d samples: the pack lost its recipes?", n)
	}
}
