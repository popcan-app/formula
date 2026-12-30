package install

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/popcan-app/formula/internal/check"
	"github.com/popcan-app/formula/internal/config"
)

func assets(t *testing.T) check.Assets {
	t.Helper()
	reg, err := config.ParseRegistry([]byte("[repos.demo]\nstatus = \"active\"\nstack = \"go\"\nvisibility = \"private\"\n" +
		"[repos.open]\nstatus = \"active\"\nstack = \"go\"\nvisibility = \"public\"\nlicense = \"Apache-2.0\"\n" +
		"[repos.shield]\nstatus = \"active\"\nstack = \"go\"\nvisibility = \"public\"\nlicense = \"LicenseRef-PolyForm-Shield-1.0.0\"\n" +
		"[repos.copyleft]\nstatus = \"active\"\nstack = \"android\"\nvisibility = \"public\"\nlicense = \"GPL-3.0-only\"\n" +
		"[repos.mixed]\nstatus = \"active\"\nstack = \"image\"\nvisibility = \"public\"\nlicense = \"Apache-2.0\"\ngpl = [\"speak\"]\n"))
	if err != nil {
		t.Fatal(err)
	}
	return check.Assets{
		Rules:        []byte("<!-- formula-rules v1 -->\n"),
		Registry:     reg,
		Shared:       map[string][]byte{"check-cla.sh": []byte("cla\n"), "check-fast.sh": []byte("fast\n"), "fuzz.sh": []byte("fuzz\n"), "siblings-refs.sh": []byte("refs\n")},
		Licenses:     map[string][]byte{config.Apache: []byte("apache\n"), config.Shield: []byte("shield\n"), config.GPL: []byte("gpl\n")},
		Contributing: map[string][]byte{"CLA.md": []byte("agreement\n"), "CONTRIBUTING.md": []byte("how\n")},
	}
}

