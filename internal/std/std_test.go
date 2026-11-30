package std_test

import (
	"testing"

	"github.com/tycheg/reasonr-compiler/internal/format"
	"github.com/tycheg/reasonr-compiler/internal/source"
	"github.com/tycheg/reasonr-compiler/internal/std"
)

// TestFormatted: the catalog and the role traits parse without errors and
// are already formatted.
func TestFormatted(t *testing.T) {
	for name, src := range map[string][]byte{std.UIName: std.UI, std.RolesName: std.Roles} {
		out, diags := format.Source(source.NewFileSet(), name, src)
		for _, d := range diags {
			t.Errorf("%s: %v", name, d)
		}
		if string(out) != string(src) {
			t.Errorf("%s is not formatted:\n%s", name, out)
		}
	}
}
