package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/popcan-app/formula/internal/check"
)

func run(t *testing.T, args ...string) (string, error) {
	t.Helper()
	var out, errOut bytes.Buffer
	cmd := newRoot(&out, &errOut)
	cmd.SetArgs(args)
	err := cmd.Execute()
	return out.String(), err
}

func TestCommands(t *testing.T) {
	empty := t.TempDir()
	tests := []struct {
		name    string
		args    []string
		wantErr error
		want    []string
	}{
		{"rules", []string{"rules"}, nil, []string{"<!-- formula-rules v3 -->", "## AGT"}},
		{"check fails on an empty repository", []string{"check", empty}, errFailed, []string{"error   RULES-COPY docs/RULES.md: missing", "fix: run formula sync", "warning CFG-MISSING (repository)"}},
		{"sync dry run", []string{"sync", "--dry-run", empty}, nil, []string{"create    docs/RULES.md", "dry run: nothing written"}},
		{"bad format", []string{"check", "--format", "xml", empty}, nil, nil},
		{"report", []string{"report", empty}, errFailed, []string{"REPO", "formula", "missing", "device", "not created"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out, err := run(t, tt.args...)
			if tt.name == "bad format" {
				if err == nil || !strings.Contains(err.Error(), "--format") {
					t.Fatalf("err = %v", err)
				}
				return
			}
			if !errors.Is(err, tt.wantErr) && (err != nil || tt.wantErr != nil) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}
			for _, w := range tt.want {
				if !strings.Contains(out, w) {
					t.Errorf("output lacks %q:\n%s", w, out)
				}
			}
		})
	}
	if _, err := os.Stat(filepath.Join(empty, "docs", "RULES.md")); err == nil {
		t.Fatal("dry run wrote a file")
	}
}

func TestCheckJSON(t *testing.T) {
	dir := t.TempDir()
	out, err := run(t, "check", "--format", "json", dir)
	if !errors.Is(err, errFailed) {
		t.Fatalf("err = %v", err)
	}
	var rep check.Report
	if err := json.Unmarshal([]byte(out), &rep); err != nil {
		t.Fatal(err)
	}
	if rep.Errors == 0 || rep.Repo != filepath.Base(dir) || len(rep.Findings) == 0 {
		t.Fatalf("report = %+v", rep)
	}
}

func TestSyncThenCheck(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "label")
	files := map[string]string{
		"formula.toml": "[repo]\nname = \"label\"\n",
		"AGENTS.md":    "# Agent guide\n\nRead [docs/RULES.md](docs/RULES.md) first.\n",
		"CLAUDE.md":    "@docs/RULES.md\n@AGENTS.md\n@AGENTS.local.md\n",
		"Makefile":     "check:\n\tformula check \"$(CURDIR)\"\n",
		"LICENSE":      "Apache License\nVersion 2.0, January 2004\n",
		"NOTICE":       "label\n" + check.ShieldNotice + "\n",

		".github/workflows/ci.yml": "on: pull_request\njobs:\n  cla:\n    steps:\n      - run: bash scripts/check-cla.sh\n",
	}
	for p, c := range files {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(dir, p)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, p), []byte(c), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := run(t, "sync", dir); err != nil {
		t.Fatal(err)
	}
	out, err := run(t, "check", dir)
	if err != nil {
		t.Fatalf("check after sync failed: %v\n%s", err, out)
	}
	if !strings.Contains(out, "0 errors, 0 warnings") {
		t.Errorf("output:\n%s", out)
	}
}
