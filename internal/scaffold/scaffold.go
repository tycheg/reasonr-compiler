// Package scaffold makes a new project from the template (reasonr new): the
// four parts of a system — the model, the integrations, the interface and
// the platform — in one repository or in four.
package scaffold

import (
	"bytes"
	"embed"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"runtime/debug"
	"strings"
	"text/template"
)

//go:embed all:template
var files embed.FS

// The framework's versions a new project pins: the compiler's own release
// when it was installed by a tag, else Version. The engine's contract and
// the adapters are released apart, at their own versions.
const (
	Version        = "v0.7.4"
	PortVersion    = "v0.7.1"
	AdapterVersion = "v0.7.1"
	GoVersion      = "1.27.4"
	NodeVersion    = "26.13.1"
)

// Parts are the parts of a system, in the order a project lists them.
var Parts = []string{"model", "integrations", "ui", "platform"}

// Options are what a new project is made with.
type Options struct {
	Dir    string // the directory the project is made in; it must not exist or be empty
	Name   string // the project's name: lowercase letters, digits and hyphens
	Title  string // the name people read; from Name by default
	Module string // the prefix of the Go modules; example.com/<name> by default
	Remote string // split: where the repositories live, for make deps; https://github.com/<name> by default
	Split  bool   // four repositories <name>-<part> in Dir instead of one
}

// Data is what the templates see.
type Data struct {
	Options
	Version, PortVersion, AdapterVersion, NpmVersion, Go, Node string
}

// Part is the directory of a part as the other parts name it: model, or
// <name>-model when the parts are four repositories.
func (d Data) Part(part string) string {
	if d.Split {
		return d.Name + "-" + part
	}
	return part
}

var validName = regexp.MustCompile(`^[a-z][a-z0-9]*(-[a-z0-9]+)*$`)

// Defaults fills what Options leave empty and checks the name.
func (o *Options) Defaults() error {
	if o.Name == "" {
		o.Name = filepath.Base(filepath.Clean(o.Dir))
	}
	if !validName.MatchString(o.Name) {
		return fmt.Errorf("the project's name %q: lowercase letters, digits and hyphens, from a letter (--name)", o.Name)
	}
	if o.Title == "" {
		words := strings.Split(o.Name, "-")
		for i, w := range words {
			words[i] = strings.ToUpper(w[:1]) + w[1:]
		}
		o.Title = strings.Join(words, " ")
	}
	if o.Module == "" {
		o.Module = "example.com/" + o.Name
	}
	if o.Remote == "" {
		o.Remote = "https://github.com/" + o.Name
	}
	o.Remote = strings.TrimRight(o.Remote, "/")
	return nil
}

// version is the compiler's release when it was installed by a tag (go
// install …@v0.7.4), else Version.
func version() string {
	if info, ok := debug.ReadBuildInfo(); ok {
		v := info.Main.Version
		if strings.HasPrefix(v, "v") && !strings.Contains(v, "-") && !strings.Contains(v, "+") {
			return v
		}
	}
	return Version
}

// Repo is a repository a project is made of: its directory and its parts'
// directories in it.
type Repo struct {
	Dir   string
	Parts map[string]string // part → its directory
}

// Generate writes the project. It returns the repositories it made: one,
// or four with Split.
func Generate(o Options) ([]Repo, error) {
	if err := o.Defaults(); err != nil {
		return nil, err
	}
	if entries, err := os.ReadDir(o.Dir); err == nil && len(entries) > 0 {
		return nil, fmt.Errorf("%s is not empty", o.Dir)
	}
	v := version()
	d := Data{Options: o, Version: v, PortVersion: PortVersion, AdapterVersion: AdapterVersion,
		NpmVersion: strings.TrimPrefix(v, "v"), Go: GoVersion, Node: NodeVersion}
	var repos []Repo
	if o.Split {
		for _, part := range Parts {
			dir := filepath.Join(o.Dir, d.Part(part))
			repos = append(repos, Repo{Dir: dir, Parts: map[string]string{part: dir}})
		}
	} else {
		r := Repo{Dir: o.Dir, Parts: map[string]string{}}
		for _, part := range Parts {
			r.Parts[part] = filepath.Join(o.Dir, part)
		}
		repos = append(repos, r)
	}
	err := fs.WalkDir(files, "template", func(name string, e fs.DirEntry, err error) error {
		if err != nil || e.IsDir() {
			return err
		}
		rel := strings.TrimSuffix(strings.TrimPrefix(name, "template/"), ".tmpl")
		top, rest, _ := strings.Cut(rel, "/")
		var dir string
		switch {
		case top == "root":
			if o.Split {
				return nil
			}
			dir = o.Dir
		case strings.HasPrefix(rest, ".github/") && !o.Split:
			return nil // one repository: the root's workflow checks every part
		default:
			dir = filepath.Join(o.Dir, d.Part(top))
		}
		text, err := files.ReadFile(name)
		if err != nil {
			return err
		}
		out, err := render(name, string(text), d)
		if err != nil {
			return err
		}
		target := filepath.Join(dir, filepath.FromSlash(rest))
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		return os.WriteFile(target, out, 0o644)
	})
	return repos, err
}

func render(name, text string, d Data) ([]byte, error) {
	t, err := template.New(path.Base(name)).Delims("[[", "]]").Option("missingkey=error").Parse(text)
	if err != nil {
		return nil, fmt.Errorf("the template %s: %w", name, err)
	}
	var b bytes.Buffer
	if err := t.Execute(&b, d); err != nil {
		return nil, fmt.Errorf("the template %s: %w", name, err)
	}
	return b.Bytes(), nil
}
