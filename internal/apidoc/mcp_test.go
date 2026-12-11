package apidoc_test

import (
	"path/filepath"
	"testing"

	"github.com/tycheg/reasonr-compiler/internal/apidoc"
	"github.com/tycheg/reasonr-compiler/internal/pipeline"
	"github.com/tycheg/reasonr-compiler/internal/rfcblocks"
	"github.com/tycheg/reasonr-compiler/internal/schemagen"
	"github.com/tycheg/reasonr-compiler/internal/source"
)

// TestToolDescriptions: a tool's title is the first line of ##, its
// description is @mcp, and a parameter's @mcp describes the parameter.
func TestToolDescriptions(t *testing.T) {
	m, err := pipeline.Load(source.NewFileSet(), filepath.Join(rfcblocks.Examples(), "taxi"), "")
	if err != nil {
		t.Fatal(err)
	}
	sc := schemagen.Generate(m.Program, m.Info)
	ti := sc.Lookup("Ordering.OrderMart")
	if ti == nil {
		t.Fatal("no Ordering.OrderMart")
	}
	tool := apidoc.Tool(sc, ti, ti.Method("Board"))
	if got, want := tool["description"], "The dispatcher's board: orders in the wanted status, oldest first, a page at a time."; got != want {
		t.Errorf("description %q, want %q", got, want)
	}
	if got := tool["title"]; got != "Query Ordering.OrderMart.Board" {
		t.Errorf("title without ##: %q", got)
	}
	props := tool["inputSchema"].(map[string]any)["properties"].(map[string]any)
	if got := props["wanted"].(map[string]any)["description"]; got != "Which orders to show, e.g. placed" {
		t.Errorf("parameter description %q", got)
	}

	ti = sc.Lookup("Ordering.Staff")
	tool = apidoc.Tool(sc, ti, ti.Method("Hire"))
	if tool["title"] != "Hire a staff member" || tool["description"] != "Hire a staff member" {
		t.Errorf("title %q, description %q", tool["title"], tool["description"])
	}
}
