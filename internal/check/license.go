package check

import (
	"bytes"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"

	"github.com/popcan-app/formula/internal/config"
	"github.com/popcan-app/formula/internal/repo"
)

const (
	requiredNotice = "Required Notice: Copyright 2026 Jonas Danila (https://popcan.app)"
	lineOfBusiness = "Licensor Line of Business: Popcan virtual and cloud device platform (https://popcan.app)"
	ShieldNotice   = requiredNotice + "\n" + lineOfBusiness

	licensePath = "LICENSE"
	apachePath  = "LICENSES/Apache-2.0.txt"
	claScript   = "check-cla.sh"
	gplFolder   = "GPL-3.0-or-later"
)

var (
	licenseFile = regexp.MustCompile(`(?i)^(?:licen[cs]e|copying)(?:[.-].*)?$`)
	claStep     = regexp.MustCompile(`\bscripts/check-cla\.sh\b`)
)

func LicenseFiles(e config.Entry, a Assets) map[string][]byte {
	if !e.Public() {
		return nil
	}
	files := map[string][]byte{licensePath: a.Licenses[e.License]}
	if e.License != config.Apache {
		files[apachePath] = a.Licenses[config.Apache]
	}
	for _, folder := range e.GPL {
		files[folder+"/"+licensePath] = a.Licenses[config.GPL]
	}
	return files
}

func (c *ctx) checkLicense(m manifests) {
	if c.entry == nil {
		return
	}
	if c.entry.Public() {
		c.checkCopies("LIC-FILES", LicenseFiles(*c.entry, c.a))
		c.checkNotice()
		c.checkGPLFolders()
	} else {
		for _, e := range c.r.Children(".") {
			if licenseFile.MatchString(e.Path) {
				c.add("LIC-FILES", e.Path, "a private repository carries no license file")
			}
		}
	}
	want := c.entry.PackageLicense()
	for _, p := range m.packages {
		switch {
		case p.License == nil:
			c.addf("LIC-FILES", p.Rel, "lacks \"license\": %q", want)
		case *p.License != want:
			c.addf("LIC-FILES", p.Rel, "license is %q, want %q", *p.License, want)
		}
	}
}

func (c *ctx) checkNotice() {
	shield := c.entry.License == config.Shield
	if c.r.Kind("NOTICE") != repo.File {
		if shield {
			c.addf("LIC-FILES", "NOTICE", "missing: it carries the lines %q and %q", requiredNotice, lineOfBusiness)
		}
		if c.entry.License == config.GPL {
			c.addf("LIC-FILES", "NOTICE", "missing: a %s repository names the GPL libraries it links in NOTICE", config.GPL)
		}
		if c.entry.Stack == "image" {
			c.add("LIC-FILES", "NOTICE", "missing: an image repository lists its third-party components and licences in NOTICE")
		}
		return
	}
	gpl := c.entry.License == config.GPL
	if !shield && !gpl {
		return
	}
	data, ok := c.read("NOTICE")
	if !ok {
		return
	}
	if gpl {
		for _, line := range []string{requiredNotice, lineOfBusiness} {
			prefix, _, _ := strings.Cut(line, ":")
			if strings.Contains("\n"+string(data), "\n"+prefix+":") {
				c.addf("LIC-FILES", "NOTICE", "has a %q line: a %s repository adds no PolyForm terms", prefix, config.GPL)
			}
		}
		return
	}
	for _, problem := range noticeProblems(string(data)) {
		c.add("LIC-FILES", "NOTICE", problem)
	}
}

func (c *ctx) checkGPLFolders() {
	if len(c.entry.GPL) == 0 {
		return
	}
	notice := ""
	if c.r.Kind("NOTICE") == repo.File {
		data, _ := c.read("NOTICE")
		notice = string(data)
	}
	for _, folder := range c.entry.GPL {
		if c.r.Kind(folder+"/NOTICE") != repo.File {
			c.add("LIC-FILES", folder+"/NOTICE", "missing: a GPL program names the GPL libraries it links in its own NOTICE")
		}
		if notice != "" && !strings.Contains(notice, folder+"/ is a separate program under "+gplFolder) {
			c.addf("LIC-FILES", "NOTICE", "lacks \"%s/ is a separate program under %s\"", folder, gplFolder)
		}
	}
}

func noticeProblems(notice string) []string {
	var out []string
	lines := strings.Split(notice, "\n")
	for _, want := range []string{requiredNotice, lineOfBusiness} {
		if !slices.Contains(lines, want) {
			out = append(out, fmt.Sprintf("lacks the line %q", want))
		}
	}
	if len(out) == 0 && !strings.Contains("\n"+notice+"\n", "\n"+ShieldNotice+"\n") {
		out = append(out, fmt.Sprintf("%q is not directly below %q", lineOfBusiness, requiredNotice))
	}
	for _, line := range lines {
		for _, want := range []string{requiredNotice, lineOfBusiness} {
			prefix, _, _ := strings.Cut(want, ":")
			if strings.HasPrefix(line, prefix+":") && line != want {
				out = append(out, fmt.Sprintf("has another %q line", prefix))
			}
		}
	}
	return out
}

func HasShieldNotice(notice []byte) bool { return len(noticeProblems(string(notice))) == 0 }

func (c *ctx) checkCLA() {
	if c.entry == nil || !c.entry.Public() {
		return
	}
	c.checkCopies("LIC-CLA", c.a.Contributing)
	for _, wf := range c.workflows() {
		data, ok := c.read(wf)
		if !ok {
			continue
		}
		for line := range strings.SplitSeq(string(data), "\n") {
			if !strings.HasPrefix(strings.TrimSpace(line), "#") && claStep.MatchString(line) {
				return
			}
		}
	}
	c.add("LIC-CLA", ".github/workflows", "no workflow runs scripts/"+claScript)
}

func (c *ctx) checkCopies(id string, files map[string][]byte) {
	for _, rel := range slices.Sorted(maps.Keys(files)) {
		switch c.r.Kind(rel) {
		case repo.None:
			c.add(id, rel, "missing")
			continue
		case repo.File:
		default:
			c.add(id, rel, "is not a regular file")
			continue
		}
		if data, ok := c.read(rel); ok && !bytes.Equal(data, files[rel]) {
			c.add(id, rel, "differs from the copy embedded in formula")
		}
	}
}