func write(t *testing.T, dir string, files map[string]string) {
	t.Helper()
	for p, c := range files {
		full := filepath.Join(dir, p)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(c), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func summary(p Plan) string {
	var parts []string
	for _, w := range p.Writes {
		parts = append(parts, string(w.Action)+" "+w.Path)
	}
	return strings.Join(parts, ", ")
}

func TestMake(t *testing.T) {
	tests := []struct {
		name  string
		files map[string]string
		want  string
		notes []string
	}{
		{
			"empty repository",
			map[string]string{},
			"create docs/RULES.md",
			[]string{"no formula.toml", "\"empty repository\" is not in the registry", "AGENTS.md: start", "CLAUDE.md: add the line @docs/RULES.md"},
		},
		{
			"go repository",
			map[string]string{"formula.toml": "[repo]\nname = \"demo\"\n", "go.mod": "module x\n", "docs/RULES.md": "<!-- formula-rules v1 -->\n", "scripts/fuzz.sh": "old\n"},
			"unchanged docs/RULES.md, create scripts/check-fast.sh, update scripts/fuzz.sh",
			nil,
		},
		{
			"fuzz off, siblings, ts",
			map[string]string{"formula.toml": "[repo]\nname = \"demo\"\n[checks]\nfuzz = false\n", "go.mod": "module x\n", "package.json": "{}", "siblings.toml": "[siblings]\n"},
			"create docs/RULES.md, create scripts/check-fast.sh, create scripts/siblings-refs.sh",
			nil,
		},
		{
			"existing copy kept in sync",
			map[string]string{"formula.toml": "[repo]\nname = \"demo\"\n", "scripts/fuzz.sh": "fuzz\n", "AGENTS.md": "# A\n\nRead docs/RULES.md.\n", "CLAUDE.md": "@docs/RULES.md\n@AGENTS.md\n@AGENTS.local.md\n"},
			"create docs/RULES.md, unchanged scripts/fuzz.sh",
			nil,
		},
		{
			"public under apache",
			map[string]string{"formula.toml": "[repo]\nname = \"open\"\n", "LICENSE": "apache\n"},
			"create CLA.md, create CONTRIBUTING.md, unchanged LICENSE, create docs/RULES.md, create scripts/check-cla.sh",
			nil,
		},
		{
			"relicensed to shield",
			map[string]string{"formula.toml": "[repo]\nname = \"shield\"\n", "LICENSE": "apache\n", "CLA.md": "agreement\n"},
			"unchanged CLA.md, create CONTRIBUTING.md, update LICENSE, create LICENSES/Apache-2.0.txt, create docs/RULES.md, create scripts/check-cla.sh",
			[]string{check.ShieldNotice},
		},
		{
			"public with a gpl folder",
			map[string]string{"formula.toml": "[repo]\nname = \"mixed\"\n", "speak/LICENSE": "old\n"},
			"create CLA.md, create CONTRIBUTING.md, create LICENSE, create docs/RULES.md, create scripts/check-cla.sh, update speak/LICENSE",
			nil,
		},
		{
			"public under gpl",
			map[string]string{"formula.toml": "[repo]\nname = \"copyleft\"\n"},
			"create CLA.md, create CONTRIBUTING.md, create LICENSE, create LICENSES/Apache-2.0.txt, create docs/RULES.md, create scripts/check-cla.sh",
			nil,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := filepath.Join(t.TempDir(), tt.name)
			write(t, dir, tt.files)
			if err := os.MkdirAll(dir, 0o755); err != nil {
				t.Fatal(err)
			}
			p, err := Make(dir, assets(t))
			if err != nil {
				t.Fatal(err)
			}
			if got := summary(p); got != tt.want {
				t.Errorf("plan = %q, want %q", got, tt.want)
			}
			notes := strings.Join(p.Notes, "\n")
			for _, n := range tt.notes {
				if !strings.Contains(notes, n) {
					t.Errorf("notes lack %q:\n%s", n, notes)
				}
			}
			if tt.notes == nil && strings.Contains(notes, "AGENTS.md") && tt.name == "existing copy kept in sync" {
				t.Errorf("unexpected agent notes:\n%s", notes)
			}
		})
	}
}

func TestApply(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, map[string]string{"formula.toml": "[repo]\nname = \"demo\"\n", "go.mod": "module x\n"})
	p, err := Make(dir, assets(t))
	if err != nil {
		t.Fatal(err)
	}
	if err := p.Apply(); err != nil {
		t.Fatal(err)
	}
	for rel, want := range map[string]string{"docs/RULES.md": "<!-- formula-rules v1 -->\n", "scripts/fuzz.sh": "fuzz\n", "scripts/check-fast.sh": "fast\n"} {
		got, err := os.ReadFile(filepath.Join(dir, rel))
		if err != nil || string(got) != want {
			t.Errorf("%s = %q, %v", rel, got, err)
		}
	}
	again, err := Make(dir, assets(t))
	if err != nil {
		t.Fatal(err)
	}
	if got := summary(again); strings.Contains(got, "create") || strings.Contains(got, "update") {
		t.Errorf("second sync not idempotent: %s", got)
	}
}

func TestShieldNoticeNote(t *testing.T) {
	for _, tt := range []struct {
		name, repo, notice string
		want               bool
	}{
		{"missing lines", "shield", "demo\n", true},
		{"lines present", "shield", "demo\n" + check.ShieldNotice + "\n", false},
		{"apache", "open", "demo\n", false},
		{"gpl", "copyleft", "demo\n", false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			write(t, dir, map[string]string{"formula.toml": "[repo]\nname = \"" + tt.repo + "\"\n", "NOTICE": tt.notice})
			p, err := Make(dir, assets(t))
			if err != nil {
				t.Fatal(err)
			}
			if got := strings.Contains(strings.Join(p.Notes, "\n"), "NOTICE"); got != tt.want {
				t.Errorf("note = %v, want %v: %q", got, tt.want, p.Notes)
			}
		})
	}
}

func TestRefusesSymlinks(t *testing.T) {
	for _, tt := range []struct{ name, link string }{
		{"target", "docs/RULES.md"},
		{"parent", "scripts"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			dir, outside := t.TempDir(), t.TempDir()
			write(t, dir, map[string]string{"go.mod": "module x\n"})
			if err := os.MkdirAll(filepath.Join(dir, "docs"), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(outside, filepath.Join(dir, tt.link)); err != nil {
				t.Fatal(err)
			}
			if _, err := Make(dir, assets(t)); err == nil || !strings.Contains(err.Error(), "refusing to sync") {
				t.Fatalf("err = %v", err)
			}
			entries, _ := os.ReadDir(outside)
			if len(entries) != 0 {
				t.Fatalf("wrote outside the repository")
			}
		})
	}
}
