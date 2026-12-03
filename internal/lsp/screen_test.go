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
		{"a filter's name", modelURI, modelText, "filter(archived: showArchived)", 7, "aggregate Item\n  id uuid\n  name string\n  archived"},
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
