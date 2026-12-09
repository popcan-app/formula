package check

import (
	"bytes"
	"maps"
	"regexp"
	"slices"
	"strings"

	"github.com/popcan-app/formula/internal/repo"
)

const RulesPath = "docs/RULES.md"

func firstLineOf(b []byte) string {
	if i := bytes.IndexByte(b, '\n'); i >= 0 {
		b = b[:i]
	}
	return strings.TrimRight(string(b), "\r")
}

func (c *ctx) checkRules() {
	switch c.r.Kind(RulesPath) {
	case repo.None:
		c.add("RULES-COPY", RulesPath, "missing")
		return
	case repo.File:
	default:
		c.add("RULES-COPY", RulesPath, "is not a regular file (never followed)")
		return
	}
	data, ok := c.read(RulesPath)
	if !ok {
		return
	}
	want := firstLineOf(c.a.Rules)
	switch got := firstLineOf(data); {
	case got != want:
		c.addf("RULES-COPY", RulesPath, "is another version: first line %q, want %q", clip(got), want)
	case !bytes.Equal(data, c.a.Rules):
		c.add("RULES-COPY", RulesPath, "differs from the copy embedded in formula")
	}
}

func clip(s string) string {
	if len(s) > 60 {
		return s[:60] + "..."
	}
	return s
}

func FirstParagraph(md string) string {
	lines := strings.Split(strings.ReplaceAll(md, "\r\n", "\n"), "\n")
	var para []string
	inComment := false
	for _, l := range lines {
		t := strings.TrimSpace(l)
		if inComment {
			if strings.Contains(t, "-->") {
				inComment = false
			}
			continue
		}
		if len(para) == 0 {
			switch {
			case t == "", strings.HasPrefix(t, "#"):
				continue
			case strings.HasPrefix(t, "<!--"):
				inComment = !strings.Contains(t, "-->")
				continue
			}
		}
		if t == "" {
			break
		}
		para = append(para, t)
	}
	return strings.Join(para, " ")
}

func hasLine(data []byte, want string) bool {
	for l := range strings.SplitSeq(string(data), "\n") {
		if strings.TrimSpace(l) == want {
			return true
		}
	}
	return false
}

func (c *ctx) checkAgents() {
	if c.r.Kind("AGENTS.md") != repo.File {
		c.add("RULES-AGENTS", "AGENTS.md", "missing or not a regular file")
	} else if data, ok := c.read("AGENTS.md"); ok && !strings.Contains(FirstParagraph(string(data)), RulesPath) {
		c.add("RULES-AGENTS", "AGENTS.md", "the first paragraph does not link docs/RULES.md")
	}
	if c.r.Kind("CLAUDE.md") != repo.File {
		c.add("RULES-AGENTS", "CLAUDE.md", "missing or not a regular file")
		return
	}
	data, ok := c.read("CLAUDE.md")
	if !ok {
		return
	}
	for _, l := range ClaudeLines {
		if !hasLine(data, l) {
			c.addf("RULES-AGENTS", "CLAUDE.md", "lacks the line %s", l)
		}
	}
}

var ClaudeLines = []string{"@docs/RULES.md", "@AGENTS.md"}

func requiredScripts(c *ctx) []string {
	var req []string
	if c.hasGo() && c.fuzzEnabled() {
		req = append(req, "fuzz.sh")
	}
	if c.r.Kind("siblings.toml") != repo.None {
		req = append(req, "siblings-refs.sh")
	}
	if c.entry != nil && c.entry.Public() {
		req = append(req, claScript)
	}
	return req
}

func (c *ctx) checkShared() {
	req := requiredScripts(c)
	for _, name := range slices.Sorted(maps.Keys(c.a.Shared)) {
		rel := "scripts/" + name
		switch c.r.Kind(rel) {
		case repo.None:
			if slices.Contains(req, name) {
				c.add("SHARED-SCRIPTS", rel, "missing")
			}
			continue
		case repo.File:
		default:
			c.add("SHARED-SCRIPTS", rel, "is not a regular file")
			continue
		}
		if data, ok := c.read(rel); ok && !bytes.Equal(data, c.a.Shared[name]) {
			c.add("SHARED-SCRIPTS", rel, "differs from formula's shared/"+name)
		}
	}
}

