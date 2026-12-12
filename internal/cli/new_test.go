package cli

import (
	"bytes"
	"encoding/json"
	"go/format"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestNew: reasonr new makes the four parts in one repository and in four;
// the model checks without a warning and is laid out, the Go code is
// formatted, the JSON parses, every template is filled, the interfaces of
// the primitives are the model's.
func TestNew(t *testing.T) {
	for _, tc := range []struct {
		args  []string
		repos []string // the repositories made, under the temporary directory
		model string
	}{
		{[]string{"acme"}, []string{"acme"}, "acme/model"},
		{[]string{"--split", "--title", "Acme Shop", "shop"},
			[]string{"shop/shop-model", "shop/shop-integrations", "shop/shop-ui", "shop/shop-platform"}, "shop/shop-model"},
	} {
		t.Run(tc.args[len(tc.args)-1], func(t *testing.T) {
			tmp := t.TempDir()
			args := append([]string{"new", "--no-git"}, tc.args...)
			args[len(args)-1] = filepath.Join(tmp, args[len(args)-1])
			var out, errOut bytes.Buffer
			if code := run(args, &out, &errOut); code != 0 {
				t.Fatalf("reasonr new: %d\n%s", code, errOut.String())
			}
			for _, r := range tc.repos {
				if !strings.Contains(out.String(), filepath.Join(tmp, r)+"\n") {
					t.Errorf("the repository %s is not listed:\n%s", r, out.String())
				}
				if _, err := os.Stat(filepath.Join(tmp, r, "Makefile")); err != nil {
					t.Errorf("the repository %s: %v", r, err)
				}
			}
			src := filepath.Join(tmp, tc.model, "src")
			var checkOut bytes.Buffer
			if code := run([]string{"check", src}, &checkOut, &checkOut); code != 0 || checkOut.Len() != 0 {
				t.Errorf("reasonr check: %d\n%s", code, checkOut.String())
			}
			if code := run([]string{"fmt", "--check", src}, &checkOut, &checkOut); code != 0 {
				t.Errorf("reasonr fmt --check: %d\n%s", code, checkOut.String())
			}
			var files int
			err := filepath.WalkDir(tmp, func(p string, d os.DirEntry, err error) error {
				if err != nil || d.IsDir() {
					return err
				}
				files++
				data, err := os.ReadFile(p)
				if err != nil {
					return err
				}
				rel, _ := filepath.Rel(tmp, p)
				if bytes.Contains(data, []byte("[[")) || bytes.Contains(data, []byte("<no value>")) {
					t.Errorf("%s: a template is not filled", rel)
				}
				switch filepath.Ext(p) {
				case ".go":
					if formatted, err := format.Source(data); err != nil || !bytes.Equal(formatted, data) {
						t.Errorf("%s: not gofmt'ed (%v)", rel, err)
					}
				case ".json":
					if !json.Valid(data) {
						t.Errorf("%s: not JSON", rel)
					}
				}
				return nil
			})
			if err != nil {
				t.Fatal(err)
			}
			if files < 40 {
				t.Errorf("%d files", files)
			}
			ui := filepath.Join(tmp, strings.Replace(tc.model, "model", "ui", 1), "web", "types", "index.ts")
			if data, err := os.ReadFile(ui); err != nil || !strings.Contains(string(data), "export interface TagProps") {
				t.Errorf("the interfaces: %v", err)
			}
		})
	}
}

// TestNewRefuses: a name that is not one, and a directory that is not empty.
func TestNewRefuses(t *testing.T) {
	tmp := t.TempDir()
	var out, errOut bytes.Buffer
	if code := run([]string{"new", "--no-git", filepath.Join(tmp, "Acme")}, &out, &errOut); code != 2 || !strings.Contains(errOut.String(), "lowercase") {
		t.Errorf("a capital letter: %d %s", code, errOut.String())
	}
	full := filepath.Join(tmp, "full")
	if err := os.MkdirAll(full, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(full, "x"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	errOut.Reset()
	if code := run([]string{"new", "--no-git", full}, &out, &errOut); code != 2 || !strings.Contains(errOut.String(), "not empty") {
		t.Errorf("a full directory: %d %s", code, errOut.String())
	}
}
