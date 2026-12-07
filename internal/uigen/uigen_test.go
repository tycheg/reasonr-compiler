package uigen_test

import (
	"encoding/json"
	"path/filepath"
	"testing"

	"github.com/tycheg/reasonr-compiler/internal/golden"
	"github.com/tycheg/reasonr-compiler/internal/pipeline"
	"github.com/tycheg/reasonr-compiler/internal/rfcblocks"
	"github.com/tycheg/reasonr-compiler/internal/source"
	"github.com/tycheg/reasonr-compiler/internal/uigen"
)

// TestTaxi: the taxi UI program matches the golden file.
func TestTaxi(t *testing.T) {
	for _, ext := range []string{"", "acme"} {
		m, err := pipeline.Load(source.NewFileSet(), filepath.Join(rfcblocks.Examples(), "taxi"), ext)
		if err != nil {
			t.Fatal(err)
		}
		if m.HasErrors() {
			t.Fatal(m.Diagnostics)
		}
		data, err := json.MarshalIndent(uigen.Generate(m.Info), "", "  ")
		if err != nil {
			t.Fatal(err)
		}
		name := "taxi.ui.json"
		if ext != "" {
			name = "taxi." + ext + ".ui.json"
		}
		golden.Check(t, filepath.Join("testdata", name), append(data, '\n'))
		if ext == "" {
			for name, text := range uigen.TypeScript(uigen.Generate(m.Info)) {
				golden.Check(t, filepath.Join("testdata", "taxi.ui", name), []byte(text))
			}
		}
	}
}

// TestContexts: a file per bounded context, its types and primitives under
// short names, two contexts with a Card and a Badge each.
func TestContexts(t *testing.T) {
	m, err := pipeline.Load(source.NewFileSet(), filepath.Join("testdata", "contexts"), "")
	if err != nil {
		t.Fatal(err)
	}
	if m.HasErrors() {
		t.Fatal(m.Diagnostics)
	}
	files := uigen.TypeScript(uigen.Generate(m.Info))
	for name, text := range files {
		golden.Check(t, filepath.Join("testdata", "contexts.ui", name), []byte(text))
	}
	if len(files) != 3 {
		t.Errorf("%d files, expected index.ts, Sales.ts, Billing.ts", len(files))
	}
}
