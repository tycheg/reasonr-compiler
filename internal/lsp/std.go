package lsp

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/tycheg/reasonr-compiler/internal/source"
	"github.com/tycheg/reasonr-compiler/internal/std"
)

// The standard catalogs (std/ui.rr, std/roles.rr) are built into the
// compiler and are not on disk. For go to definition the editor gets a
// read-only copy in the user's cache, in a folder named by the content:
// another compiler version writes its own copy. The server does not check
// these copies as a module.

// stdRoot is the folder of the copies.
func stdRoot() string {
	dir, err := os.UserCacheDir()
	if err != nil {
		dir = os.TempDir()
	}
	return filepath.Join(dir, "reasonr", "std")
}

var stdCopies sync.Map // std file name → path of the copy, or ""

// stdCopy returns the path of the copy of a standard file; "" if it is not
// a standard file or the copy cannot be written.
func stdCopy(name string) string {
	var src []byte
	switch name {
	case std.UIName:
		src = std.UI
	case std.RolesName:
		src = std.Roles
	default:
		return ""
	}
	if p, ok := stdCopies.Load(name); ok {
		return p.(string)
	}
	sum := sha256.Sum256(src)
	p := filepath.Join(stdRoot(), hex.EncodeToString(sum[:6]), filepath.FromSlash(name))
	if b, err := os.ReadFile(p); err != nil || string(b) != string(src) {
		if err := writeReadOnly(p, src); err != nil {
			p = ""
		}
	}
	stdCopies.Store(name, p)
	return p
}

func writeReadOnly(p string, src []byte) error {
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(p), ".std-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(src); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Chmod(0o444); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), p)
}

// isStdCopy reports whether a path is a copy of a standard file.
func isStdCopy(path string) bool {
	return strings.HasPrefix(path, stdRoot()+string(filepath.Separator))
}

// fileURI is the URI of a file of the set: a standard file's copy for it.
func fileURI(f *source.File) (string, bool) {
	if p := stdCopy(f.Name()); p != "" {
		return uriFromPath(p), true
	}
	if !filepath.IsAbs(filepath.FromSlash(f.Name())) {
		return "", false
	}
	return uriFromPath(filepath.FromSlash(f.Name())), true
}
