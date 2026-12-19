package check

import (
	"slices"
	"strconv"
	"strings"
	"testing"
)

func hitLines(hs []Hit) []string {
	out := []string{}
	for _, h := range hs {
		out = append(out, strings.Join([]string{itoa(h.Line), h.Message}, " "))
	}
	return out
}

func itoa(n int) string { return strconv.Itoa(n) }

func TestScanGo(t *testing.T) {
	tests := []struct {
		name, src string
		want      []string
	}{
		{"single import", "package a\nimport \"unsafe\"\n", []string{`2 imports "unsafe"`}},
		{"grouped imports", "package a\nimport (\n\t\"fmt\"\n\tu \"unsafe\"\n)\n", []string{`4 imports "unsafe"`}},
		{"cgo", "package a\n// #include <x.h>\nimport \"C\"\n", []string{`3 imports "C" (cgo)`}},
		{"linkname", "package a\n//go:linkname f runtime.f\nfunc f()\n", []string{"2 uses //go:linkname"}},
		{"string literal is not an import", "package a\nvar s = \"unsafe\"\nconst c = `import \"unsafe\"`\n", nil},
		{"comment mentioning linkname", "package a\n// see //go:linkname\n", nil},
		{"two import decls", "package a\nimport \"fmt\"\nimport \"unsafe\"\nvar x = \"C\"\n", []string{`3 imports "unsafe"`}},
		{"broken source does not panic", "package a\nimport (\"unsafe\"\n\x00", []string{`2 imports "unsafe"`}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := hitLines(ScanGo([]byte(tt.src)))
			if !slices.Equal(got, append([]string{}, tt.want...)) {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestScanScript(t *testing.T) {
	tests := []struct {
		name, src string
		want      []string
	}{
		{"jsx danger", "<div dangerouslySetInnerHTML={x} />", []string{"1 uses dangerouslySetInnerHTML"}},
		{"eval", "const v = eval(s)", []string{"1 calls eval"}},
		{"method named eval", "obj.eval(s); myeval(s)", nil},
		{"new Function", "new Function('a', 'b')", []string{"1 calls new Function"}},
		{"innerHTML assignment", "el.innerHTML = s\nel.outerHTML += s", []string{"1 assigns innerHTML or outerHTML", "2 assigns innerHTML or outerHTML"}},
		{"innerHTML logical assignment", "el.innerHTML ??= s\nel.innerHTML ||= s\nel.outerHTML &&= s", []string{"1 assigns innerHTML or outerHTML", "2 assigns innerHTML or outerHTML", "3 assigns innerHTML or outerHTML"}},
		{"innerHTML comparison", "if (el.innerHTML == s) {}\nif (el.innerHTML === s) {}", nil},
		{"insertAdjacentHTML", "el.insertAdjacentHTML('beforeend', s)", []string{"1 calls insertAdjacentHTML"}},
		{"document.write", "document.writeln(s)", []string{"1 calls document.write"}},
		{"inside strings and comments", "// eval(x)\nconst s = \"dangerouslySetInnerHTML\"\n/* new Function() */\nconst t = `el.innerHTML = ${a}`", nil},
		{"template expression still scanned", "const t = `${eval(x)}`", []string{"1 calls eval"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := hitLines(ScanScript([]byte(tt.src)))
			if !slices.Equal(got, append([]string{}, tt.want...)) {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestScanColors(t *testing.T) {
	tests := []struct {
		name, path, src string
		want            []string
	}{
		{"css hex", "a.css", ".a { color: #fff; border: 1px solid #a1b2c3d4 }", []string{`1 raw colour "#fff"`, `1 raw colour "#a1b2c3d4"`}},
		{"css function", "a.css", ".a { color: oklch(0.5 0 0) }", []string{`1 raw colour "oklch("`}},
		{"css var is fine", "a.css", ".a { color: var(--ink) }\n/* #fff */", nil},
		{"tsx class", "a.tsx", `<p className="text-red-500 bg-primary" />`, []string{`1 raw colour "text-red-500"`}},
		{"tsx arbitrary value", "a.tsx", "const c = cn(\"bg-[#0a0a0a]\")", []string{`1 raw colour "#0a0a0a"`}},
		{"private field is not a colour", "a.ts", "class A { #add = 1; m() { return this.#add } }", nil},
		{"identifier is not a class", "a.ts", "const textWhite = 1; text.white", nil},
		{"comment ignored", "a.ts", "// bg-blue-500 #fff\nconst x = 1", nil},
		{"other files ignored", "a.md", "#fff bg-red-500", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := hitLines(ScanColors(tt.path, []byte(tt.src)))
			want := append([]string{}, tt.want...)
			slices.Sort(got)
			slices.Sort(want)
			if !slices.Equal(got, want) {
				t.Errorf("got %q, want %q", got, want)
			}
		})
	}
}

func TestScanTabIndex(t *testing.T) {
	tests := []struct {
		name, path, src string
		want            []string
	}{
		{"jsx number", "a.tsx", "<div tabIndex={1} />", []string{"1 positive tabindex"}},
		{"jsx string", "a.tsx", "<div\n  tabIndex=\"2\" />", []string{"2 positive tabindex"}},
		{"object prop", "a.ts", "const p = { tabIndex: 3 }", []string{"1 positive tabindex"}},
		{"dom assignment", "a.ts", "el.tabIndex = 10", []string{"1 positive tabindex"}},
		{"html", "a.html", "<button tabindex=\"1\">x</button>\n<!-- tabindex=\"5\" -->", []string{"1 positive tabindex"}},
		{"zero and minus one", "a.tsx", "<a tabIndex={0} /><b tabIndex={-1} /><i tabindex=\"0\" />", nil},
		{"expression", "a.tsx", "<div tabIndex={active ? 0 : -1} />", nil},
		{"comparison", "a.ts", "if (el.tabIndex === 1) {}", nil},
		{"string and comment", "a.ts", "// tabIndex={1}\nconst s = \"tabindex=1\"", nil},
		{"css ignored", "a.css", ".a { tabindex: 1 }", nil},
		{"data attribute", "a.html", "<div data-tabindex=\"2\"></div>", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := hitLines(ScanTabIndex(tt.path, []byte(tt.src)))
			if !slices.Equal(got, append([]string{}, tt.want...)) {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestScanImgAlt(t *testing.T) {
	tests := []struct {
		name, path, src string
		want            []string
	}{
		{"jsx without alt", "a.tsx", "<img src={url} />", []string{"1 <img> without alt"}},
		{"jsx arrow in attribute", "a.tsx", "<img\n  onLoad={() => a > b}\n  src={url}\n/>", []string{"1 <img> without alt"}},
		{"html without alt", "a.html", "<p>\n<img src=\"a.png\" class=\"x\">", []string{"2 <img> without alt"}},
		{"alt after arrow", "a.tsx", "<img onLoad={() => a > b} alt=\"\" src={url} />", nil},
		{"empty alt", "a.html", "<img src=\"a.png\" alt=\"\">", nil},
		{"bare alt in html", "a.html", "<img alt src=\"a.png\">", nil},
		{"aria-label", "a.tsx", "<img src={u} aria-label={name} />", nil},
		{"spread", "a.tsx", "<img {...props} />", nil},
		{"presentation", "a.tsx", "<img src={u} role=\"presentation\" />", nil},
		{"alt containing gt", "a.tsx", "<img src={u} alt=\"a > b\" />", nil},
		{"inside a string", "a.tsx", "const hostile = \"<img src=x onerror=alert(1)>\"", nil},
		{"inside a comment", "a.html", "<!-- <img src=x> -->", nil},
		{"unclosed tag", "a.tsx", "<img src={u}", nil},
		{"other tags", "a.tsx", "<image href={u} /><Img src={u} alt=\"\" />", nil},
		{"two tags", "a.html", "<img alt=\"\" src=\"a\">\n<img src=\"b\">", []string{"2 <img> without alt"}},
		{"many unclosed tags", "a.tsx", strings.Repeat("<img {", 1<<16), nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := hitLines(ScanImgAlt(tt.path, []byte(tt.src)))
			if !slices.Equal(got, append([]string{}, tt.want...)) {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestScanZoom(t *testing.T) {
	tests := []struct {
		name, path, src string
		want            []string
	}{
		{"user-scalable no", "a.html", `<meta name="viewport" content="width=device-width, user-scalable=no">`, []string{"1 viewport sets user-scalable=no"}},
		{"user-scalable 0", "a.html", `<meta name="viewport" content="user-scalable=0">`, []string{"1 viewport sets user-scalable=no"}},
		{"maximum-scale 1", "a.html", "<meta name=\"viewport\"\n content=\"initial-scale=1, maximum-scale=1.0\">", []string{"2 viewport sets maximum-scale=1.0, below 2"}},
		{"both in script", "a.tsx", `meta.content = "maximum-scale=1, user-scalable=no"`, []string{"1 viewport sets user-scalable=no", "1 viewport sets maximum-scale=1, below 2"}},
		{"allowed", "a.html", `<meta name="viewport" content="width=device-width, initial-scale=1, maximum-scale=5, user-scalable=yes">`, nil},
		{"maximum-scale 2", "a.html", `<meta name="viewport" content="maximum-scale=2">`, nil},
		{"comment", "a.html", `<!-- user-scalable=no -->`, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := hitLines(ScanZoom(tt.path, []byte(tt.src)))
			if !slices.Equal(got, append([]string{}, tt.want...)) {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestScanOutline(t *testing.T) {
	msg := "outline-none removes the focus outline in forced-colours mode"
	tests := []struct {
		name, path, src string
		want            []string
	}{
		{"class string", "a.tsx", `<button className="rounded outline-none focus-visible:ring-2" />`, []string{"1 " + msg}},
		{"variant and important", "a.ts", "const c = cn(\"focus:outline-none\",\n  `!outline-none`, 'outline-none!')", []string{"1 " + msg, "2 " + msg, "2 " + msg}},
		{"css apply", "a.css", ".a { @apply outline-none; }\n/* outline-none */", []string{"1 " + msg}},
		{"html class", "a.html", `<a class="outline-none">x</a>`, []string{"1 " + msg}},
		{"outline-hidden", "a.tsx", `<button className="outline-hidden focus-visible:outline-2" />`, nil},
		{"identifier and comment", "a.ts", "// outline-none\nconst outlineNone = 1", nil},
		{"longer class", "a.tsx", `<p className="outline-none-x x-outline-none" />`, nil},
		{"css declarations are not classes", "a.css", ".a:not(:focus-visible) { outline-style: none; outline: none }", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := hitLines(ScanOutline(tt.path, []byte(tt.src)))
			if !slices.Equal(got, append([]string{}, tt.want...)) {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestCheckDockerfile(t *testing.T) {
	d := "@sha256:" + strings.Repeat("0", 64)
	tests := []struct {
		name, src string
		want      []string
	}{
		{"pinned non-root", "FROM alpine:3.22" + d + "\nUSER 65532\n", nil},
		{"unpinned", "FROM alpine:3.22\nUSER app\n", []string{"1 FROM alpine:3.22 is not pinned by @sha256 digest"}},
		{"short digest", "FROM alpine@sha256:abc\nUSER app\n", []string{"1 FROM alpine@sha256:abc is not pinned by @sha256 digest"}},
		{"stage reference", "FROM golang" + d + " AS build\nUSER app\nFROM build\n", nil},
		{"stage reference inherits root", "FROM golang" + d + " AS Build\nFROM build\n", []string{"2 the final stage runs as root (no USER, or USER root)"}},
		{"arg default", "ARG IMG=debian" + d + "\nFROM ${IMG}\nUSER 1000:1000\n", nil},
		{"arg fallback", "ARG IMG\nFROM ${IMG:-debian" + d + "}\nUSER 1000\n", nil},
		{"arg without default", "ARG IMG\nFROM $IMG\nUSER 1000\n", []string{"2 FROM $IMG uses a build argument without a default, so the pin cannot be verified"}},
		{"scratch and root user", "FROM scratch\nUSER root\n", []string{"1 the final stage runs as root (no USER, or USER root)"}},
		{"uid zero", "FROM scratch\nUSER 0:0\n", []string{"1 the final stage runs as root (no USER, or USER root)"}},
		{"platform flag and continuation", "FROM --platform=$BUILDPLATFORM \\\n  golang:1.27" + d + " \\\n  AS b\nUSER x\n", nil},
		{"lowercase and comments", "# comment\nfrom alpine" + d + " as base\n# another\nuser nobody\n", nil},
		{"platform stages", "FROM a" + d + " AS w-amd64\nFROM b" + d + " AS w-arm64\nFROM w-${TARGETARCH} AS w\nFROM scratch\nUSER 1\n", nil},
		{"platform image", "FROM img-${TARGETARCH}:1\nUSER 1\n", []string{"1 FROM img-amd64:1 is not pinned by @sha256 digest", "1 FROM img-arm64:1 is not pinned by @sha256 digest"}},
		{"platform stage missing", "FROM a" + d + " AS w-amd64\nFROM w-${TARGETARCH}\nUSER 1\n", []string{"2 FROM w-arm64 is not pinned by @sha256 digest"}},
		{"arg default from arg", "ARG A=alpine" + d + "\nARG B=${A}\nFROM ${B}\nUSER 1\n", nil},
		{"stage arg does not leak", "ARG BASE=alpine" + d + "\nFROM $BASE AS one\nARG BASE=debian:12\nFROM $BASE\nUSER 1\n", nil},
		{"empty", "", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got []string
			for _, p := range CheckDockerfile(tt.src) {
				got = append(got, itoa(p.Line)+" "+p.Message)
			}
			if !slices.Equal(got, tt.want) {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestIsDockerfile(t *testing.T) {
	for p, want := range map[string]bool{
		"Dockerfile": true, "images/session.Dockerfile": true, "Dockerfile.dev": true, "Containerfile": true,
		"dockerfile.go": true, "docs/Dockerfile.md": true, "README.md": false, "Dockerfiles/x": false,
	} {
		if got := IsDockerfile(p); got != want {
			t.Errorf("IsDockerfile(%q) = %v, want %v", p, got, want)
		}
	}
}

func TestFirstParagraph(t *testing.T) {
	tests := []struct{ name, in, want string }{
		{"heading then text", "# Title\n\nRead docs/RULES.md first.\nMore.\n\nNext.", "Read docs/RULES.md first. More."},
		{"html comment", "<!-- a\nb -->\n# T\nFirst.", "First."},
		{"one-line comment", "<!-- x -->\nFirst.\n\nSecond.", "First."},
		{"crlf", "# T\r\n\r\nA\r\nB\r\n\r\nC", "A B"},
		{"empty", "", ""},
	}
	for _, tt := range tests {
		if got := FirstParagraph(tt.in); got != tt.want {
			t.Errorf("%s: got %q, want %q", tt.name, got, tt.want)
		}
	}
}

func TestMakefileRunsFormula(t *testing.T) {
	tests := []struct {
		name, src string
		want      bool
	}{
		{"direct", "check:\n\tformula check \"$(CURDIR)\"\n", true},
		{"via prerequisite", "check: lint rules\nlint:\n\tgo vet ./...\nrules:\n\tgo run ./cmd/formula check .\n", true},
		{"via variable", "FORMULA ?= mise exec -C ../formula -- go run ./cmd/formula\ncheck: rules\nrules:\n\t$(FORMULA) check \"$$PWD\"\n", true},
		{"inline recipe", "check: ; formula check .\n", true},
		{"continuation", "check:\n\tif command -v formula; then \\\n\t  formula check .; fi\n", true},
		{"formula sync is not check", "check:\n\tformula sync .\n", false},
		{"other target", "check:\n\tgo test ./...\nrules:\n\tformula check .\n", false},
		{"comment", "check:\n# formula check .\n\tgo test\n", false},
		{"commented recipe", "check:\n\t# formula check .\n\ttrue\n", false},
		{"silent commented recipe", "check:\n\t@# formula check .\n", false},
		{"echo", "check:\n\t@echo \"run formula check\"\n\techo formula check\n", false},
		{"trailing comment", "check:\n\ttrue # formula check .\n", false},
		{"template", "check: formula\nformula:\n\t@if command -v formula >/dev/null 2>&1; then formula check \"$(CURDIR)\"; \\\n\telif [ -f x ]; then mise exec -C x -- go run ./cmd/formula check \"$(CURDIR)\"; \\\n\telse echo \"formula: missing\" >&2; exit 1; fi\n", true},
		{"prerequisite cycle", "check: a\na: check\n", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ParseMakefile(tt.src).RunsFormula("check"); got != tt.want {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestGitRepo(t *testing.T) {
	tests := []struct {
		spec, owner, name string
		ok                bool
	}{
		{"github:popcan-app/label#abc", "popcan-app", "label", true},
		{"git+https://github.com/popcan-app/label.git", "popcan-app", "label", true},
		{"git+ssh://git@github.com:22/popcan-app/x.git#main", "popcan-app", "x", true},
		{"git@github.com:popcan-app/y.git", "popcan-app", "y", true},
		{"popcan-app/z", "popcan-app", "z", true},
		{"https://gitlab.com/popcan-app/x.git", "", "", true},
		{"1.2.3", "", "", false},
		{"@scope/pkg", "", "", false},
		{"../x/y", "", "", false},
	}
	for _, tt := range tests {
		owner, name, ok := gitRepo(tt.spec)
		if owner != tt.owner || name != tt.name || ok != tt.ok {
			t.Errorf("gitRepo(%q) = %q, %q, %v; want %q, %q, %v", tt.spec, owner, name, ok, tt.owner, tt.name, tt.ok)
		}
	}
}

func TestParsePackage(t *testing.T) {
	tests := []struct {
		name, src, err string
		workspaces     []string
	}{
		{"list workspaces", `{"private": true, "workspaces": ["a/*"]}`, "", []string{"a/*"}},
		{"object workspaces", `{"workspaces": {"packages": ["b"]}}`, "", []string{"b"}},
		{"no workspaces", `{}`, "", nil},
		{"private string", `{"private": "true"}`, "private is not a boolean", nil},
		{"license number", `{"license": 1}`, "license is not a string", nil},
		{"deps not strings", `{"dependencies": {"a": 1}}`, "dependencies is not a map of strings", nil},
		{"array", `[]`, "does not parse", nil},
		{"null", `null`, "is not a JSON object", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p, err := ParsePackage([]byte(tt.src))
			if tt.err != "" {
				if err == nil || !strings.Contains(err.Error(), tt.err) {
					t.Fatalf("err = %v, want %q", err, tt.err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(p.Workspaces, tt.workspaces) {
				t.Errorf("workspaces = %q, want %q", p.Workspaces, tt.workspaces)
			}
		})
	}
}

func FuzzScanners(f *testing.F) {
	for _, s := range []string{"import \"unsafe\"", "FROM a AS b\nUSER x", "check: a\n\tformula check .", "<p className=\"bg-red-500\">", "<img src={() => a > b} tabIndex={1}", "<!-- <img", "maximum-scale=.5 outline-none", "${", "\\\n\\"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		src := []byte(s)
		ScanGo(src)
		ScanScript(src)
		ScanColors("x.tsx", src)
		ScanColors("x.css", src)
		for _, p := range []string{"x.tsx", "x.html", "x.css"} {
			ScanTabIndex(p, src)
			ScanImgAlt(p, src)
			ScanZoom(p, src)
			ScanOutline(p, src)
		}
		CheckDockerfile(s)
		ParseMakefile(s).RunsFormula("check")
		_, _ = ParsePackage(src)
		FirstParagraph(s)
	})
}
