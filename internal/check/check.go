package check

import (
	"cmp"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/popcan-app/formula/internal/config"
	"github.com/popcan-app/formula/internal/repo"
)

const ConfigFile = "formula.toml"

type Finding struct {
	Check    string   `json:"check"`
	Severity Severity `json:"severity"`
	Path     string   `json:"path,omitempty"`
	Message  string   `json:"message"`
	Fix      string   `json:"fix,omitempty"`
	Reason   string   `json:"reason,omitempty"`
}

type Report struct {
	Repo     string    `json:"repo"`
	Dir      string    `json:"dir"`
	Findings []Finding `json:"findings"`
	Excused  []Finding `json:"excused"`
	Errors   int       `json:"errors"`
	Warnings int       `json:"warnings"`
}

type Assets struct {
	Rules        []byte
	Registry     config.Registry
	Shared       map[string][]byte
	Licenses     map[string][]byte
	Contributing map[string][]byte
}

type ctx struct {
	r        *repo.Repo
	a        Assets
	name     string
	cfg      config.Config
	cfgOK    bool
	entry    *config.Entry
	findings []Finding
}

func Run(dir string, a Assets) (Report, error) {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return Report{}, err
	}
	r, err := repo.Open(abs)
	if err != nil {
		return Report{}, err
	}
	defer r.Close()
	c := &ctx{r: r, a: a, name: filepath.Base(abs)}
	c.loadConfig()
	for _, p := range r.Problems {
		c.add("REPO-READ", p.Path, p.Message)
	}
	c.checkRules()
	c.checkAgents()
	c.checkShared()
	c.checkGate()
	pkgs := c.checkManifests()
	c.checkModules(pkgs)
	c.checkPackages(pkgs)
	c.checkLicense(pkgs)
	c.checkCLA()
	c.checkDeps(pkgs)
	c.checkGoWork(pkgs)
	c.checkImages()
	c.checkUnsafe()
	c.checkUI()
	c.checkA11y()
	return c.finish(abs), nil
}

func (c *ctx) add(id, p, msg string) {
	info, ok := Lookup(id)
	if !ok {
		info = Info{ID: id, Severity: Error}
	}
	c.findings = append(c.findings, Finding{Check: id, Severity: info.Severity, Path: p, Message: msg, Fix: info.Fix})
}

func (c *ctx) addf(id, p, format string, args ...any) { c.add(id, p, fmt.Sprintf(format, args...)) }

func (c *ctx) read(rel string) ([]byte, bool) {
	data, err := c.r.Read(rel, 0)
	if err != nil {
		c.addf("REPO-READ", rel, "cannot be read: %s", describe(err))
		return nil, false
	}
	return data, true
}

func describe(err error) string {
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return "missing"
	case errors.Is(err, repo.ErrNotRegular):
		return "not a regular file"
	}
	if pe, ok := errors.AsType[*fs.PathError](err); ok {
		return pe.Err.Error()
	}
	return err.Error()
}

func (c *ctx) loadConfig() {
	switch c.r.Kind(ConfigFile) {
	case repo.None:
		c.add("CFG-MISSING", "", "no formula.toml; checked as "+c.name+" with every default")
		c.lookupEntry()
		return
	case repo.File:
	default:
		c.add("CFG-INVALID", ConfigFile, "is not a regular file")
		c.lookupEntry()
		return
	}
	data, err := c.r.Read(ConfigFile, config.MaxConfigBytes)
	if err != nil {
		c.addf("CFG-INVALID", ConfigFile, "cannot be read: %s", describe(err))
		c.lookupEntry()
		return
	}
	cfg, err := config.Parse(data)
	if err != nil {
		c.add("CFG-INVALID", ConfigFile, err.Error())
		c.lookupEntry()
		return
	}
	c.cfg, c.cfgOK, c.name = cfg, true, cfg.Repo.Name
	kept := cfg.Allow[:0:0]
	for _, al := range cfg.Allow {
		switch {
		case !knownID(al.Check):
			c.addf("CFG-INVALID", ConfigFile, "[[allow]] names unknown check %q", al.Check)
		case !Excusable(al.Check):
			c.addf("CFG-INVALID", ConfigFile, "[[allow]] cannot excuse %s", al.Check)
		default:
			kept = append(kept, al)
		}
	}
	c.cfg.Allow = kept
	if !c.lookupEntry() {
		c.addf("CFG-INVALID", ConfigFile, "repository %q is not in the registry", c.name)
	}
}

func knownID(id string) bool {
	_, ok := Lookup(id)
	return ok
}

func (c *ctx) lookupEntry() bool {
	e, ok := c.a.Registry.Repos[c.name]
	if ok {
		c.entry = &e
	}
	return ok
}

func (c *ctx) hasGo() bool { return c.r.Kind("go.mod") == repo.File }

func (c *ctx) fuzzEnabled() bool { return c.cfg.FuzzEnabled(c.hasGo()) }

func (c *ctx) finish(dir string) Report {
	rep := Report{Repo: c.name, Dir: dir, Findings: []Finding{}, Excused: []Finding{}}
	used := make([]bool, len(c.cfg.Allow))
	for _, f := range c.findings {
		idx := -1
		if Excusable(f.Check) {
			idx = slices.IndexFunc(c.cfg.Allow, func(a config.Allow) bool { return a.Check == f.Check && covers(a.Path, f.Path) })
		}
		if idx >= 0 {
			used[idx] = true
			f.Reason = c.cfg.Allow[idx].Reason
			rep.Excused = append(rep.Excused, f)
			continue
		}
		rep.Findings = append(rep.Findings, f)
	}
	for i, u := range used {
		if !u {
			a := c.cfg.Allow[i]
			info, _ := Lookup("CFG-UNUSED-ALLOW")
			rep.Findings = append(rep.Findings, Finding{
				Check: info.ID, Severity: info.Severity, Path: ConfigFile, Fix: info.Fix,
				Message: fmt.Sprintf("[[allow]] %s at %q covered no finding", a.Check, a.Path),
			})
		}
	}
	rep.Findings = sortFindings(rep.Findings)
	rep.Excused = sortFindings(rep.Excused)
	for _, f := range rep.Findings {
		if f.Severity == Error {
			rep.Errors++
		} else {
			rep.Warnings++
		}
	}
	return rep
}

func covers(allow, p string) bool {
	if allow == "." {
		return true
	}
	if p == "" {
		return false
	}
	return p == allow || strings.HasPrefix(p, allow+"/")
}

func sortFindings(fs []Finding) []Finding {
	slices.SortStableFunc(fs, func(a, b Finding) int {
		return cmp.Or(
			cmp.Compare(rank(a.Severity), rank(b.Severity)),
			strings.Compare(a.Check, b.Check),
			strings.Compare(a.Path, b.Path),
			strings.Compare(a.Message, b.Message),
		)
	})
	return slices.Compact(fs)
}

func rank(s Severity) int {
	if s == Error {
		return 0
	}
	return 1
}

func dirOf(rel string) string {
	d := path.Dir(rel)
	if d == "" {
		return "."
	}
	return d
}

func lineOf(src []byte, off int) int {
	return 1 + strings.Count(string(src[:off]), "\n")
}
