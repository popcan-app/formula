package check

import (
	"maps"
	"path"
	"regexp"
	"slices"
	"strings"

	"github.com/popcan-app/formula/internal/repo"
)

const (
	Owner      = "popcan-app"
	modulePath = "github.com/" + Owner + "/"
)

var (
	publishStep  = regexp.MustCompile(`\b(?:npm|bun|pnpm|yarn)\s+publish\b|\bnpm\s+pack\b`)
	licenseFiles = []string{"LICENSE", "LICENSE.md", "LICENSE.txt", "LICENSE-MIT", "LICENSE-APACHE", "COPYING", "COPYING.md"}
	licenseText  = map[string][]string{
		"Apache-2.0": {"Apache License", "Version 2.0"},
		"MIT":        {"Permission is hereby granted"},
	}
	gitShorthand = regexp.MustCompile(`^[A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+(?:#.*)?$`)
)

func (c *ctx) checkPackages(m manifests) {
	for _, p := range m.packages {
		if !p.Private {
			c.add("PKG-PRIVATE", p.Rel, `lacks "private": true`)
		}
		if p.PublishConfig {
			c.add("PKG-PRIVATE", p.Rel, "has publishConfig")
		}
	}
	for _, wf := range c.workflows() {
		data, ok := c.read(wf)
		if !ok {
			continue
		}
		for i, line := range strings.Split(string(data), "\n") {
			if t := strings.TrimSpace(line); strings.HasPrefix(t, "#") {
				continue
			}
			if publishStep.MatchString(line) {
				c.addf("PKG-PRIVATE", wf, "line %d publishes a package", i+1)
			}
		}
	}
}

func (c *ctx) workflows() []string {
	var out []string
	for _, e := range c.r.Children(".github/workflows") {
		if x := ext(e.Path); x != ".yml" && x != ".yaml" {
			continue
		}
		if e.Kind != repo.File {
			c.add("REPO-READ", e.Path, "is not a regular file")
			continue
		}
		out = append(out, e.Path)
	}
	return out
}

func (c *ctx) checkLicense(m manifests) {
	if c.entry == nil {
		return
	}
	var present []string
	for _, f := range licenseFiles {
		if c.r.Kind(f) != repo.None {
			present = append(present, f)
		}
	}
	want := "UNLICENSED"
	if c.entry.Visibility == "private" {
		for _, f := range present {
			c.add("LIC-FILES", f, "a private repository carries no license file")
		}
	} else {
		want = c.entry.License
		c.checkPublicLicense(present)
	}
	for _, p := range m.packages {
		switch {
		case p.License == nil:
			c.addf("LIC-FILES", p.Rel, "lacks \"license\": %q", want)
		case *p.License != want:
			c.addf("LIC-FILES", p.Rel, "license is %q, want %q", *p.License, want)
		}
	}
}

func (c *ctx) checkPublicLicense(present []string) {
	main := ""
	for _, f := range []string{"LICENSE", "LICENSE.md", "LICENSE.txt"} {
		if slices.Contains(present, f) {
			main = f
			break
		}
	}
	if main == "" {
		c.addf("LIC-FILES", "LICENSE", "missing: a public repository carries the %s text", c.entry.License)
	} else if data, ok := c.read(main); ok {
		for _, marker := range licenseText[c.entry.License] {
			if !strings.Contains(string(data), marker) {
				c.addf("LIC-FILES", main, "does not read as the %s text (no %q)", c.entry.License, marker)
				break
			}
		}
	}
	if c.entry.Stack == "image" && c.r.Kind("NOTICE") != repo.File {
		c.add("LIC-FILES", "NOTICE", "missing: an image repository lists its third-party components and licences in NOTICE")
	}
}

func (c *ctx) sibling(where, name string) {
	if c.entry == nil || name == c.name {
		return
	}
	dep, ok := c.a.Registry.Repos[name]
	switch {
	case !ok:
		c.addf("DEP-DIRECTION", where, "depends on %s, which is not in the registry", name)
	case dep.Status == "retired":
		c.addf("DEP-DIRECTION", where, "depends on retired %s", name)
	case !slices.Contains(c.entry.Deps, name):
		c.addf("DEP-DIRECTION", where, "depends on %s, which the registry does not list in deps of %s", name, c.name)
	}
}

func moduleRepo(mod string) (string, bool) {
	rest, ok := strings.CutPrefix(mod, modulePath)
	if !ok {
		return "", false
	}
	name, _, _ := strings.Cut(rest, "/")
	return name, name != ""
}

func localPath(p string) bool {
	return strings.HasPrefix(p, "./") || strings.HasPrefix(p, "../") || strings.HasPrefix(p, "/") || p == "." || p == ".."
}

