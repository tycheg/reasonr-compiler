// Package docs holds the documentation the compiler carries with it: the
// language's cheat sheet and the pack for agents, which reasonr docs prints
// for the version installed (plan 0039, §7).
package docs

import (
	"embed"
	"io/fs"
	"strings"
)

//go:embed cheatsheet.md agents/*.md
var files embed.FS

// Topic is a page of the pack.
type Topic struct {
	Name    string // the name reasonr docs takes: rules, recipes
	Title   string // the page's first heading
	Summary string // its first paragraph's first sentence
	Text    string
}

// order is the reading order of the pack.
var order = []struct{ name, file string }{
	{"loop", "agents/loop.md"},
	{"rules", "agents/rules.md"},
	{"recipes", "agents/recipes.md"},
	{"process", "agents/process.md"},
	{"cheatsheet", "cheatsheet.md"},
}

// Topics returns the pack's pages in reading order.
func Topics() []Topic {
	var out []Topic
	for _, o := range order {
		data, err := fs.ReadFile(files, o.file)
		if err != nil {
			panic("docs: " + err.Error())
		}
		out = append(out, topic(o.name, string(data)))
	}
	return out
}

// Lookup returns the named page.
func Lookup(name string) (Topic, bool) {
	for _, t := range Topics() {
		if t.Name == name {
			return t, true
		}
	}
	return Topic{}, false
}

func topic(name, text string) Topic {
	t := Topic{Name: name, Text: text}
	para := false
	for _, line := range strings.Split(text, "\n") {
		switch {
		case t.Title == "" && strings.HasPrefix(line, "# "):
			t.Title = strings.TrimPrefix(line, "# ")
		case t.Title != "" && !para && strings.TrimSpace(line) != "" && !strings.HasPrefix(line, "<!--"):
			para = true
			s := line
			if i := strings.Index(s, ". "); i >= 0 {
				s = s[:i+1]
			}
			t.Summary = s
		}
		if para {
			break
		}
	}
	return t
}
