package check

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/popcan-app/formula/internal/config"
)

var update = flag.Bool("update", false, "rewrite the golden files in testdata")

func testAssets(t *testing.T) Assets {
	t.Helper()
	read := func(p string) []byte {
		data, err := os.ReadFile(filepath.Join("testdata", p))
		if err != nil {
			t.Fatal(err)
		}
		return data
	}
	reg, err := config.ParseRegistry(read("registry.toml"))
	if err != nil {
		t.Fatal(err)
	}
	shared := map[string][]byte{}
	for _, n := range []string{"check-cla.sh", "check-fast.sh", "fuzz.sh", "siblings-refs.sh"} {
		shared[n] = read("shared/" + n)
	}
	return Assets{
		Rules:        read("rules.md"),
		Registry:     reg,
		Shared:       shared,
		Licenses:     map[string][]byte{config.Apache: read("licenses/apache.txt"), config.Shield: read("licenses/shield.md"), config.GPL: read("licenses/gpl.txt")},
		Contributing: map[string][]byte{"CLA.md": read("contributing/CLA.md"), "CONTRIBUTING.md": read("contributing/CONTRIBUTING.md")},
	}
}

func render(rep Report) string {
	var b strings.Builder
	fmt.Fprintf(&b, "repo %s: %d errors, %d warnings\n", rep.Repo, rep.Errors, rep.Warnings)
	for _, f := range rep.Findings {
		fmt.Fprintf(&b, "%s %s %s: %s\n", f.Severity, f.Check, f.Path, f.Message)
	}
	for _, f := range rep.Excused {
		fmt.Fprintf(&b, "excused %s %s: %s (%s)\n", f.Check, f.Path, f.Message, f.Reason)
	}
	return b.String()
}

func TestRepos(t *testing.T) {
	a := testAssets(t)
	tests := []struct {
		dir        string
		repo       string
		wantErrors bool
	}{
		{"good-go", "goodgo", false},
		{"bad-go", "badgo", true},
		{"good-ts", "goodts", false},
		{"bad-ts", "badts", true},
		{"allow", "allowed", true},
		{"image", "img", true},
		{"good-shield", "goodshield", false},
		{"bad-shield", "badshield", true},
		{"good-gpl", "goodgpl", false},
		{"bad-gpl", "badgpl", true},
		{"content", "content", false},
		{"invalid", "invalid", true},
		{"unnamed", "unnamed", false},
		{"walk", "walk", true},
	}
	for _, tt := range tests {
		t.Run(tt.dir, func(t *testing.T) {
			rep, err := Run(filepath.Join("testdata", "repos", tt.dir), a)
			if err != nil {
				t.Fatal(err)
			}
			if rep.Repo != tt.repo {
				t.Errorf("repo = %q, want %q", rep.Repo, tt.repo)
			}
			if (rep.Errors > 0) != tt.wantErrors {
				t.Errorf("errors = %d, want errors: %v", rep.Errors, tt.wantErrors)
			}
			got := render(rep)
			golden := filepath.Join("testdata", "repos", tt.dir+".golden")
			if *update {
				if err := os.WriteFile(golden, []byte(got), 0o644); err != nil {
					t.Fatal(err)
				}
				return
			}
			want, err := os.ReadFile(golden)
			if err != nil {
				t.Fatalf("%v (run go test -update)", err)
			}
			if got != string(want) {
				t.Errorf("findings differ from %s (go test -update rewrites it)\ngot:\n%s\nwant:\n%s", golden, got, want)
			}
		})
	}
}

func TestSymlinksAreNeverFollowed(t *testing.T) {
	a := testAssets(t)
	dir := t.TempDir()
	outside := t.TempDir()
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	must(os.WriteFile(filepath.Join(outside, "RULES.md"), a.Rules, 0o644))
	must(os.WriteFile(filepath.Join(outside, "package.json"), []byte(`{"private": true}`), 0o644))
	must(os.MkdirAll(filepath.Join(dir, "docs"), 0o755))
	must(os.Symlink(filepath.Join(outside, "RULES.md"), filepath.Join(dir, "docs", "RULES.md")))
	must(os.Symlink(filepath.Join(outside, "package.json"), filepath.Join(dir, "package.json")))
	must(os.Symlink(outside, filepath.Join(dir, "linked")))
	must(os.MkdirAll(filepath.Join(dir, "node_modules", "x"), 0o755))
	must(os.WriteFile(filepath.Join(dir, "node_modules", "x", "package.json"), []byte(`{}`), 0o644))
	rep, err := Run(dir, a)
	if err != nil {
		t.Fatal(err)
	}
	got := render(rep)
	for _, want := range []string{
		"error RULES-COPY docs/RULES.md: is not a regular file (never followed)",
		"error MOD-MANIFEST package.json: is not a regular file (never followed)",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in\n%s", want, got)
		}
	}
	if strings.Contains(got, "node_modules") || strings.Contains(got, "linked/") {
		t.Errorf("walked into a skipped directory or a symlink:\n%s", got)
	}
}

func TestCovers(t *testing.T) {
	tests := []struct {
		allow, path string
		want        bool
	}{
		{".", "", true},
		{".", "a/b", true},
		{"a", "", false},
		{"a", "a", true},
		{"a", "a/b", true},
		{"a", "ab", false},
		{"a/b", "a", false},
	}
	for _, tt := range tests {
		if got := covers(tt.allow, tt.path); got != tt.want {
			t.Errorf("covers(%q, %q) = %v, want %v", tt.allow, tt.path, got, tt.want)
		}
	}
}

func TestCatalog(t *testing.T) {
	seen := map[string]bool{}
	for _, c := range Catalog {
		if seen[c.ID] {
			t.Errorf("%s listed twice", c.ID)
		}
		seen[c.ID] = true
		if c.Fix == "" || len(c.Rules) == 0 {
			t.Errorf("%s lacks a fix or rules", c.ID)
		}
	}
	for _, id := range notExcusable {
		if !seen[id] || Excusable(id) {
			t.Errorf("%s must be a known, non-excusable check", id)
		}
	}
}

func TestWorkspace(t *testing.T) {
	a := testAssets(t)
	dir := t.TempDir()
	for p, c := range map[string]string{"foo/formula.toml": "[repo]\nname = \"label\"\n", "dev/.git/HEAD": "ref", "notes/a.txt": "a"} {
		full := filepath.Join(dir, p)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(c), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink(filepath.Join(dir, "foo"), filepath.Join(dir, "goodts")); err != nil {
		t.Fatal(err)
	}
	w, err := Workspace(dir, a)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]string{}
	for _, r := range w.Repos {
		got[r.Name] = r.Status + " " + r.State + " " + r.Note
	}
	want := map[string]string{
		"dev":    "unregistered failing a repository the registry does not list",
		"foo":    "unregistered failing formula.toml names label, directory is foo",
		"goodts": "active failing symlink, not followed",
		"label":  "active missing ",
	}
	for name, w := range want {
		if got[name] != w {
			t.Errorf("%s = %q, want %q", name, got[name], w)
		}
	}
	if _, ok := got["notes"]; ok {
		t.Errorf("notes listed: %q", got["notes"])
	}
	if !w.Failed() {
		t.Error("workspace passes")
	}
}
