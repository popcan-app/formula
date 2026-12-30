package formula

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/popcan-app/formula/internal/check"
	"github.com/popcan-app/formula/internal/config"
)

func TestAssets(t *testing.T) {
	a, err := Assets()
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(a.Rules, []byte("<!-- formula-rules v8 -->\n")) {
		t.Errorf("RULES.md does not start with the version line")
	}
	for _, name := range []string{"check-cla.sh", "check-fast.sh", "fuzz.sh", "siblings-refs.sh"} {
		if !bytes.HasPrefix(a.Shared[name], []byte("#!/usr/bin/env bash\n")) {
			t.Errorf("shared/%s missing or without a bash shebang", name)
		}
	}
	for _, name := range []string{"formula", "label", "device", "popcan"} {
		if _, ok := a.Registry.Repos[name]; !ok {
			t.Errorf("registry lacks %s", name)
		}
	}
	if _, ok := a.Registry.Repos["relay"]; ok {
		t.Error("registry lists relay, which will not be built")
	}
}

func TestLicenses(t *testing.T) {
	a, err := Assets()
	if err != nil {
		t.Fatal(err)
	}
	for id, want := range map[string]string{
		config.Apache: "cfc7749b96f63bd31c3c42b5c471bf756814053e847c10f3eb003417bc523d30",
		config.Shield: "56328093d57c87dcf2811ddcc824caf2723a07ffc332e6fbe4f9f108a2893a91",
		config.GPL:    "3972dc9744f6499f0f9b2dbf76696f2ae7ad8af9b23dde66d6af86c9dfb36986",
	} {
		if got := fmt.Sprintf("%x", sha256.Sum256(a.Licenses[id])); got != want {
			t.Errorf("%s is not the official text: sha256 %s, want %s", id, got, want)
		}
	}
	for name, want := range map[string]string{
		"formula": config.Apache, "contracts": config.Apache, "portal": "",
		"popcan": config.Shield, "device": config.Shield, "label": config.Shield, "translations": config.Shield,
		"store": config.GPL, "voice": config.Apache, "community": config.Apache,
	} {
		if got := a.Registry.Repos[name].License; got != want {
			t.Errorf("%s is licensed %q, want %q", name, got, want)
		}
	}
	for name, e := range a.Registry.Repos {
		if want := map[string]string{"voice": "speak"}[name]; strings.Join(e.GPL, " ") != want {
			t.Errorf("%s has the GPL folders %q, want %q", name, e.GPL, want)
		}
	}
	notice, err := os.ReadFile(filepath.Join("templates", "NOTICE"))
	if err != nil {
		t.Fatal(err)
	}
	if !check.HasShieldNotice(notice) {
		t.Error("templates/NOTICE lacks the PolyForm Shield lines")
	}
	for line := range strings.SplitSeq(check.ShieldNotice, "\n") {
		if !bytes.Contains(Rules, []byte("\n  "+line+"\n")) {
			t.Errorf("RULES.md does not quote %q", line)
		}
	}
}

func TestWorkflowsHaveEveryJob(t *testing.T) {
	for _, p := range []string{"templates/ci.yml", ".github/workflows/ci.yml"} {
		data, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		for _, want := range []string{
			"\n  check:\n", "- run: mise exec -- make check\n",
			"\n  cla:\n", "run: bash scripts/check-cla.sh\n", "fetch-depth: 2\n",
			"PR_AUTHOR: ${{ github.event.pull_request.user.login }}\n",
			"PR_ASSOCIATION: ${{ github.event.pull_request.author_association }}\n",
			"\n  vuln:\n", "- run: mise exec -- make vuln\n",
			"\n  fuzz:\n", "scripts/fuzz.sh all",
		} {
			if !bytes.Contains(data, []byte(want)) {
				t.Errorf("%s lacks %q", p, want)
			}
		}
		if bytes.Contains(data, []byte("pull_request_target")) {
			t.Errorf("%s uses pull_request_target", p)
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