var (
	makeVar       = regexp.MustCompile(`^([A-Za-z_][A-Za-z0-9_]*)\s*(?:\?|:|::|\+)?=\s*(.*)$`)
	makeTarget    = regexp.MustCompile(`^([A-Za-z0-9_./%-]+(?:\s+[A-Za-z0-9_./%-]+)*)\s*::?\s*([^=].*)?$`)
	makeRef       = regexp.MustCompile(`\$[({]([A-Za-z_][A-Za-z0-9_]*)[)}]`)
	formulaInvoke = regexp.MustCompile(`(?:\bformula|cmd/formula)\b[^;&|]*\bcheck\b`)
	shellQuoted   = regexp.MustCompile(`"(?:[^"\\]|\\.)*"|'[^']*'`)
	shellSplit    = regexp.MustCompile(`&&|\|\||[;|\n]`)
	shellKeyword  = regexp.MustCompile(`^(?:(?:then|else|do|if|while|until|elif|!)\s+)+`)
)

type makefile struct {
	vars    map[string]string
	prereqs map[string][]string
	recipes map[string][]string
}

func ParseMakefile(src string) makefile {
	m := makefile{vars: map[string]string{}, prereqs: map[string][]string{}, recipes: map[string][]string{}}
	var current []string
	var pending string
	for raw := range strings.SplitSeq(strings.ReplaceAll(src, "\r\n", "\n"), "\n") {
		if before, ok := strings.CutSuffix(raw, "\\"); ok {
			pending += before + " "
			continue
		}
		line := pending + raw
		pending = ""
		if strings.HasPrefix(line, "\t") {
			r := strings.TrimSpace(line)
			if strings.HasPrefix(strings.TrimLeft(r, "@-+ \t"), "#") {
				continue
			}
			for _, t := range current {
				m.recipes[t] = append(m.recipes[t], r)
			}
			continue
		}
		t := strings.TrimSpace(stripMakeComment(line))
		if t == "" {
			continue
		}
		if v := makeVar.FindStringSubmatch(t); v != nil {
			m.vars[v[1]] = v[2]
			current = nil
			continue
		}
		if tg := makeTarget.FindStringSubmatch(t); tg != nil {
			current = strings.Fields(tg[1])
			rest, recipe, hasRecipe := strings.Cut(tg[2], ";")
			for _, name := range current {
				m.prereqs[name] = append(m.prereqs[name], strings.Fields(strings.ReplaceAll(rest, "|", " "))...)
				if hasRecipe {
					m.recipes[name] = append(m.recipes[name], strings.TrimSpace(recipe))
				}
			}
			continue
		}
		current = nil
	}
	return m
}

func stripMakeComment(s string) string {
	if before, _, ok := strings.Cut(s, "#"); ok {
		return before
	}
	return s
}

func (m makefile) expand(s string) string {
	for range 4 {
		next := makeRef.ReplaceAllStringFunc(s, func(ref string) string {
			name := makeRef.FindStringSubmatch(ref)[1]
			if v, ok := m.vars[name]; ok {
				return v
			}
			return ref
		})
		if next == s {
			break
		}
		s = next
	}
	return strings.ReplaceAll(s, "$$", "$")
}

func (m makefile) RunsFormula(target string) bool {
	seen := map[string]bool{}
	queue := []string{target}
	for len(queue) > 0 && len(seen) < 256 {
		t := queue[0]
		queue = queue[1:]
		if seen[t] {
			continue
		}
		seen[t] = true
		for _, line := range m.recipes[t] {
			if invokesFormula(m.expand(line)) {
				return true
			}
		}
		queue = append(queue, m.prereqs[t]...)
	}
	return false
}

func invokesFormula(line string) bool {
	line = shellQuoted.ReplaceAllString(line, `""`)
	if i := strings.Index(line, " #"); i >= 0 {
		line = line[:i]
	}
	for _, cmd := range shellSplit.Split(line, -1) {
		cmd = shellKeyword.ReplaceAllString(strings.TrimSpace(strings.TrimLeft(cmd, "@-+ \t")), "")
		if strings.HasPrefix(cmd, "#") {
			break
		}
		word, _, _ := strings.Cut(cmd, " ")
		if word == "echo" || word == "printf" || word == ":" {
			continue
		}
		if formulaInvoke.MatchString(cmd) {
			return true
		}
	}
	return false
}

func (c *ctx) checkGate() {
	name := ""
	for _, n := range []string{"GNUmakefile", "Makefile"} {
		if c.r.Kind(n) != repo.None {
			name = n
			break
		}
	}
	if name == "" {
		c.add("SHARED-GATE", "Makefile", "missing: the gate is make check")
		return
	}
	data, ok := c.read(name)
	if !ok {
		return
	}
	m := ParseMakefile(string(data))
	if _, ok := m.prereqs["check"]; !ok {
		c.add("SHARED-GATE", name, "has no check target")
		return
	}
	if !m.RunsFormula("check") {
		c.add("SHARED-GATE", name, "the check target does not run formula check")
	}
}
