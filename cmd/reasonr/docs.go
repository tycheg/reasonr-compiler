package main

import (
	"flag"
	"fmt"
	"io"

	"github.com/tycheg/reasonr-compiler/internal/agentdocs"
)

// docsCmd is reasonr docs: the pack for agents of this version (plan 0039).
// Without a topic it prints the index in the llms.txt form; --all prints
// every page, the llms-full.txt form.
func docsCmd(args []string, stdout, stderr io.Writer) int {
	fl := flag.NewFlagSet("docs", flag.ContinueOnError)
	fl.SetOutput(stderr)
	all := fl.Bool("all", false, "every page in one text")
	if err := fl.Parse(args); err != nil {
		return 2
	}
	topics := agentdocs.Topics()
	switch {
	case *all:
		for i, t := range topics {
			if i > 0 {
				fmt.Fprintln(stdout)
			}
			fmt.Fprint(stdout, t.Text)
		}
		return 0
	case fl.NArg() == 0:
		fmt.Fprint(stdout, "# ReasonR\n\n> The documentation of the ReasonR compiler of this version, for agents: `reasonr docs <topic>` prints a page, `reasonr docs --all` every page. The diagnostics are `reasonr diag list` and `reasonr diag explain <code>`.\n\n## Topics\n\n")
		for _, t := range topics {
			fmt.Fprintf(stdout, "- %s: %s. %s\n", t.Name, t.Title, t.Summary)
		}
		return 0
	}
	for i, name := range fl.Args() {
		t, ok := agentdocs.Lookup(name)
		if !ok {
			fmt.Fprintf(stderr, "reasonr: no topic %q: reasonr docs lists them\n", name)
			return 2
		}
		if i > 0 {
			fmt.Fprintln(stdout)
		}
		fmt.Fprint(stdout, t.Text)
	}
	return 0
}
