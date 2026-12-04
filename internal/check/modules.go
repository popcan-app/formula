package check

import (
	"maps"
	"path"
	"regexp"
	"slices"
	"strings"

	"github.com/popcan-app/formula/internal/repo"
)

var (
	fuzzFunc = regexp.MustCompile(`(?m)^func Fuzz\w*\(\s*\w+\s+\*testing\.F\s*\)`)
	tsTest   = regexp.MustCompile(`\.(test|spec)\.(ts|tsx|mts|cts|js|jsx)$`)
	tsSource = regexp.MustCompile(`\.(ts|tsx|mts|cts)$`)
)

func (c *ctx) checkModules(m manifests) {
	code, tests := map[string]bool{}, map[string]bool{}
	fuzz := false
	for _, f := range c.r.Files() {
		if !strings.HasSuffix(f.Path, ".go") {
			continue
		}
		d := dirOf(f.Path)
		if !strings.HasSuffix(f.Path, "_test.go") {
			code[d] = true
			continue
		}
		tests[d] = true
		if !fuzz && c.hasGo() && c.fuzzEnabled() {
			if data, ok := c.read(f.Path); ok && fuzzFunc.Match(data) {
				fuzz = true
			}
		}
	}
	for _, d := range slices.Sorted(maps.Keys(code)) {
		if c.r.Kind(join(d, "README.md")) != repo.File {
			c.add("MOD-DOCS", d, "Go package without README.md")
		}
		if !tests[d] {
			c.add("TEST-PRESENT", d, "Go package without a _test.go")
		}
	}
	if c.hasGo() && c.fuzzEnabled() && !fuzz {
		c.add("TEST-FUZZ", "", "fuzz is enabled but no _test.go has a func FuzzX(f *testing.F)")
	}
	for _, d := range m.workspaces {
		if c.r.Kind(join(d, "README.md")) != repo.File {
			c.add("MOD-DOCS", d, "TypeScript package without README.md")
		}
		hasSource, hasTest := false, false
		for _, f := range c.r.Files() {
			if !within(d, f.Path) || ownedByNested(d, f.Path, m.workspaces) {
				continue
			}
			hasTest = hasTest || tsTest.MatchString(f.Path)
			hasSource = hasSource || (tsSource.MatchString(f.Path) && !strings.HasSuffix(f.Path, ".d.ts"))
		}
		if hasSource && !hasTest {
			c.add("TEST-PRESENT", d, "TypeScript package without a *.test.ts(x)")
		}
	}
}

func join(dir, name string) string {
	if dir == "." || dir == "" {
		return name
	}
	return dir + "/" + name
}

func within(dir, p string) bool {
	return dir == "." || p == dir || strings.HasPrefix(p, dir+"/")
}

func ownedByNested(dir, p string, all []string) bool {
	for _, o := range all {
		if o != dir && within(dir, o) && within(o, p) {
			return true
		}
	}
	return false
}

func ext(p string) string { return strings.ToLower(path.Ext(p)) }
