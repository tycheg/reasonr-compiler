package format

import (
	"strings"
	"testing"
)

func TestMigrateGo(t *testing.T) {
	src := "package x\n\nconst a = `app(dispatcher) Dispatch \"Dispatch\" auto\n`\n"
	out, n := MigrateGo([]byte(src))
	if n != 1 || !strings.Contains(string(out), "@auto") {
		t.Fatalf("%d\n%s", n, out)
	}
}
