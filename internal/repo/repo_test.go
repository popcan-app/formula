package repo

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func setup(t *testing.T) (string, string) {
	t.Helper()
	dir, outside := t.TempDir(), t.TempDir()
	files := map[string]string{
		"a.txt":                     "a",
		"sub/b.txt":                 "bb",
		"node_modules/x/index.js":   "x",
		"sub/node_modules/y.js":     "y",
		".git/config":               "c",
		"dist/out.js":               "d",
		"storybook-static/i.html":   "s",
		"pkg/testdata/fixture.go":   "f",
		"big.bin":                   strings.Repeat("z", 100),
		"deep/dist-not-skipped/c.x": "c",
		"internal/dist/d.go":        "d",
		"web/package.json":          "{}",
		"web/dist/app.js":           "w",
		"web/testdata/t.ts":         "t",
		"web/src/testdata/u.ts":     "u",
		"apps/x/storybook-static/i": "i",
		"apps/x/package.json":       "{}",
		".claude/worktrees/w/.git":  "gitdir: elsewhere",
		".claude/worktrees/w/y.go":  "y",
		"inner/.git/config":         "c",
		"inner/z.go":                "z",
	}
	for p, c := range files {
		full := filepath.Join(dir, p)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(c), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(outside, "secret"), []byte("s"), 0o644); err != nil {
		t.Fatal(err)
	}
	for link, target := range map[string]string{"link.txt": filepath.Join(outside, "secret"), "linkdir": outside, "sub/rel": "../a.txt"} {
		if err := os.Symlink(target, filepath.Join(dir, link)); err != nil {
			t.Fatal(err)
		}
	}
	return dir, outside
}

func TestWalk(t *testing.T) {
	dir, _ := setup(t)
	r, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	var files []string
	for _, f := range r.Files() {
		files = append(files, f.Path)
	}
	want := "a.txt apps/x/package.json big.bin deep/dist-not-skipped/c.x internal/dist/d.go sub/b.txt web/package.json web/src/testdata/u.ts web/testdata/t.ts"
	if got := strings.Join(files, " "); got != want {
		t.Errorf("files = %q, want %q", got, want)
	}
	tests := []struct {
		path string
		want Kind
	}{
		{".", Dir},
		{"a.txt", File},
		{"sub", Dir},
		{"link.txt", Symlink},
		{"linkdir", Symlink},
		{"sub/rel", Symlink},
		{"missing", None},
		{"node_modules", Dir},
		{"linkdir/secret", None},
	}
	for _, tt := range tests {
		if got := r.Kind(tt.path); got != tt.want {
			t.Errorf("Kind(%q) = %v, want %v", tt.path, got, tt.want)
		}
	}
	var problems []string
	for _, p := range r.Problems {
		problems = append(problems, p.Path+": "+p.Message)
	}
	if got, want := strings.Join(problems, "; "), "link.txt: is a symlink, not followed; linkdir: is a symlink, not followed; sub/rel: is a symlink, not followed"; got != want {
		t.Errorf("problems = %q, want %q", got, want)
	}
	var children []string
	for _, e := range r.Children("sub") {
		children = append(children, e.Path)
	}
	if got := strings.Join(children, " "); got != "sub/b.txt sub/rel" {
		t.Errorf("Children(sub) = %q", got)
	}
}

func TestRead(t *testing.T) {
	dir, _ := setup(t)
	r, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	tests := []struct {
		path  string
		limit int64
		err   string
	}{
		{"a.txt", 0, ""},
		{"big.bin", 100, ""},
		{"big.bin", 99, "larger than 99 bytes"},
		{"link.txt", 0, "is a symlink"},
		{"linkdir/secret", 0, "is a symlink"},
		{"sub/rel", 0, "is a symlink"},
		{"sub", 0, "not a regular file"},
		{"missing", 0, "no such file"},
		{"../escape", 0, "escape"},
	}
	for _, tt := range tests {
		_, err := r.Read(tt.path, tt.limit)
		switch {
		case tt.err == "" && err != nil:
			t.Errorf("Read(%q): %v", tt.path, err)
		case tt.err != "" && (err == nil || !strings.Contains(err.Error(), tt.err)):
			t.Errorf("Read(%q) err = %v, want %q", tt.path, err, tt.err)
		}
	}
}

func TestWalkLimits(t *testing.T) {
	dir := t.TempDir()
	p := dir
	for range MaxDepth + 2 {
		p = filepath.Join(p, "d")
	}
	if err := os.MkdirAll(p, 0o755); err != nil {
		t.Fatal(err)
	}
	r, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	if len(r.Problems) != 1 || !strings.Contains(r.Problems[0].Message, "deeper than") {
		t.Fatalf("problems = %v", r.Problems)
	}
}

func TestWriteFile(t *testing.T) {
	dir := t.TempDir()
	r, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	if err := r.WriteFile("scripts/x.sh", []byte("#!/bin/sh\n")); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(filepath.Join(dir, "scripts", "x.sh"))
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o755 {
		t.Errorf("mode = %v, want 0755", info.Mode().Perm())
	}
}

func TestOpenRefusesFile(t *testing.T) {
	f := filepath.Join(t.TempDir(), "f")
	if err := os.WriteFile(f, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Open(f); err == nil {
		t.Fatal("opened a file as a repository")
	}
}
