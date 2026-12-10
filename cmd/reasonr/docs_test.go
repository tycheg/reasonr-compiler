package main

import (
	"bytes"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"testing"
	"testing/fstest"

	reasonr "github.com/tycheg/reasonr-compiler"
	"github.com/tycheg/reasonr-compiler/internal/agentdocs"
)

func TestDocsIndexAndTopics(t *testing.T) {
	var out, errOut bytes.Buffer
	if code := run([]string{"docs"}, &out, &errOut); code != 0 {
		t.Fatalf("docs: %d %s", code, errOut.String())
	}
	for _, tp := range agentdocs.Topics() {
		if tp.Title == "" || tp.Summary == "" {
			t.Errorf("topic %s: no title or summary", tp.Name)
		}
		if !strings.Contains(out.String(), "- "+tp.Name+": "+tp.Title) {
			t.Errorf("the index lacks %s:\n%s", tp.Name, out.String())
		}
		var page bytes.Buffer
		if code := run([]string{"docs", tp.Name}, &page, &errOut); code != 0 || page.String() != tp.Text {
			t.Errorf("docs %s: %d", tp.Name, code)
		}
	}
	out.Reset()
	if code := run([]string{"docs", "--all"}, &out, &errOut); code != 0 {
		t.Fatalf("docs --all: %d", code)
	}
	for _, tp := range agentdocs.Topics() {
		if !strings.Contains(out.String(), tp.Text) {
			t.Errorf("--all lacks %s", tp.Name)
		}
	}
	if code := run([]string{"docs", "nothing"}, &out, &errOut); code != 2 {
		t.Errorf("an unknown topic: %d", code)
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
