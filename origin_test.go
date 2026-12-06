package reasonr_test

import (
	"os"
	"path/filepath"
	"testing"

	reasonr "github.com/tycheg/reasonr-compiler"
)

// TestMemberOrigin: the schema says where a member comes from — the copies
// of a trait's member name the trait's line, the members a state machine
// generates are generated, a type's own members are neither.
func TestMemberOrigin(t *testing.T) {
	dir := t.TempDir()
	files := map[string]string{
		"traits/archivable.rr": `trait Archivable
  archived bool

  command(admin) Archive()
    if archived
      alreadyArchived()
      return
    archivedSet(flag: true)

  event archivedSet(flag bool)
    archived = flag

  error alreadyArchived
`,
		"contexts/Store/box.rr": `role admin

enum BoxState
  open
  shut

aggregate Box(Archivable)
  id uuid
  state BoxState

  machine(state, [open: [shut]])

  command(admin) Shut()
    shut()

  event shut()
    state = shut

aggregate Crate(Archivable)
  id uuid
`,
	}
	for name, text := range files {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	m, err := reasonr.Build(dir, reasonr.Options{})
	if err != nil {
		t.Fatal(err)
	}
	s := m.Schema()
	for _, c := range []struct {
		typ, member, trait string
		generated          bool
	}{
		{"Box", "Archive", "traits/archivable.rr:4", false},
		{"Crate", "Archive", "traits/archivable.rr:4", false},
		{"Box", "alreadyArchived", "traits/archivable.rr:13", false},
		{"Box", "Shut", "", false},
		{"Box", "wrongTransition", "", true},
	} {
		mi := s.Type(s.Lookup(c.typ).Ref).Method(c.member)
		if mi == nil {
			t.Fatalf("%s.%s: no member", c.typ, c.member)
		}
		if mi.Trait != c.trait || mi.Generated != c.generated {
			t.Errorf("%s.%s: trait %q, generated %v; want %q, %v", c.typ, c.member, mi.Trait, mi.Generated, c.trait, c.generated)
		}
	}
}
