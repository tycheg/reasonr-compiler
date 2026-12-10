package agentdocs

import (
	"os"
	"testing"
)

// The embedded cheat sheet is a copy of docs/cheatsheet.md: go generate
// ./internal/agentdocs refreshes it.
func TestCheatsheetCopy(t *testing.T) {
	src, err := os.ReadFile("../../docs/cheatsheet.md")
	if err != nil {
		t.Fatal(err)
	}
	cp, err := os.ReadFile("cheatsheet.md")
	if err != nil {
		t.Fatal(err)
	}
	if string(src) != string(cp) {
		t.Error("internal/agentdocs/cheatsheet.md differs from docs/cheatsheet.md: go generate ./internal/agentdocs")
	}
}
