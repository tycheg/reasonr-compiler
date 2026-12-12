package cli

import (
	"flag"
	"fmt"
	"io"
	"os/exec"
	"path/filepath"

	"github.com/tycheg/reasonr-compiler/internal/scaffold"
	"github.com/tycheg/reasonr-compiler/internal/uigen"
)

// newCmd is reasonr new [--split] [--name n] [--title t] [--module m] [--remote url] [--no-git] dir:
// a project from the template, its four parts in one repository or in four.
func newCmd(args []string, stdout, stderr io.Writer) int {
	fl := flag.NewFlagSet("new", flag.ContinueOnError)
	fl.SetOutput(stderr)
	var o scaffold.Options
	fl.BoolVar(&o.Split, "split", false, "four repositories <name>-model, -integrations, -ui and -platform in dir instead of one")
	fl.StringVar(&o.Name, "name", "", "the project's name: lowercase letters, digits and hyphens (the directory's name by default)")
	fl.StringVar(&o.Title, "title", "", "the name people read (from the name by default)")
	fl.StringVar(&o.Module, "module", "", "the prefix of the Go modules (example.com/<name> by default)")
	fl.StringVar(&o.Remote, "remote", "", "--split: where the repositories are pushed, for make deps (https://github.com/<name> by default)")
	noGit := fl.Bool("no-git", false, "do not run git init")
	if err := fl.Parse(args); err != nil {
		return 2
	}
	if fl.NArg() != 1 {
		fmt.Fprintln(stderr, "reasonr: new takes the project's directory: reasonr new [--split] dir")
		return 2
	}
	o.Dir = fl.Arg(0)
	repos, err := scaffold.Generate(o)
	if err != nil {
		fmt.Fprintf(stderr, "reasonr: new: %v\n", err)
		return 2
	}
	// The primitives' interfaces of the interface part, from the model.
	var model, ui string
	for _, r := range repos {
		if dir, ok := r.Parts["model"]; ok {
			model = dir
		}
		if dir, ok := r.Parts["ui"]; ok {
			ui = dir
		}
	}
	m, code := loadModel(filepath.Join(model, "src"), "", true, stderr)
	if m == nil {
		fmt.Fprintln(stderr, "reasonr: new: the template's model does not build: this is a compiler fault")
		return code
	}
	if err := writeUITypes(filepath.Join(ui, "web", "types"), uigen.TypeScript(uigen.Generate(m.Info))); err != nil {
		fmt.Fprintf(stderr, "reasonr: new: %v\n", err)
		return 2
	}
	if !*noGit {
		if _, err := exec.LookPath("git"); err == nil {
			for _, r := range repos {
				if out, err := exec.Command("git", "-C", r.Dir, "init", "-q", "-b", "main").CombinedOutput(); err != nil {
					fmt.Fprintf(stderr, "reasonr: new: git init %s: %v\n%s", r.Dir, err, out)
					return 2
				}
			}
		}
	}
	for _, r := range repos {
		fmt.Fprintf(stdout, "%s\n", r.Dir)
	}
	fmt.Fprintf(stdout, "\nNext:\n  cd %s\n  make tools    # reasonr and reasonrd\n  make dev      # the model with its apps: http://localhost:8080/ui/Desk/\n  make check    # the model's checks and tests\n", model)
	return 0
}
