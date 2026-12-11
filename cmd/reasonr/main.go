// Command reasonr is the compiler's command line: check, fmt, build,
// explain, the language server and the rest (internal/cli).
package main

import (
	"os"
	"runtime/pprof"

	reasonr "github.com/tycheg/reasonr-compiler"
)

func main() {
	// REASONR_CPUPROFILE is a CPU profile of the command for measurements (docs/plans/0015).
	if path := os.Getenv("REASONR_CPUPROFILE"); path != "" {
		if f, err := os.Create(path); err == nil {
			_ = pprof.StartCPUProfile(f)
			code := reasonr.Command(os.Args[1:], os.Stdout, os.Stderr)
			pprof.StopCPUProfile()
			f.Close()
			os.Exit(code)
		}
	}
	os.Exit(reasonr.Command(os.Args[1:], os.Stdout, os.Stderr))
}
