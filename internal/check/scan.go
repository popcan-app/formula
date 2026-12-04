package check

import (
	"fmt"
	"go/scanner"
	"go/token"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/popcan-app/formula/internal/lex"
	"github.com/popcan-app/formula/internal/repo"
)

const AllowlistPath = "unsafe-allowlist.txt"

type Hit struct {
	Line    int
	Message string
}

func ScanGo(src []byte) []Hit {
	var hits []Hit
	fset := token.NewFileSet()
	file := fset.AddFile("", fset.Base(), len(src))
	var s scanner.Scanner
	s.Init(file, src, func(token.Position, string) {}, scanner.ScanComments)
	inImport, group := false, false
	for {
		pos, tok, lit := s.Scan()
		if tok == token.EOF {
			break
		}
		line := file.Position(pos).Line
		switch {
		case tok == token.COMMENT:
			if strings.HasPrefix(lit, "//go:linkname") {
				hits = append(hits, Hit{line, "uses //go:linkname"})
			}
		case tok == token.IMPORT:
			inImport, group = true, false
		case !inImport:
		case tok == token.LPAREN:
			group = true
		case tok == token.RPAREN:
			inImport = false
		case tok == token.STRING:
			if v, err := strconv.Unquote(lit); err == nil && (v == "unsafe" || v == "C") {
				name := map[string]string{"unsafe": `imports "unsafe"`, "C": `imports "C" (cgo)`}[v]
				hits = append(hits, Hit{line, name})
			}
			if !group {
				inImport = false
			}
		case tok == token.SEMICOLON && !group:
			inImport = false
		}
	}
	return hits
}

var tsUnsafe = []struct {
	re  *regexp.Regexp
	msg string
}{
	{regexp.MustCompile(`\bdangerouslySetInnerHTML\b`), "uses dangerouslySetInnerHTML"},
	{regexp.MustCompile(`(?:^|[^\w$.])eval\s*\(`), "calls eval"},
	{regexp.MustCompile(`\bnew\s+Function\s*\(`), "calls new Function"},
	{regexp.MustCompile(`\.(?:inner|outer)HTML\s*(?:\+|\?\?|\|\||&&)?=(?:[^=]|$)`), "assigns innerHTML or outerHTML"},
	{regexp.MustCompile(`\.insertAdjacentHTML\s*\(`), "calls insertAdjacentHTML"},
	{regexp.MustCompile(`\bdocument\.write(?:ln)?\s*\(`), "calls document.write"},
}

func IsScript(p string) bool {
	if strings.HasSuffix(p, ".d.ts") {
		return false
	}
	switch ext(p) {
	case ".ts", ".tsx", ".mts", ".cts", ".js", ".jsx", ".mjs", ".cjs":
		return true
	}
	return false
}

func ScanScript(src []byte) []Hit {
	blank := lex.BlankJS(src, lex.CommentsAndStrings)
	var hits []Hit
	for _, p := range tsUnsafe {
		for _, loc := range p.re.FindAllIndex(blank, -1) {
			hits = append(hits, Hit{lineOf(blank, loc[0]), p.msg})
		}
	}
	slices.SortFunc(hits, func(a, b Hit) int { return a.Line - b.Line })
	return hits
}

func ParseAllowlist(data []byte) []string {
	var out []string
	for l := range strings.SplitSeq(string(data), "\n") {
		l, _, _ = strings.Cut(l, "#")
		if l = strings.TrimSpace(l); l != "" {
			out = append(out, l)
		}
	}
	return out
}

