package formula

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/popcan-app/formula/internal/check"
)

func TestAssets(t *testing.T) {
	a, err := Assets()
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(a.Rules, []byte("<!-- formula-rules v1 -->\n")) {
		t.Errorf("RULES.md does not start with the version line")
	}
	for _, name := range []string{"check-fast.sh", "fuzz.sh", "siblings-refs.sh"} {
		if !bytes.HasPrefix(a.Shared[name], []byte("#!/usr/bin/env bash\n")) {
			t.Errorf("shared/%s missing or without a bash shebang", name)
		}
	}
	for _, name := range []string{"formula", "label", "device", "popcan", "molo-relay"} {
		if _, ok := a.Registry.Repos[name]; !ok {
			t.Errorf("registry lacks %s", name)
		}
	}
}

func TestRulesNameEveryCheck(t *testing.T) {
	checks, err := os.ReadFile(filepath.Join("docs", "CHECKS.md"))
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range check.Catalog {
		if !bytes.Contains(Rules, []byte("`"+c.ID+"`")) {
			t.Errorf("RULES.md never names %s", c.ID)
		}
		if !bytes.Contains(checks, []byte("## "+c.ID+" ("+string(c.Severity)+")")) {
			t.Errorf("CHECKS.md has no section for %s (%s)", c.ID, c.Severity)
		}
		for _, r := range c.Rules {
			if !bytes.Contains(Rules, []byte("**"+r+".")) {
				t.Errorf("%s refers to %s, which RULES.md does not define", c.ID, r)
			}
		}
	}
}

func TestTemplatesAreKnown(t *testing.T) {
	entries, err := os.ReadDir("templates")
	if err != nil {
		t.Fatal(err)
	}
	readme, err := os.ReadFile(filepath.Join("templates", "README.md"))
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if e.Name() != "README.md" && !strings.Contains(string(readme), "`"+e.Name()) {
			t.Errorf("templates/README.md does not describe %s", e.Name())
		}
	}
}
