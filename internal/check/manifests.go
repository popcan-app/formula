package check

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"path"
	"slices"
	"strings"

	"golang.org/x/mod/modfile"

	"github.com/popcan-app/formula/internal/config"
	"github.com/popcan-app/formula/internal/repo"
)

const maxManifestBytes = 1 << 20

type Package struct {
	Rel           string
	Dir           string
	Private       bool
	PublishConfig bool
	License       *string
	Deps          map[string]string
	Workspaces    []string
}

type GoMod struct {
	Rel  string
	File *modfile.File
}

type manifests struct {
	packages   []Package
	workspaces []string
	goMods     []GoMod
}

func ParsePackage(data []byte) (Package, error) {
	var p Package
	if !config.IsText(data) {
		return p, errors.New("not UTF-8 text")
	}
	var raw map[string]json.RawMessage
	dec := json.NewDecoder(bytes.NewReader(data))
	if err := dec.Decode(&raw); err != nil {
		return p, fmt.Errorf("does not parse: %w", err)
	}
	if raw == nil {
		return p, errors.New("is not a JSON object")
	}
	if v, ok := raw["private"]; ok {
		if err := json.Unmarshal(v, &p.Private); err != nil {
			return p, errors.New("private is not a boolean")
		}
	}
	_, p.PublishConfig = raw["publishConfig"]
	if v, ok := raw["license"]; ok {
		var s string
		if err := json.Unmarshal(v, &s); err != nil {
			return p, errors.New("license is not a string")
		}
		p.License = &s
	}
	p.Deps = map[string]string{}
	for _, field := range []string{"dependencies", "devDependencies", "peerDependencies", "optionalDependencies"} {
		v, ok := raw[field]
		if !ok {
			continue
		}
		var m map[string]string
		if err := json.Unmarshal(v, &m); err != nil {
			return p, fmt.Errorf("%s is not a map of strings", field)
		}
		for name, spec := range m {
			p.Deps[field+" "+name] = spec
		}
	}
	if v, ok := raw["workspaces"]; ok {
		var list []string
		if err := json.Unmarshal(v, &list); err != nil {
			var obj struct {
				Packages []string `json:"packages"`
			}
			if err := json.Unmarshal(v, &obj); err != nil {
				return p, errors.New("workspaces is neither a list nor {packages: [...]}")
			}
			list = obj.Packages
		}
		if list == nil {
			list = []string{}
		}
		p.Workspaces = list
	}
	return p, nil
}

func (c *ctx) checkManifests() manifests {
	var m manifests
	if c.entry != nil && c.entry.Content() {
		return m
	}
	for _, e := range c.r.Entries() {
		base := path.Base(e.Path)
		if base != "package.json" && base != "go.mod" {
			continue
		}
		if e.Kind != repo.File {
			c.add("MOD-MANIFEST", e.Path, "is not a regular file (never followed)")
			continue
		}
		data, err := c.r.Read(e.Path, maxManifestBytes)
		if err != nil {
			c.addf("MOD-MANIFEST", e.Path, "cannot be read: %s", describe(err))
			continue
		}
		switch base {
		case "package.json":
			p, err := ParsePackage(data)
			if err != nil {
				c.add("MOD-MANIFEST", e.Path, err.Error())
				continue
			}
			p.Rel, p.Dir = e.Path, dirOf(e.Path)
			m.packages = append(m.packages, p)
		case "go.mod":
			f, err := modfile.Parse(e.Path, data, nil)
			if err != nil {
				c.addf("MOD-MANIFEST", e.Path, "does not parse: %s", firstLineOf([]byte(err.Error())))
				continue
			}
			m.goMods = append(m.goMods, GoMod{Rel: e.Path, File: f})
		}
	}
	m.workspaces = c.workspaceDirs(m.packages)
	return m
}

func (c *ctx) workspaceDirs(pkgs []Package) []string {
	i := slices.IndexFunc(pkgs, func(p Package) bool { return p.Rel == "package.json" })
	if i < 0 {
		return nil
	}
	root := pkgs[i]
	if root.Workspaces == nil {
		return []string{"."}
	}
	dirs := map[string]bool{}
	for _, pat := range root.Workspaces {
		clean := strings.TrimSuffix(strings.TrimPrefix(pat, "./"), "/")
		switch {
		case strings.HasSuffix(clean, "/*") && config.CleanRelPath(strings.TrimSuffix(clean, "/*")) && !strings.ContainsAny(strings.TrimSuffix(clean, "/*"), "*?[{!"):
			parent := strings.TrimSuffix(clean, "/*")
			for _, e := range c.r.Children(parent) {
				if e.Kind == repo.Dir && c.r.Kind(e.Path+"/package.json") == repo.File {
					dirs[e.Path] = true
				}
			}
		case config.CleanRelPath(clean) && !strings.ContainsAny(clean, "*?[{!"):
			if c.r.Kind(clean+"/package.json") != repo.File {
				c.addf("MOD-MANIFEST", "package.json", "workspace %q has no package.json", pat)
				continue
			}
			dirs[clean] = true
		default:
			c.addf("MOD-MANIFEST", "package.json", "workspace pattern %q is not an exact path or dir/*", pat)
		}
	}
	return slices.Sorted(maps.Keys(dirs))
}
