package codec

import (
	"testing"
	"time"

	"github.com/tycheg/reasonr-compiler/internal/model"
)

// stringReader gives one string value.
type stringReader struct{ s string }

func (r stringReader) Null() (bool, error)             { return false, nil }
func (r stringReader) String() (string, error)         { return r.s, nil }
func (stringReader) Object() error                     { panic("unused") }
func (stringReader) Field() (string, int, bool, error) { panic("unused") }
func (stringReader) List() error                       { panic("unused") }
func (stringReader) Map() error                        { panic("unused") }
func (stringReader) More() (bool, error)               { panic("unused") }
func (stringReader) Skip() error                       { panic("unused") }
func (stringReader) Bool() (bool, error)               { panic("unused") }
func (stringReader) Int() (int64, error)               { panic("unused") }
func (stringReader) Float() (float64, error)           { panic("unused") }
func (stringReader) Decimal() (string, error)          { panic("unused") }
func (stringReader) Bytes() ([]byte, error)            { panic("unused") }
func (stringReader) Time() (time.Time, error)          { panic("unused") }
func (stringReader) Duration() (time.Duration, error)  { panic("unused") }
func (stringReader) UUID() ([16]byte, error)           { panic("unused") }
func (stringReader) Enum() (string, int, error)        { panic("unused") }

// TestZone: a zone is an IANA name; any other string is rejected (plan 0028).
func TestZone(t *testing.T) {
	zone := model.Type{Kind: model.KindString, Format: model.FormatZone}
	for _, c := range []struct {
		in string
		ok bool
	}{
		{"America/Chicago", true}, {"UTC", true}, {"Europe/Berlin", true},
		{"", false}, {"Local", false}, {"Mars/Olympus", false}, {"../etc/passwd", false},
	} {
		_, err := Decode(&model.Schema{}, zone, stringReader{c.in}, model.NewArena(), Options{})
		if (err == nil) != c.ok {
			t.Errorf("%q: error %v, want ok %v", c.in, err, c.ok)
		}
	}
	plain := model.Type{Kind: model.KindString}
	if _, err := Decode(&model.Schema{}, plain, stringReader{"Mars/Olympus"}, model.NewArena(), Options{}); err != nil {
		t.Errorf("a plain string: %v", err)
	}
}

// TestPermissionScope: a Permission is a permission or a group of the
// schema, and a Scope one of its scopes (plan 0029).
func TestPermissionScope(t *testing.T) {
	s := &model.Schema{
		Permissions:      []string{"Driver.Count", "Driver.Suspend"},
		PermissionGroups: []model.PermissionGroup{{Name: "DriverAdmin", Permissions: []string{"Driver.Suspend"}}},
		Scopes:           []model.ScopeInfo{{Name: "North"}},
	}
	perm := model.Type{Kind: model.KindString, Format: model.FormatPermission}
	scope := model.Type{Kind: model.KindString, Format: model.FormatScope}
	for _, c := range []struct {
		t  model.Type
		in string
		ok bool
	}{
		{perm, "Driver.Suspend", true}, {perm, "DriverAdmin", true}, {perm, "Driver.Nope", false}, {perm, "North", false},
		{scope, "North", true}, {scope, "South", false}, {scope, "Driver.Count", false},
	} {
		_, err := Decode(s, c.t, stringReader{c.in}, model.NewArena(), Options{})
		if (err == nil) != c.ok {
			t.Errorf("%s %q: error %v, want ok %v", c.t.Format, c.in, err, c.ok)
		}
	}
}
