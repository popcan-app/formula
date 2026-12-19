package check

import (
	"bytes"
	"fmt"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/popcan-app/formula/internal/lex"
)

const maxTagBytes = 8 << 10

var (
	positiveTabIndex = regexp.MustCompile(`(?i)\btabindex\s*(?:=\s*\{?|:)\s*["'\x60]?\s*\+?0*[1-9]`)
	imgOpen          = regexp.MustCompile(`(?i)<img(?:[\s/>]|$)`)
	imgNamed         = regexp.MustCompile(`(?i)(?:^|[\s{])(?:alt|aria-label|aria-labelledby|title)(?:\s*=|[\s/]|$)|\{\s*\.\.\.|\brole\s*=\s*\{?\s*["'\x60](?:presentation|none)["'\x60]`)
	userScalable     = regexp.MustCompile(`(?i)\buser-scalable\s*=\s*["']?\s*(?:no|0)\b`)
	maximumScale     = regexp.MustCompile(`(?i)\bmaximum-scale\s*=\s*["']?\s*([0-9]+(?:\.[0-9]*)?|\.[0-9]+)`)
	outlineNone      = regexp.MustCompile(`(?:^|[\s"'\x60:!])outline-none(?:$|[\s"'\x60!;])`)
)

func IsMarkup(p string) bool {
	switch ext(p) {
	case ".html", ".htm":
		return true
	}
	return false
}

func isTestFile(p string) bool {
	base := path.Base(p)
	return strings.Contains(base, ".test.") || strings.Contains(base, ".spec.")
}

type a11yText struct {
	code   []byte
	blank  []byte
	script bool
}

func newA11yText(p string, src []byte) (a11yText, bool) {
	switch {
	case IsScript(p):
		return a11yText{lex.BlankJS(src, lex.Comments), lex.BlankJS(src, lex.CommentsAndStrings), true}, true
	case IsMarkup(p):
		return a11yText{code: blankHTMLComments(src)}, true
	case ext(p) == ".css":
		return a11yText{code: lex.BlankCSS(src)}, true
	}
	return a11yText{}, false
}

func (t a11yText) inString(i int) bool {
	return t.script && t.blank[i] == ' ' && t.code[i] != ' '
}

func blankHTMLComments(src []byte) []byte {
	out := slices.Clone(src)
	for i := 0; i+3 < len(out); i++ {
		if string(out[i:i+4]) != "<!--" {
			continue
		}
		end := len(out)
		if j := bytes.Index(out[i+4:], []byte("-->")); j >= 0 {
			end = i + 4 + j + 3
		}
		for k := i; k < end; k++ {
			if out[k] != '\n' {
				out[k] = ' '
			}
		}
		i = end - 1
	}
	return out
}

func ScanTabIndex(p string, src []byte) []Hit {
	t, ok := newA11yText(p, src)
	if !ok || ext(p) == ".css" {
		return nil
	}
	var hits []Hit
	for _, loc := range positiveTabIndex.FindAllIndex(t.code, -1) {
		if t.inString(loc[0]) || loc[0] > 0 && t.code[loc[0]-1] == '-' {
			continue
		}
		hits = append(hits, Hit{lineOf(t.code, loc[0]), "positive tabindex"})
	}
	return hits
}

func ScanImgAlt(p string, src []byte) []Hit {
	t, ok := newA11yText(p, src)
	if !ok || ext(p) == ".css" {
		return nil
	}
	var hits []Hit
	seen := 0
	for _, loc := range imgOpen.FindAllIndex(t.code, -1) {
		if loc[0] < seen || t.inString(loc[0]) {
			continue
		}
		from := loc[0] + len("<img")
		body, closed := tagBody(t.code, from, t.script)
		seen = min(len(t.code), from+maxTagBytes)
		if closed {
			seen = from + len(body)
		}
		if !closed || imgNamed.Match(body) {
			continue
		}
		hits = append(hits, Hit{lineOf(t.code, loc[0]), "<img> without alt"})
	}
	return hits
}

func tagBody(src []byte, from int, jsx bool) ([]byte, bool) {
	end := min(len(src), from+maxTagBytes)
	depth := 0
	for i := from; i < end; i++ {
		switch c := src[i]; {
		case c == '"' || c == '\'' || jsx && c == '`':
			j := i + 1
			for j < end && src[j] != c {
				j++
			}
			i = j
		case jsx && c == '{':
			depth++
		case jsx && c == '}' && depth > 0:
			depth--
		case c == '>' && depth == 0:
			return src[from:i], true
		}
	}
	return nil, false
}

func ScanZoom(p string, src []byte) []Hit {
	t, ok := newA11yText(p, src)
	if !ok || ext(p) == ".css" {
		return nil
	}
	var hits []Hit
	for _, loc := range userScalable.FindAllIndex(t.code, -1) {
		hits = append(hits, Hit{lineOf(t.code, loc[0]), "viewport sets user-scalable=no"})
	}
	for _, m := range maximumScale.FindAllSubmatchIndex(t.code, -1) {
		v, err := strconv.ParseFloat(string(t.code[m[2]:m[3]]), 64)
		if err != nil || v >= 2 {
			continue
		}
		hits = append(hits, Hit{lineOf(t.code, m[0]), fmt.Sprintf("viewport sets maximum-scale=%s, below 2", t.code[m[2]:m[3]])})
	}
	slices.SortStableFunc(hits, func(a, b Hit) int { return a.Line - b.Line })
	return hits
}

func ScanOutline(p string, src []byte) []Hit {
	t, ok := newA11yText(p, src)
	if !ok {
		return nil
	}
	var hits []Hit
	for _, loc := range outlineNone.FindAllIndex(t.code, -1) {
		start := loc[0] + strings.Index(string(t.code[loc[0]:loc[1]]), "outline-none")
		if t.script && !t.inString(start) {
			continue
		}
		hits = append(hits, Hit{lineOf(t.code, start), "outline-none removes the focus outline in forced-colours mode"})
	}
	return hits
}

func (c *ctx) checkA11y() {
	type scan struct {
		id string
		fn func(string, []byte) []Hit
	}
	scans := []scan{{"A11Y-ALT", ScanImgAlt}, {"A11Y-TABINDEX", ScanTabIndex}, {"A11Y-ZOOM", ScanZoom}}
	if c.cfg.Checks.UI {
		scans = append(scans, scan{"A11Y-OUTLINE", ScanOutline})
	}
	for _, f := range c.r.Files() {
		wanted := IsScript(f.Path) || IsMarkup(f.Path) || ext(f.Path) == ".css" && c.cfg.Checks.UI
		if !wanted || isTestFile(f.Path) {
			continue
		}
		data, ok := c.read(f.Path)
		if !ok {
			continue
		}
		for _, s := range scans {
			for _, h := range s.fn(f.Path, data) {
				c.addf(s.id, f.Path, "line %d: %s", h.Line, h.Message)
			}
		}
	}
}
