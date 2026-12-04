package check

import (
	"fmt"
	"io/fs"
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
	Note     string  `json:"note,omitempty"`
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
		if strings.HasPrefix(name, ".") {
			continue
		}
		e, registered := a.Registry.Repos[name]
		st := RepoStatus{Name: name, Status: "unregistered", State: "failing"}
		if registered {
			st.Status, st.Stack = e.Status, e.Stack
			seen[name] = true
		}
		sub := filepath.Join(abs, name)
		if de.Type()&fs.ModeSymlink != 0 {
			st.Note = "symlink, not followed"
			w.Repos = append(w.Repos, st)
			continue
		}
		if !de.IsDir() {
			continue
		}
		_, cfgErr := os.Lstat(filepath.Join(sub, ConfigFile))
		_, gitErr := os.Lstat(filepath.Join(sub, ".git"))
		if !registered && cfgErr != nil {
			if gitErr == nil {
				st.Note = "a repository the registry does not list"
				w.Repos = append(w.Repos, st)
			}
			continue
		}
		rep, err := Run(sub, a)
		if err != nil {
			return WorkspaceReport{}, err
		}
		st.Errors, st.Warnings, st.Report = rep.Errors, rep.Warnings, &rep
		switch {
		case rep.Repo != name:
			st.Note = fmt.Sprintf("formula.toml names %s, directory is %s", rep.Repo, name)
		case registered && rep.Errors == 0:
			st.State = "passing"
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
