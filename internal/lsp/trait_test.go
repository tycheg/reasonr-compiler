package lsp

import (
	"path/filepath"
	"strings"
	"testing"
)

// TestDefinitionTraits: a trait's name, and the fields, commands and events
// a type takes from it, lead to the trait's declarations.
func TestDefinitionTraits(t *testing.T) {
	dir := copyModule(t, "traits")
	c := start(t)
	traitPath := filepath.Join(dir, "traits.rr")
	traitText := read(t, traitPath)
	traitURI := c.open(traitPath, traitText)
	c.waitDiags(traitURI)
	path := filepath.Join(dir, "item.rr")
	text := read(t, path)
	uri := c.open(path, text)
	if diags := c.waitDiags(uri); len(diags) != 0 {
		t.Fatalf("diagnostics %v", codes(diags))
	}
	tests := []struct {
		name   string
		uri    string
		text   string
		needle string
		delta  int
		want   string // the needle of the declaration in traits.rr
	}{
		{"the trait", uri, text, "Archivable<admin>", 0, "Archivable<Who>"},
		{"its command", uri, text, "Archive()", 0, "Archive()"},
		{"its field in an index", uri, text, "byArchived(archived)", 11, "archived bool"},
		{"its field in a search", uri, text, "archived == false", 0, "archived bool"},
		{"its event in the trait", traitURI, traitText, "archivedSet(flag: true)", 0, "archivedSet(flag bool)"},
		{"its field in the trait", traitURI, traitText, "if archived", 3, "archived bool"},
	}
	for _, tt := range tests {
		var locs []Location
		if err := c.call("textDocument/definition", textDocumentPositionParams{
			TextDocument: textDocumentIdentifier{URI: tt.uri}, Position: at(t, tt.text, tt.needle, tt.delta),
		}, &locs); err != nil {
			t.Fatal(err)
		}
		want := at(t, traitText, tt.want, 0)
		if len(locs) != 1 || locs[0].URI != traitURI || locs[0].Range.Start != want {
			t.Errorf("%s: definition %+v, expected %s %+v", tt.name, locs, traitURI, want)
		}
	}
	if got := hoverAt(t, c, uri, at(t, text, "Archivable<admin>", 0)); !strings.Contains(got, "trait Archivable<Who>") || !strings.Contains(got, "Archived instead of deleted") {
		t.Errorf("hover on a trait: %q", got)
	}
	if got := hoverAt(t, c, traitURI, at(t, traitText, "archivedSet(flag: true)", 0)); !strings.Contains(got, "event archivedSet(flag bool)") {
		t.Errorf("hover on a trait's member: %q", got)
	}
}
