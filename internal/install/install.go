package install

import (
	"bytes"
	"errors"
	"fmt"
	"maps"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/popcan-app/formula/internal/check"
	"github.com/popcan-app/formula/internal/config"
	"github.com/popcan-app/formula/internal/repo"
)

type Action string

const (
	Create    Action = "create"
	Update    Action = "update"
	Unchanged Action = "unchanged"
)

type Write struct {
	Path   string `json:"path"`
	Action Action `json:"action"`
	data   []byte
}

type Plan struct {
	Repo   string   `json:"repo"`
	Dir    string   `json:"dir"`
	Writes []Write  `json:"writes"`
	Notes  []string `json:"notes"`
}

func Make(dir string, a check.Assets) (Plan, error) {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return Plan{}, err
	}
	r, err := repo.Open(abs)
	if err != nil {
		return Plan{}, err
	}
	defer r.Close()
	p := Plan{Repo: filepath.Base(abs), Dir: abs, Writes: []Write{}, Notes: []string{}}
	cfg := config.Config{}
	if data, err := r.Read(check.ConfigFile, config.MaxConfigBytes); err == nil {
		if parsed, err := config.Parse(data); err == nil {
			cfg, p.Repo = parsed, parsed.Repo.Name
		} else {
			p.Notes = append(p.Notes, "formula.toml is invalid ("+err.Error()+"); using defaults")
		}
	} else {
		p.Notes = append(p.Notes, "no formula.toml; copy templates/formula.toml and set [repo] name")
	}
	entry, ok := a.Registry.Repos[p.Repo]
	if !ok {
		p.Notes = append(p.Notes, fmt.Sprintf("%q is not in the registry; add it to formula's registry.toml", p.Repo))
	}
	targets := map[string][]byte{check.RulesPath: a.Rules}
	if entry.Public() {
		maps.Copy(targets, check.LicenseFiles(entry, a))
		maps.Copy(targets, a.Contributing)
	}
	for _, name := range Scripts(r, cfg, entry, a) {
		targets["scripts/"+name] = a.Shared[name]
	}
	var bad []string
	for _, rel := range slices.Sorted(maps.Keys(targets)) {
		action, err := classify(r, rel, targets[rel])
		if err != nil {
			bad = append(bad, rel+": "+err.Error())
			continue
		}
		p.Writes = append(p.Writes, Write{Path: rel, Action: action, data: targets[rel]})
	}
	if len(bad) > 0 {
		return Plan{}, errors.New("refusing to sync: " + strings.Join(bad, "; "))
	}
	if entry.License == config.Shield {
		if notice, err := r.Read("NOTICE", 0); err != nil || !check.HasShieldNotice(notice) {
			p.Notes = append(p.Notes, "NOTICE: add these two lines, and no other with their prefixes:\n"+check.ShieldNotice)
		}
	}
	p.Notes = append(p.Notes, agentNotes(r)...)
	return p, nil
}

func Scripts(r *repo.Repo, cfg config.Config, entry config.Entry, a check.Assets) []string {
	hasGo := r.Kind("go.mod") == repo.File
	hasTS := r.Kind("package.json") == repo.File
	want := map[string]bool{}
	if hasGo || hasTS {
		want["check-fast.sh"] = true
	}
	if hasGo && cfg.FuzzEnabled(true) {
		want["fuzz.sh"] = true
	}
	if r.Kind("siblings.toml") != repo.None {
		want["siblings-refs.sh"] = true
	}
	if entry.Public() {
		want["check-cla.sh"] = true
	}
	for name := range a.Shared {
		if r.Kind("scripts/"+name) != repo.None {
			want[name] = true
		}
	}
	var out []string
	for _, name := range slices.Sorted(maps.Keys(want)) {
		if _, ok := a.Shared[name]; ok {
			out = append(out, name)
		}
	}
	return out
}

func classify(r *repo.Repo, rel string, want []byte) (Action, error) {
	for p := path.Dir(rel); p != "." && p != ""; p = path.Dir(p) {
		switch r.Kind(p) {
		case repo.None, repo.Dir:
		default:
			return "", fmt.Errorf("%s is not a directory", p)
		}
	}
	switch r.Kind(rel) {
	case repo.None:
		return Create, nil
	case repo.File:
	default:
		return "", errors.New("not a regular file")
	}
	got, err := r.Read(rel, 0)
	if err != nil {
		return "", err
	}
	if bytes.Equal(got, want) {
		return Unchanged, nil
	}
	return Update, nil
}

func agentNotes(r *repo.Repo) []string {
	var notes []string
	agents, err := r.Read("AGENTS.md", 0)
	if err != nil || !strings.Contains(check.FirstParagraph(string(agents)), check.RulesPath) {
		notes = append(notes, "AGENTS.md: start the first paragraph with: Read [docs/RULES.md](docs/RULES.md) first.")
	}
	claude, err := r.Read("CLAUDE.md", 0)
	for _, l := range append(slices.Clone(check.ClaudeLines), "@AGENTS.local.md") {
		if err != nil || !bytes.Contains(claude, []byte(l)) {
			notes = append(notes, "CLAUDE.md: add the line "+l)
		}
	}
	return notes
}

func (p Plan) Apply() error {
	r, err := repo.Open(p.Dir)
	if err != nil {
		return err
	}
	defer r.Close()
	for _, w := range p.Writes {
		if w.Action == Unchanged {
			continue
		}
		if err := r.WriteFile(w.Path, w.data); err != nil {
			return fmt.Errorf("%s: %w", w.Path, err)
		}
	}
	return nil
}
