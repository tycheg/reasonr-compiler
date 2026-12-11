package lsp

import (
	"path/filepath"
	"strings"
	"testing"
)

// TestDefinitionScreenFields: a column, a card's field and a name in a
// layout expression lead to the field of the row or data they show, not to
// a same-named field of another value; a filter's name leads to the record's
// field.
func TestDefinitionScreenFields(t *testing.T) {
	dir := copyModule(t, "screens")
	c := start(t)
	modelPath := filepath.Join(dir, "item.rr")
	modelText := read(t, modelPath)
	modelURI := c.open(modelPath, modelText)
	c.waitDiags(modelURI)
	path := filepath.Join(dir, "office.rr")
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
		want   string // the text in item.rr that ends with the declaration's name
	}{
		{"a column", uri, text, "Columns\n      name", 14, "value ItemRow\n  itemId Item.Id\n  name"},
		{"a column of a bool", uri, text, "      archived\n\n", 6, "Item.Id\n  name string\n  archived"},
		{"a card's field", uri, text, "    archived\n    Actions", 4, "value ItemDetails\n  itemId Item.Id\n  name string\n  archived"},
		{"a name in an expression", uri, text, "!archived", 1, "value ItemDetails\n  itemId Item.Id\n  name string\n  archived"},
		{"a field in a where", modelURI, modelText, "where(archived == showArchived?)", 7, "aggregate Item\n  id uuid\n  name string\n  archived"},
	}
	for _, tt := range tests {
		var locs []Location
		if err := c.call("textDocument/definition", textDocumentPositionParams{
			TextDocument: textDocumentIdentifier{URI: tt.uri}, Position: at(t, tt.text, tt.needle, tt.delta),
		}, &locs); err != nil {
			t.Fatal(err)
		}
		name := tt.want[strings.LastIndexAny(tt.want, " \n")+1:]
		want := at(t, modelText, tt.want, len(tt.want)-len(name))
		if len(locs) != 1 || locs[0].URI != modelURI || locs[0].Range.Start != want {
			t.Errorf("%s: definition %+v, expected %s %+v", tt.name, locs, modelURI, want)
		}
	}
}

// TestDefinitionPrimitiveQuery: in a primitive's query parameter
// (suggest: Tag.Find(text: text)) the query, its type and the query's
// argument lead to their declarations; a standard primitive leads to a
// read-only copy of the standard catalog, which the server does not check.
func TestDefinitionPrimitiveQuery(t *testing.T) {
	dir := copyModule(t, "screens")
	c := start(t)
	modelPath := filepath.Join(dir, "item.rr")
	modelText := read(t, modelPath)
	modelURI := uriFromPath(modelPath)
	path := filepath.Join(dir, "office.rr")
	text := read(t, path)
	uri := c.open(path, text)
	if diags := c.waitDiags(uri); len(diags) != 0 {
		t.Fatalf("diagnostics %v", codes(diags))
	}
	definition := func(needle string, delta int) []Location {
		t.Helper()
		var locs []Location
		if err := c.call("textDocument/definition", textDocumentPositionParams{
			TextDocument: textDocumentIdentifier{URI: uri}, Position: at(t, text, needle, delta),
		}, &locs); err != nil {
			t.Fatal(err)
		}
		return locs
	}
	for _, tt := range []struct {
		name, needle string
		delta        int
		want         string // the text in item.rr that ends with the declaration's name
	}{
		{"the query", "Tag.Find(", 4, "query(admin) Find"},
		{"the query's type", "Tag.Find(", 0, "aggregate Tag"},
		{"the query's argument", "Find(text: text)", 5, "query(admin) Find(text"},
	} {
		name := tt.want[strings.LastIndexAny(tt.want, " (\n")+1:]
		want := at(t, modelText, tt.want, len(tt.want)-len(name))
		if locs := definition(tt.needle, tt.delta); len(locs) != 1 || locs[0].URI != modelURI || locs[0].Range.Start != want {
			t.Errorf("%s: definition %+v, expected %s %+v", tt.name, locs, modelURI, want)
		}
	}

	locs := definition("SuggestInput(", 0)
	if len(locs) != 1 {
		t.Fatalf("SuggestInput: definition %+v", locs)
	}
	stdPath := pathFromURI(locs[0].URI)
	if !isStdCopy(stdPath) {
		t.Fatalf("SuggestInput: definition in %s, expected a copy of the standard catalog", stdPath)
	}
	stdText := read(t, stdPath)
	if want := at(t, stdText, "SuggestInput<", 0); locs[0].Range.Start != want {
		t.Errorf("SuggestInput: definition at %+v, expected %+v", locs[0].Range.Start, want)
	}
	// The copy opened in the editor is not a module: no diagnostics, no answers.
	stdURI := c.open(stdPath, stdText)
	var h *hover
	if err := c.call("textDocument/hover", textDocumentPositionParams{
		TextDocument: textDocumentIdentifier{URI: stdURI}, Position: locs[0].Range.Start,
	}, &h); err != nil || h != nil {
		t.Errorf("hover in the standard catalog: %+v %v", h, err)
	}
}
