package schemagen

import (
	"bytes"
	"fmt"
	"path/filepath"
	"testing"

	"github.com/tycheg/reasonr-compiler/internal/check"
	"github.com/tycheg/reasonr-compiler/internal/diag"
	"github.com/tycheg/reasonr-compiler/internal/golden"
	"github.com/tycheg/reasonr-compiler/internal/model"
	"github.com/tycheg/reasonr-compiler/internal/module"
	"github.com/tycheg/reasonr-compiler/internal/rfcblocks"
	"github.com/tycheg/reasonr-compiler/internal/sema"
	"github.com/tycheg/reasonr-compiler/internal/source"
)

func schemaOf(t *testing.T, dir, ext string) *model.Schema {
	t.Helper()
	m, diags, err := module.Load(source.NewFileSet(), dir)
	if err != nil {
		t.Fatal(err)
	}
	p, d, err := m.Program(ext)
	if err != nil {
		t.Fatal(err)
	}
	diags = append(diags, d...)
	info, d := sema.Check(p)
	diags = append(diags, d...)
	diags = append(diags, check.Run(p, info, check.All)...)
	if diag.HasErrors(diags) {
		t.Fatalf("the model has errors: %s", diags[0].Message())
	}
	return Generate(p, info)
}

// TestExamples: the example schemas match the golden files, are
// deterministic and read back.
func TestExamples(t *testing.T) {
	examples := rfcblocks.Examples()
	cases := []struct{ dir, ext, golden string }{
		{filepath.Join(examples, "taxi"), "", "taxi.json"},
		{filepath.Join(examples, "taxi"), "acme", "taxi.acme.json"},
		{filepath.Join(examples, "bank"), "", "bank.json"},
		{filepath.Join("..", "lower", "testdata", "constructs"), "", "constructs.json"},
	}
	for _, c := range cases {
		t.Run(c.golden, func(t *testing.T) {
			s := schemaOf(t, c.dir, c.ext)
			data, err := s.MarshalIndent()
			if err != nil {
				t.Fatal(err)
			}
			golden.Check(t, filepath.Join("testdata", c.golden), data)
			again, _ := schemaOf(t, c.dir, c.ext).MarshalIndent()
			if !bytes.Equal(data, again) {
				t.Fatal("repeated generation gave a different schema")
			}
			back, err := model.ParseSchema(data)
			if err != nil {
				t.Fatal(err)
			}
			if out, _ := back.MarshalIndent(); !bytes.Equal(out, data) {
				t.Fatal("the schema changes after a read and a write")
			}
		})
	}
}

// TestMarks: a declared annotation reaches the schema by its full name,
// with its arguments, beside the standard ones (plan 0026).
func TestMarks(t *testing.T) {
	s := schemaOf(t, filepath.Join("testdata", "marks", "src"), "")
	ti := s.Lookup("Dispatch.Unit")
	if ti == nil || len(ti.Marks) != 1 || ti.Marks[0] != "large" {
		t.Fatalf("type marks: %+v", ti)
	}
	ix := ti.Indexes[0]
	if len(ix.Marks) != 1 || ix.Marks[0] != "Geo.near" || len(ix.MarkArgs) != 1 ||
		ix.MarkArgs[0] != (model.MarkArg{Mark: "Geo.near", Name: "radius", Value: "5m"}) {
		t.Fatalf("index marks: %+v %+v", ix.Marks, ix.MarkArgs)
	}
}

// TestPrepareMachine: a command with prepare keeps its prepare query in an
// aggregate with a state machine, guarded by @when or not.
func TestPrepareMachine(t *testing.T) {
	s := schemaOf(t, filepath.Join("testdata", "preparemachine", "src"), "")
	ti := s.Lookup("Ride")
	for _, name := range []string{"Book", "Finish"} {
		if mi := ti.Method(name); mi == nil || mi.Prepare != "_prepare"+name {
			t.Errorf("%s: prepare %+v", name, mi)
		}
	}
}

// TestBlind: commutative events and blind writes are inferred (plan 0032).
func TestBlind(t *testing.T) {
	s := schemaOf(t, filepath.Join("testdata", "counters", "src"), "")
	ti := s.Lookup("CityDay")
	rides, fare := ti.Field("rides").Ref, ti.Field("fare").Ref
	for _, c := range []struct {
		method string
		blind  bool
		incs   []model.FieldRef
	}{
		{"added", false, []model.FieldRef{rides, fare}},
		{"refunded", false, []model.FieldRef{fare}},
		{"bested", false, nil},
		{"noted", false, nil},
		{"Add", true, []model.FieldRef{rides, fare}},
		{"Refund", true, []model.FieldRef{fare}},
		{"Double", false, nil},
		{"Best", false, nil},
		{"Checked", false, nil},
	} {
		mi := ti.Method(c.method)
		if mi == nil || mi.Blind != c.blind || fmt.Sprint(mi.Increments) != fmt.Sprint(c.incs) {
			t.Errorf("%s: blind %v increments %v, want %v %v", c.method, mi.Blind, mi.Increments, c.blind, c.incs)
		}
	}
}
