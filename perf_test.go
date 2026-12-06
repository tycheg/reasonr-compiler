package reasonr_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	reasonr "github.com/tycheg/reasonr-compiler"
)

// recorder is a test driver that issues identifiers and records the
// identifiers of the commands.
type recorder struct {
	issued, commanded []reasonr.Value
	a                 *reasonr.Arena
	n                 byte
}

func (d *recorder) Command(_ context.Context, call reasonr.CommandCall) (*reasonr.Step, error) {
	d.commanded = append(d.commanded, d.a.Copy(call.Arena, call.ID))
	return &reasonr.Step{}, nil
}

func (d *recorder) Query(context.Context, reasonr.QueryCall) (*reasonr.Step, error) {
	return &reasonr.Step{}, nil
}

func (d *recorder) Advance(context.Context, time.Duration) (*reasonr.Step, error) {
	return &reasonr.Step{}, nil
}

func (d *recorder) NewID(_ context.Context, a *reasonr.Arena, t reasonr.TypeRef) (reasonr.Value, error) {
	d.n++
	id := reasonr.ID(t, reasonr.UUID([16]byte{15: d.n}))
	d.issued = append(d.issued, id)
	return id, nil
}

// TestPerfGiven: the when path of a performance test starts from the state
// given left (TestOptions.Given): it commands the boxes given created, and
// does not compute given again.
func TestPerfGiven(t *testing.T) {
	dir := t.TempDir()
	files := map[string]string{
		"box.rr": `role clerk

aggregate Box
  id uuid
  n int

  command(clerk) Put(v int)
    put(v: v)

  event put(v int)
    n = v
`,
		"box.perf.rr": `test "Boxes"
  given
    let boxes list<Box.Id> = []
    for k in range(3)
      let b = new Box.Id
      [b].Put(v: k).as(clerk)
      boxes = boxes.with(b)
  when
    [faker.pick(boxes)].Put(v: 9).as(clerk)
  then
    stats.errors == 0
`,
	}
	for name, text := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	m, err := reasonr.Build(dir, reasonr.Options{Test: true})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	given := &reasonr.GivenState{}
	d := &recorder{a: reasonr.NewArena()}
	res, err := m.RunScenario(ctx, "Boxes", d, reasonr.TestOptions{Phase: reasonr.PhaseGiven, Given: given})
	if err != nil || len(res.Failures) > 0 {
		t.Fatalf("given: %v %v", err, res.Failures)
	}
	if len(d.issued) != 3 || len(d.commanded) != 3 {
		t.Fatalf("given: %d identifiers, %d commands", len(d.issued), len(d.commanded))
	}
	for seed := range uint64(20) {
		p := &recorder{a: reasonr.NewArena(), n: 100}
		res, err := m.RunScenario(ctx, "Boxes", p, reasonr.TestOptions{Seed: seed, Phase: reasonr.PhaseWhen, Given: given})
		if err != nil || len(res.Failures) > 0 {
			t.Fatalf("when: %v %v", err, res.Failures)
		}
		if len(p.issued) != 0 || len(p.commanded) != 1 {
			t.Fatalf("when: %d identifiers issued, %d commands", len(p.issued), len(p.commanded))
		}
		found := false
		for _, id := range d.issued {
			found = found || p.a.Equal(p.commanded[0], id)
		}
		if !found {
			t.Fatalf("when commands a box given did not create")
		}
	}
}
