package lsp

import (
	"os"
	"path/filepath"
	"testing"
)

// Cmd+T: a declaration is found by part of its name in every module of the
// workspace folder, with its context, also in a file no document is open of.
func TestWorkspaceSymbol(t *testing.T) {
	root := t.TempDir()
	write := func(rel, text string) string {
		path := filepath.Join(root, rel)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
		return path
	}
	rates := write("fleet/src/contexts/Pricing/rates.rr", `# rates

value RateRow
  cardId RateCard.Id
  base decimal

aggregate RateCard
  id string
  base decimal

  command(admin) Set(newBase decimal)
    changed(newBase: newBase)

  event changed(newBase decimal)
    base = newBase

  error badRate

  query(admin) Rates() list<RateRow>
    return []
`)
	write("fleet/src/apps/Office/app.rr", "app(admin) Office\n  Menu\n    Rates\n")
	write("fleet/node_modules/x/skip.rr", "value RateRowSkipped\n  a int\n")
	c := startIn(t, root)

	find := func(q string) []SymbolInformation {
		var out []SymbolInformation
		if err := c.call("workspace/symbol", map[string]string{"query": q}, &out); err != nil {
			t.Fatal(err)
		}
		return out
	}
	got := find("RateRo")
	if len(got) != 1 || got[0].Name != "RateRow" || got[0].Kind != symStruct || got[0].ContainerName != "Pricing" {
		t.Fatalf("RateRo: %+v", got)
	}
	text := read(t, rates)
	if loc := got[0].Location; loc.URI != uriFromPath(rates) || loc.Range.Start != at(t, text, "RateRow\n", 0) {
		t.Fatalf("RateRow is at %+v", loc)
	}
	byName := map[string]SymbolInformation{}
	for _, s := range find("") {
		byName[s.Name] = s
	}
	for name, want := range map[string]struct {
		kind      int
		container string
	}{
		"RateCard": {symClass, "Pricing"},
		"Set":      {symMethod, "Pricing.RateCard"},
		"changed":  {symEvent, "Pricing.RateCard"},
		"badRate":  {symConstant, "Pricing.RateCard"},
		"Rates":    {symFunction, "Pricing.RateCard"},
		"cardId":   {symField, "Pricing.RateRow"},
		"Office":   {symModule, "Office"},
	} {
		if s, ok := byName[name]; !ok || s.Kind != want.kind || s.ContainerName != want.container {
			t.Errorf("%s: %+v, expected kind %d in %q", name, s, want.kind, want.container)
		}
	}
	if _, ok := byName["RateRowSkipped"]; ok {
		t.Error("node_modules is searched")
	}

	// An open document counts with its unsaved text.
	uri := c.open(rates, text+"\nvalue FareRow\n  amount decimal\n")
	c.waitDiags(uri)
	if got := find("FareRo"); len(got) != 1 || got[0].Name != "FareRow" {
		t.Fatalf("FareRo in the open document: %+v", got)
	}
}
