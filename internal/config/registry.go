package config

import (
	"bytes"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/BurntSushi/toml"
)

type Entry struct {
	Name       string   `toml:"-"`
	Status     string   `toml:"status"`
	Stack      string   `toml:"stack"`
	Visibility string   `toml:"visibility"`
	License    string   `toml:"license"`
	GPL        []string `toml:"gpl"`
	Deps       []string `toml:"deps"`
	Becomes    string   `toml:"becomes"`
}

type Registry struct {
	Repos map[string]Entry
}

const (
	Apache = "Apache-2.0"
	Shield = "LicenseRef-PolyForm-Shield-1.0.0"
	GPL    = "GPL-3.0-only"
)

var (
	statuses     = []string{"active", "planned", "retired"}
	stacks       = []string{"go", "ts", "go+ts", "image", "android", "content"}
	visibilities = []string{"private", "public"}
	licenses     = []string{Apache, Shield, GPL}
)

func (e Entry) HasGo() bool { return e.Stack == "go" || e.Stack == "go+ts" }
func (e Entry) HasTS() bool { return e.Stack == "ts" || e.Stack == "go+ts" }

func (e Entry) Content() bool { return e.Stack == "content" }

func (e Entry) Public() bool { return e.Visibility == "public" }

func (e Entry) HasGPL() bool { return e.License == GPL || len(e.GPL) > 0 }

func (e Entry) PackageLicense() string {
	switch {
	case !e.Public():
		return "UNLICENSED"
	case e.License == Shield:
		return "SEE LICENSE IN LICENSE"
	}
	return e.License
}

func ParseRegistry(data []byte) (Registry, error) {
	var raw struct {
		Repos map[string]Entry `toml:"repos"`
	}
	md, err := toml.NewDecoder(bytes.NewReader(data)).Decode(&raw)
	if err != nil {
		return Registry{}, fmt.Errorf("registry does not parse: %s", firstLine(err.Error()))
	}
	if undecoded := md.Undecoded(); len(undecoded) > 0 {
		return Registry{}, fmt.Errorf("registry has unknown fields: %s", undecoded[0].String())
	}
	if len(raw.Repos) == 0 {
		return Registry{}, errors.New("registry lists no repositories")
	}
	r := Registry{Repos: map[string]Entry{}}
	for name, e := range raw.Repos {
		e.Name = name
		r.Repos[name] = e
	}
	if err := r.validate(); err != nil {
		return Registry{}, err
	}
	return r, nil
}

func (r Registry) Names() []string {
	names := make([]string, 0, len(r.Repos))
	for n := range r.Repos {
		names = append(names, n)
	}
	slices.Sort(names)
	return names
}

func (r Registry) validate() error {
	for _, name := range r.Names() {
		e := r.Repos[name]
		switch {
		case !ValidName(name):
			return fmt.Errorf("registry: %q is not a valid repository name", name)
		case !slices.Contains(statuses, e.Status):
			return fmt.Errorf("registry: %s: status must be one of %s", name, strings.Join(statuses, ", "))
		case !slices.Contains(stacks, e.Stack):
			return fmt.Errorf("registry: %s: stack must be one of %s", name, strings.Join(stacks, ", "))
		case !slices.Contains(visibilities, e.Visibility):
			return fmt.Errorf("registry: %s: visibility must be private or public", name)
		case e.Visibility == "public" && e.License == "":
			return fmt.Errorf("registry: %s: a public repository needs a license", name)
		case e.Visibility == "private" && e.License != "":
			return fmt.Errorf("registry: %s: a private repository has no license", name)
		case e.Visibility == "public" && !slices.Contains(licenses, e.License):
			return fmt.Errorf("registry: %s: license must be one of %s", name, strings.Join(licenses, ", "))
		case e.Becomes != "" && !ValidName(e.Becomes):
			return fmt.Errorf("registry: %s: becomes is not a valid name", name)
		case len(e.GPL) > 0 && e.License != Apache:
			return fmt.Errorf("registry: %s: gpl folders are only for a public repository under %s", name, Apache)
		}
		for i, folder := range e.GPL {
			switch {
			case !ValidName(folder):
				return fmt.Errorf("registry: %s: gpl: %q is not a folder of the root", name, folder)
			case slices.Contains(e.GPL[:i], folder):
				return fmt.Errorf("registry: %s: gpl lists %s twice", name, folder)
			}
		}
		seen := map[string]bool{}
		for _, d := range e.Deps {
			dep, ok := r.Repos[d]
			switch {
			case d == name:
				return fmt.Errorf("registry: %s depends on itself", name)
			case !ok:
				return fmt.Errorf("registry: %s depends on unknown %s", name, d)
			case dep.Status == "retired" && e.Status != "retired":
				return fmt.Errorf("registry: %s depends on retired %s", name, d)
			case dep.License == GPL:
				return fmt.Errorf("registry: %s depends on %s, which is %s and never a dependency", name, d, GPL)
			case dep.HasGPL():
				return fmt.Errorf("registry: %s depends on %s, which holds a GPL program and is never a dependency", name, d)
			case e.HasGPL() && dep.License != Apache:
				return fmt.Errorf("registry: %s holds GPL code and depends on %s, which is not %s", name, d, Apache)
			case seen[d]:
				return fmt.Errorf("registry: %s lists %s twice", name, d)
			}
			seen[d] = true
		}
	}
	if cycle := r.cycle(); cycle != "" {
		return fmt.Errorf("registry: dependency cycle %s", cycle)
	}
	return nil
}

func (r Registry) cycle() string {
	const (
		white = iota
		grey
		black
	)
	color := map[string]int{}
	var stack []string
	var visit func(string) string
	visit = func(n string) string {
		color[n] = grey
		stack = append(stack, n)
		deps := slices.Clone(r.Repos[n].Deps)
		slices.Sort(deps)
		for _, d := range deps {
			switch color[d] {
			case grey:
				i := slices.Index(stack, d)
				return strings.Join(append(slices.Clone(stack[i:]), d), " -> ")
			case white:
				if c := visit(d); c != "" {
					return c
				}
			}
		}
		stack = stack[:len(stack)-1]
		color[n] = black
		return ""
	}
	for _, n := range r.Names() {
		if color[n] == white {
			if c := visit(n); c != "" {
				return c
			}
		}
	}
	return ""
}
