package config

import (
	"strings"
	"testing"
)

func TestParse(t *testing.T) {
	tests := []struct {
		name, src, err string
	}{
		{"minimal", "[repo]\nname = \"label\"\n", ""},
		{"full", "[repo]\nname = \"x-1\"\n[checks]\nfuzz = false\nui = true\n[[allow]]\ncheck = \"MOD-DOCS\"\npath = \"gen/api\"\nreason = \"generated\"\n", ""},
		{"whole repository allow", "[repo]\nname = \"x\"\n[[allow]]\ncheck = \"MOD-DOCS\"\npath = \".\"\nreason = \"r\"\n", ""},
		{"unknown field", "[repo]\nname = \"x\"\ntier = \"open\"\n", "unknown fields: repo.tier"},
		{"unknown table", "[repo]\nname = \"x\"\n[extra]\na = 1\n", "unknown fields: extra, extra.a"},
		{"missing name", "[checks]\nfuzz = true\n", "[repo] name is missing"},
		{"bad name", "[repo]\nname = \"Label\"\n", "lowercase"},
		{"name too long", "[repo]\nname = \"" + strings.Repeat("a", 64) + "\"\n", "lowercase"},
		{"wrong type", "[repo]\nname = 1\n", "does not parse"},
		{"syntax", "[repo\n", "does not parse"},
		{"allow without reason", "[repo]\nname = \"x\"\n[[allow]]\ncheck = \"MOD-DOCS\"\npath = \"a\"\nreason = \"  \"\n", "has no reason"},
		{"allow without check", "[repo]\nname = \"x\"\n[[allow]]\npath = \"a\"\nreason = \"r\"\n", "has no check"},
		{"allow escaping path", "[repo]\nname = \"x\"\n[[allow]]\ncheck = \"MOD-DOCS\"\npath = \"../y\"\nreason = \"r\"\n", "clean repository-relative path"},
		{"allow absolute path", "[repo]\nname = \"x\"\n[[allow]]\ncheck = \"MOD-DOCS\"\npath = \"/etc\"\nreason = \"r\"\n", "clean repository-relative path"},
		{"allow empty path", "[repo]\nname = \"x\"\n[[allow]]\ncheck = \"MOD-DOCS\"\nreason = \"r\"\n", "clean repository-relative path"},
		{"not utf-8", "[repo]\nname = \"\xff\"\n", "not UTF-8"},
		{"too large", "#" + strings.Repeat("a", MaxConfigBytes), "larger than 1 MiB"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Parse([]byte(tt.src))
			switch {
			case tt.err == "" && err != nil:
				t.Fatalf("unexpected error %v", err)
			case tt.err != "" && (err == nil || !strings.Contains(err.Error(), tt.err)):
				t.Fatalf("err = %v, want %q", err, tt.err)
			}
		})
	}
}

func TestFuzzEnabled(t *testing.T) {
	off, on := false, true
	tests := []struct {
		set  *bool
		def  bool
		want bool
	}{{nil, true, true}, {nil, false, false}, {&off, true, false}, {&on, false, true}}
	for _, tt := range tests {
		c := Config{Checks: Checks{Fuzz: tt.set}}
		if got := c.FuzzEnabled(tt.def); got != tt.want {
			t.Errorf("FuzzEnabled(%v) with %v = %v", tt.def, tt.set, got)
		}
	}
}

func TestCleanRelPath(t *testing.T) {
	for p, want := range map[string]bool{
		".": true, "a": true, "a/b": true, "": false, "/a": false, "../a": false, "..": false,
		"a/../b": false, "a/": false, "./a": false, "a\\b": false, "a\x00": false, "a//b": false,
	} {
		if got := CleanRelPath(p); got != want {
			t.Errorf("CleanRelPath(%q) = %v, want %v", p, got, want)
		}
	}
}

func FuzzParse(f *testing.F) {
	for _, s := range []string{
		"[repo]\nname = \"x\"\n",
		"[repo]\nname = \"x\"\n[[allow]]\ncheck = \"A\"\npath = \".\"\nreason = \"r\"\n",
		"[checks]\nfuzz = true\nui = false\n",
		"[[allow]]\n[[allow]]\n",
		"a = [1, [2, {b = 3}]]",
	} {
		f.Add([]byte(s))
	}
	f.Fuzz(func(t *testing.T, data []byte) {
		c, err := Parse(data)
		if err != nil {
			return
		}
		if !ValidName(c.Repo.Name) {
			t.Fatalf("accepted invalid name %q", c.Repo.Name)
		}
		for _, a := range c.Allow {
			if a.Check == "" || strings.TrimSpace(a.Reason) == "" || !CleanRelPath(a.Path) {
				t.Fatalf("accepted invalid allow %+v", a)
			}
		}
	})
}
