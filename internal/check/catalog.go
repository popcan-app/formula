package check

import "slices"

type Severity string

const (
	Error   Severity = "error"
	Warning Severity = "warning"
)

type Info struct {
	ID       string   `json:"id"`
	Severity Severity `json:"severity"`
	Rules    []string `json:"rules"`
	Fix      string   `json:"fix"`
}

var Catalog = []Info{
	{"CFG-MISSING", Warning, []string{"AGT-5"}, "copy templates/formula.toml and set [repo] name"},
	{"CFG-INVALID", Error, []string{"AGT-5", "LIC-1"}, "correct formula.toml, or register the repository in formula's registry.toml"},
	{"CFG-UNUSED-ALLOW", Warning, []string{"EXC-1"}, "remove the stale [[allow]] entry"},
	{"RULES-COPY", Error, []string{"AGT-1"}, "run formula sync"},
	{"RULES-AGENTS", Error, []string{"AGT-2", "AGT-3"}, "start from templates/AGENTS.md and templates/CLAUDE.md; formula sync prints the lines"},
	{"SHARED-SCRIPTS", Error, []string{"AGT-6"}, "run formula sync; improvements go to formula's shared/"},
	{"SHARED-GATE", Error, []string{"AGT-7", "WORK-1"}, "make the Makefile check target run formula check (templates/Makefile-*)"},
	{"MOD-MANIFEST", Error, []string{"AGT-7"}, "repair the manifest; spell out workspace members formula cannot expand"},
	{"MOD-DOCS", Error, []string{"DOC-1"}, "write README.md beside the code: what it does and what it guarantees"},
	{"TEST-PRESENT", Warning, []string{"TEST-1"}, "add tests beside the code"},
	{"TEST-FUZZ", Error, []string{"TEST-7", "EXC-4"}, "add func FuzzX(f *testing.F) for each decoder, or set [checks] fuzz = false with the reason in docs/DECISIONS.md"},
	{"PKG-PRIVATE", Error, []string{"LIC-3"}, "set \"private\": true, drop publishConfig and every publish step"},
	{"LIC-FILES", Error, []string{"LIC-2"}, "run formula sync for the license texts; name every GPL folder in NOTICE and give it a NOTICE of its own; set the registry's license in package.json (private: UNLICENSED and no license file); add the Required Notice and Licensor Line of Business lines to NOTICE"},
	{"LIC-CLA", Error, []string{"LIC-6"}, "run formula sync and copy the cla job of templates/ci.yml into a workflow"},
	{"DEP-DIRECTION", Error, []string{"LIC-4"}, "add the dependency to the repository's deps in formula's registry.toml, or remove it"},
	{"GO-WORK", Error, []string{"STYLE-6"}, "list go.work and go.work.sum in .gitignore; replace local paths with a go.mod require and an uncommitted go.work"},
	{"IMG-PIN", Error, []string{"IMG-1"}, "pin every base image as name:tag@sha256:<digest>"},
	{"IMG-ROOT", Warning, []string{"IMG-2"}, "end the final stage with USER <non-root>, or allow IMG-ROOT with the reason"},
	{"SEC-UNSAFE", Error, []string{"SEC-1", "EXC-2"}, "remove it, or list the file in unsafe-allowlist.txt with a reason in the module README"},
	{"UI-STORIES", Error, []string{"UI-6", "TEST-1"}, "add <component>.stories.tsx beside the component"},
	{"UI-TOKENS", Error, []string{"UI-1"}, "use a token from @popcan/tokens instead of a raw colour"},
	{"A11Y-TABINDEX", Error, []string{"A11Y-2"}, "use tabindex 0 or -1 and order the DOM instead"},
	{"A11Y-OUTLINE", Error, []string{"A11Y-3"}, "use outline-hidden, which keeps a transparent outline that forced-colours mode can show"},
	{"A11Y-ALT", Error, []string{"A11Y-4"}, "give the image an alt: a short description, or alt=\"\" when it is decorative"},
	{"A11Y-ZOOM", Error, []string{"A11Y-8"}, "drop user-scalable=no and any maximum-scale below 2 from the viewport meta"},
	{"REPO-READ", Error, []string{"AGT-7"}, "remove generated trees from the repository, or allow REPO-READ for a generated path with its reason"},
}

var notExcusable = []string{"SEC-UNSAFE", "CFG-INVALID", "CFG-UNUSED-ALLOW"}

func Lookup(id string) (Info, bool) {
	i := slices.IndexFunc(Catalog, func(c Info) bool { return c.ID == id })
	if i < 0 {
		return Info{}, false
	}
	return Catalog[i], true
}

func Excusable(id string) bool {
	_, ok := Lookup(id)
	return ok && !slices.Contains(notExcusable, id)
}
