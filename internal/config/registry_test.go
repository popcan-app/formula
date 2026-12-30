package config

import (
	"slices"
	"strings"
	"testing"
)

func entry(name, body string) string { return "[repos." + name + "]\n" + body + "\n" }

const (
	okEntry     = "status = \"active\"\nstack = \"go\"\nvisibility = \"private\"\n"
	apacheEntry = "status = \"active\"\nstack = \"go\"\nvisibility = \"public\"\nlicense = \"Apache-2.0\"\n"
	shieldEntry = "status = \"active\"\nstack = \"go\"\nvisibility = \"public\"\nlicense = \"LicenseRef-PolyForm-Shield-1.0.0\"\n"
	gplEntry    = "status = \"active\"\nstack = \"android\"\nvisibility = \"public\"\nlicense = \"GPL-3.0-only\"\n"
)

func TestParseRegistry(t *testing.T) {
	tests := []struct {
		name, src, err string
	}{
		{"valid", entry("a", okEntry+"deps = [\"b\"]") + entry("b", okEntry), ""},
		{"public with license", entry("a", "status = \"planned\"\nstack = \"image\"\nvisibility = \"public\"\nlicense = \"Apache-2.0\""), ""},
		{"public under shield", entry("a", "status = \"active\"\nstack = \"ts\"\nvisibility = \"public\"\nlicense = \"LicenseRef-PolyForm-Shield-1.0.0\""), ""},
		{"public under gpl", entry("a", gplEntry+"deps = [\"b\"]") + entry("b", apacheEntry), ""},
		{"gpl or later", entry("a", "status = \"active\"\nstack = \"android\"\nvisibility = \"public\"\nlicense = \"GPL-3.0-or-later\""), "license must be one of"},
		{"private with gpl", entry("a", okEntry+"license = \"GPL-3.0-only\""), "has no license"},
		{"private depends on gpl", entry("a", okEntry+"deps = [\"b\"]") + entry("b", gplEntry), "a depends on b, which is GPL-3.0-only and never a dependency"},
		{"apache depends on gpl", entry("a", apacheEntry+"deps = [\"b\"]") + entry("b", gplEntry), "never a dependency"},
		{"shield depends on gpl", entry("a", shieldEntry+"deps = [\"b\"]") + entry("b", gplEntry), "never a dependency"},
		{"gpl depends on gpl", entry("a", gplEntry+"deps = [\"b\"]") + entry("b", gplEntry), "never a dependency"},
		{"gpl depends on shield", entry("a", gplEntry+"deps = [\"b\"]") + entry("b", shieldEntry), "a holds GPL code and depends on b, which is not Apache-2.0"},
		{"gpl depends on private", entry("a", gplEntry+"deps = [\"b\"]") + entry("b", okEntry), "which is not Apache-2.0"},
		{"gpl folder", entry("a", apacheEntry+"gpl = [\"speak\"]\ndeps = [\"b\"]") + entry("b", apacheEntry), ""},
		{"gpl folder under shield", entry("a", shieldEntry+"gpl = [\"speak\"]"), "only for a public repository under Apache-2.0"},
		{"gpl folder under gpl", entry("a", gplEntry+"gpl = [\"speak\"]"), "only for a public repository under Apache-2.0"},
		{"gpl folder in private", entry("a", okEntry+"gpl = [\"speak\"]"), "only for a public repository under Apache-2.0"},
		{"gpl folder outside", entry("a", apacheEntry+"gpl = [\"../speak\"]"), "is not a folder of the root"},
		{"gpl folder is the root", entry("a", apacheEntry+"gpl = [\".\"]"), "is not a folder of the root"},
		{"gpl folder twice", entry("a", apacheEntry+"gpl = [\"speak\", \"speak\"]"), "gpl lists speak twice"},
		{"shield depends on a gpl folder", entry("a", shieldEntry+"deps = [\"b\"]") + entry("b", apacheEntry+"gpl = [\"speak\"]"), "holds a GPL program and is never a dependency"},
		{"gpl folder depends on shield", entry("a", apacheEntry+"gpl = [\"speak\"]\ndeps = [\"b\"]") + entry("b", shieldEntry), "a holds GPL code and depends on b"},
		{"unknown license", entry("a", "status = \"active\"\nstack = \"ts\"\nvisibility = \"public\"\nlicense = \"PolyForm-Shield-1.0.0\""), "license must be one of"},
		{"content", entry("a", strings.Replace(apacheEntry, `"go"`, `"content"`, 1)) + entry("b", shieldEntry+"deps = [\"a\"]"), ""},
		{"empty", "", "lists no repositories"},
		{"unknown field", entry("a", okEntry+"tier = \"open\""), "unknown fields"},
		{"bad status", entry("a", "status = \"done\"\nstack = \"go\"\nvisibility = \"private\""), "status must be"},
		{"bad stack", entry("a", "status = \"active\"\nstack = \"rust\"\nvisibility = \"private\""), "stack must be"},
		{"bad visibility", entry("a", "status = \"active\"\nstack = \"go\"\nvisibility = \"internal\""), "visibility must be"},
		{"public without license", entry("a", "status = \"active\"\nstack = \"go\"\nvisibility = \"public\""), "needs a license"},
		{"private with license", entry("a", okEntry+"license = \"MIT\""), "has no license"},
		{"bad name", entry("A", okEntry), "not a valid repository name"},
		{"self dependency", entry("a", okEntry+"deps = [\"a\"]"), "depends on itself"},
		{"unknown dependency", entry("a", okEntry+"deps = [\"zz\"]"), "depends on unknown zz"},
		{"duplicate dependency", entry("a", okEntry+"deps = [\"b\", \"b\"]") + entry("b", okEntry), "lists b twice"},
		{"retired dependency", entry("a", okEntry+"deps = [\"b\"]") + entry("b", "status = \"retired\"\nstack = \"go\"\nvisibility = \"private\""), "depends on retired b"},
		{"cycle", entry("a", okEntry+"deps = [\"b\"]") + entry("b", okEntry+"deps = [\"c\"]") + entry("c", okEntry+"deps = [\"a\"]"), "dependency cycle a -> b -> c -> a"},
		{"bad becomes", entry("a", okEntry+"becomes = \"Pop Can\""), "becomes is not a valid name"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := ParseRegistry([]byte(tt.src))
			switch {
			case tt.err == "" && err != nil:
				t.Fatalf("unexpected error %v", err)
			case tt.err != "" && (err == nil || !strings.Contains(err.Error(), tt.err)):
				t.Fatalf("err = %v, want %q", err, tt.err)
			}
		})
	}
}

func TestRegistryNamesSorted(t *testing.T) {
	r, err := ParseRegistry([]byte(entry("c", okEntry) + entry("a", okEntry) + entry("b", okEntry)))
	if err != nil {
		t.Fatal(err)
	}
	if got := r.Names(); !slices.Equal(got, []string{"a", "b", "c"}) {
		t.Fatalf("Names() = %v", got)
	}
	if r.Repos["a"].Name != "a" {
		t.Fatalf("entry name not set")
	}
}

func TestPackageLicense(t *testing.T) {
	for _, tt := range []struct {
		e    Entry
		want string
	}{
		{Entry{Visibility: "private"}, "UNLICENSED"},
		{Entry{Visibility: "public", License: Apache}, "Apache-2.0"},
		{Entry{Visibility: "public", License: Shield}, "SEE LICENSE IN LICENSE"},
		{Entry{Visibility: "public", License: GPL}, "GPL-3.0-only"},
	} {
		if got := tt.e.PackageLicense(); got != tt.want {
			t.Errorf("PackageLicense(%+v) = %q, want %q", tt.e, got, tt.want)
		}
	}
}
