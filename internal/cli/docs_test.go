package cli

import (
	"bytes"
	"strings"
	"testing"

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
