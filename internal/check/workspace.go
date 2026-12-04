package check

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
)

type RepoStatus struct {
	Name     string  `json:"name"`
	Status   string  `json:"status"`
	Stack    string  `json:"stack,omitempty"`
	State    string  `json:"state"`
	Errors   int     `json:"errors"`
	Warnings int     `json:"warnings"`
	Report   *Report `json:"report,omitempty"`
}

type WorkspaceReport struct {
	Dir   string       `json:"dir"`
	Repos []RepoStatus `json:"repos"`
}

func (w WorkspaceReport) Failed() bool {
	return slices.ContainsFunc(w.Repos, func(r RepoStatus) bool { return r.State == "failing" || r.State == "missing" })
}

func Workspace(dir string, a Assets) (WorkspaceReport, error) {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return WorkspaceReport{}, err
	}
	list, err := os.ReadDir(abs)
	if err != nil {
		return WorkspaceReport{}, err
	}
	w := WorkspaceReport{Dir: abs, Repos: []RepoStatus{}}
	seen := map[string]bool{}
	for _, de := range list {
		name := de.Name()
		if !de.IsDir() || strings.HasPrefix(name, ".") {
			continue
		}
		sub := filepath.Join(abs, name)
		_, registered := a.Registry.Repos[name]
		if _, err := os.Lstat(filepath.Join(sub, ConfigFile)); err != nil && !registered {
			continue
		}
		rep, err := Run(sub, a)
		if err != nil {
			return WorkspaceReport{}, err
		}
		seen[rep.Repo] = true
		st := RepoStatus{Name: rep.Repo, State: "passing", Errors: rep.Errors, Warnings: rep.Warnings, Report: &rep}
		if e, ok := a.Registry.Repos[rep.Repo]; ok {
			st.Status, st.Stack = e.Status, e.Stack
		} else {
			st.Status = "unregistered"
		}
		if rep.Errors > 0 {
			st.State = "failing"
		}
		w.Repos = append(w.Repos, st)
	}
	for _, name := range a.Registry.Names() {
		if seen[name] {
			continue
		}
		e := a.Registry.Repos[name]
		st := RepoStatus{Name: name, Status: e.Status, Stack: e.Stack, State: "not created"}
		if e.Status == "active" {
			st.State = "missing"
		}
		if e.Status == "retired" {
			st.State = "retired"
		}
		w.Repos = append(w.Repos, st)
	}
	slices.SortFunc(w.Repos, func(x, y RepoStatus) int { return strings.Compare(x.Name, y.Name) })
	return w, nil
}