func (c *ctx) checkDeps(m manifests) {
	for _, g := range m.goMods {
		for _, r := range g.File.Require {
			if name, ok := moduleRepo(r.Mod.Path); ok {
				c.sibling(g.Rel, name)
			}
		}
		for _, r := range g.File.Replace {
			if name, ok := moduleRepo(r.New.Path); ok && !localPath(r.New.Path) {
				c.sibling(g.Rel, name)
			}
		}
	}
	for _, p := range m.packages {
		for _, key := range slices.Sorted(maps.Keys(p.Deps)) {
			_, dep, _ := strings.Cut(key, " ")
			c.npmDep(p, dep, p.Deps[key])
		}
	}
}

func (c *ctx) npmDep(p Package, dep, spec string) {
	where := p.Rel
	for _, proto := range []string{"workspace:", "catalog:", "npm:"} {
		if strings.HasPrefix(spec, proto) {
			return
		}
	}
	if owner, name, ok := gitRepo(spec); ok {
		if strings.EqualFold(owner, Owner) {
			c.sibling(where, name)
		}
		return
	}
	target, isPath := strings.CutPrefix(spec, "file:")
	if !isPath {
		target, isPath = strings.CutPrefix(spec, "link:")
		if isPath && !localPath(target) && !strings.Contains(target, "/") {
			c.addf("DEP-DIRECTION", where, "%s uses a bare link:%s, so no repository can be told", dep, target)
			return
		}
	}
	if !isPath {
		target, isPath = strings.CutPrefix(spec, "portal:")
	}
	if !isPath && localPath(spec) {
		target, isPath = spec, true
	}
	if !isPath {
		return
	}
	if strings.HasPrefix(target, "/") || strings.Contains(target, "\\") {
		c.addf("DEP-DIRECTION", where, "%s points outside the workspace (%s)", dep, spec)
		return
	}
	resolved := path.Join(p.Dir, target)
	if resolved != ".." && !strings.HasPrefix(resolved, "../") {
		c.symlinkedPath(where, dep, resolved)
		return
	}
	rest := strings.TrimPrefix(resolved, "../")
	name, _, _ := strings.Cut(rest, "/")
	if resolved == ".." || name == ".." || name == "" {
		c.addf("DEP-DIRECTION", where, "%s points outside the workspace (%s)", dep, spec)
		return
	}
	c.sibling(where, name)
}

func (c *ctx) symlinkedPath(where, dep, resolved string) {
	for p := resolved; p != "." && p != ""; p = path.Dir(p) {
		if c.r.Kind(p) == repo.Symlink {
			c.addf("DEP-DIRECTION", where, "%s goes through the symlink %s", dep, p)
			return
		}
	}
}

func gitRepo(spec string) (owner, name string, ok bool) {
	s := spec
	switch {
	case strings.HasPrefix(s, "github:"):
		s = strings.TrimPrefix(s, "github:")
	case strings.HasPrefix(s, "git@github.com:"):
		s = strings.TrimPrefix(s, "git@github.com:")
	case strings.HasPrefix(s, "git+"), strings.HasPrefix(s, "git://"), strings.HasPrefix(s, "https://"), strings.HasPrefix(s, "http://"), strings.HasPrefix(s, "ssh://"):
		s = strings.TrimPrefix(s, "git+")
		_, after, found := strings.Cut(s, "://")
		if !found {
			return "", "", false
		}
		host, rest, _ := strings.Cut(after, "/")
		if i := strings.LastIndexByte(host, '@'); i >= 0 {
			host = host[i+1:]
		}
		host, _, _ = strings.Cut(host, ":")
		switch strings.ToLower(host) {
		case "github.com", "www.github.com", "ssh.github.com":
		default:
			return "", "", true
		}
		s = rest
	case gitShorthand.MatchString(s) && !strings.HasPrefix(s, "@") && !localPath(s):
	default:
		return "", "", false
	}
	s, _, _ = strings.Cut(s, "#")
	owner, name, found := strings.Cut(s, "/")
	if !found {
		return "", "", true
	}
	name, _, _ = strings.Cut(name, "/")
	return owner, strings.TrimSuffix(name, ".git"), true
}

func (c *ctx) checkGoWork(m manifests) {
	if len(m.goMods) == 0 {
		return
	}
	data := []byte{}
	if c.r.Kind(".gitignore") == repo.File {
		data, _ = c.read(".gitignore")
	}
	for _, name := range []string{"go.work", "go.work.sum"} {
		if !hasLine(data, name) && !hasLine(data, "/"+name) {
			c.addf("GO-WORK", ".gitignore", "does not list %s", name)
		}
	}
	for _, g := range m.goMods {
		for _, r := range g.File.Replace {
			if localPath(r.New.Path) {
				c.addf("GO-WORK", g.Rel, "replaces %s with the local path %s", r.Old.Path, r.New.Path)
			}
		}
	}
}