func (c *ctx) checkUnsafe() {
	var allowed []string
	switch c.r.Kind(AllowlistPath) {
	case repo.None:
	case repo.File:
		if data, ok := c.read(AllowlistPath); ok {
			allowed = ParseAllowlist(data)
		}
	default:
		c.add("REPO-READ", AllowlistPath, "is not a regular file")
	}
	for _, a := range allowed {
		if c.r.Kind(a) != repo.File {
			c.addf("SEC-UNSAFE", AllowlistPath, "lists %s, which is not a regular file of the repository", a)
		}
	}
	for _, f := range c.r.Files() {
		var scan func([]byte) []Hit
		switch {
		case strings.HasSuffix(f.Path, ".go"):
			scan = ScanGo
		case IsScript(f.Path):
			scan = ScanScript
		default:
			continue
		}
		if slices.Contains(allowed, f.Path) {
			continue
		}
		data, ok := c.read(f.Path)
		if !ok {
			continue
		}
		for _, h := range scan(data) {
			c.addf("SEC-UNSAFE", f.Path, "line %d %s", h.Line, h.Message)
		}
	}
}

var (
	hexColor     = regexp.MustCompile(`(?:^|[\s"'\x60(:,\[=])#(?:[0-9a-fA-F]{8}|[0-9a-fA-F]{6}|[0-9a-fA-F]{3,4})\b`)
	colorFunc    = regexp.MustCompile(`\b(?:rgba?|hsla?|hwb|oklch|oklab)\(`)
	paletteClass = regexp.MustCompile(`\b(?:bg|text|border(?:-[xytrblse])?|ring(?:-offset)?|outline|fill|stroke|from|via|to|decoration|divide|placeholder|caret|accent|shadow)-(?:(?:slate|gray|zinc|neutral|stone|red|orange|amber|yellow|lime|green|emerald|teal|cyan|sky|blue|indigo|violet|purple|fuchsia|pink|rose)-(?:50|[1-9]00|950)|white|black)\b`)
	componentTSX = regexp.MustCompile(`\.tsx$`)
)

func IsComponent(p string) bool {
	base := path.Base(p)
	return componentTSX.MatchString(base) && !strings.HasSuffix(base, ".stories.tsx") &&
		!strings.HasSuffix(base, ".test.tsx") && !strings.HasSuffix(base, ".spec.tsx") && base != "index.tsx"
}

func underPackageSrc(p string) bool {
	parts := strings.Split(p, "/")
	return len(parts) >= 4 && parts[0] == "packages" && parts[2] == "src"
}

func ScanColors(p string, src []byte) []Hit {
	var text, inString []byte
	switch {
	case ext(p) == ".css":
		text = lex.BlankCSS(src)
	case IsScript(p):
		text = lex.BlankJS(src, lex.Comments)
		inString = lex.BlankJS(src, lex.CommentsAndStrings)
	default:
		return nil
	}
	var hits []Hit
	for _, re := range []*regexp.Regexp{hexColor, colorFunc, paletteClass} {
		for _, loc := range re.FindAllIndex(text, -1) {
			match := string(text[loc[0]:loc[1]])
			trimmed := strings.TrimLeft(match, " \t\n\"'`(:,[=")
			start := loc[1] - len(trimmed)
			if inString != nil && (inString[start] != ' ' || text[start] == ' ') {
				continue
			}
			hits = append(hits, Hit{lineOf(text, start), fmt.Sprintf("raw colour %q", trimmed)})
		}
	}
	slices.SortFunc(hits, func(a, b Hit) int { return a.Line - b.Line })
	return hits
}

func (c *ctx) checkUI() {
	if !c.cfg.Checks.UI {
		return
	}
	for _, f := range c.r.Files() {
		if underPackageSrc(f.Path) && IsComponent(f.Path) {
			story := strings.TrimSuffix(f.Path, ".tsx") + ".stories.tsx"
			if c.r.Kind(story) != repo.File {
				c.addf("UI-STORIES", f.Path, "has no %s", path.Base(story))
			}
		}
		if !strings.HasPrefix(f.Path, "packages/") || strings.HasPrefix(f.Path, "packages/tokens/") {
			continue
		}
		if ext(f.Path) != ".css" && !IsScript(f.Path) {
			continue
		}
		data, ok := c.read(f.Path)
		if !ok {
			continue
		}
		for _, h := range ScanColors(f.Path, data) {
			c.addf("UI-TOKENS", f.Path, "line %d: %s", h.Line, h.Message)
		}
	}
}
