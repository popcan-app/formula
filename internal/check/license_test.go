package check

import (
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/popcan-app/formula/internal/config"
)

func TestNoticeProblems(t *testing.T) {
	tests := []struct {
		name, notice string
		want         []string
	}{
		{"both lines", "demo\n" + ShieldNotice + "\n\nThird parties\n", nil},
		{"only the lines, no final newline", ShieldNotice, nil},
		{"empty", "", []string{"lacks the line", "lacks the line"}},
		{"no line of business", requiredNotice + "\n", []string{"lacks the line"}},
		{"no required notice", lineOfBusiness + "\n", []string{"lacks the line"}},
		{"wrong order", lineOfBusiness + "\n" + requiredNotice + "\n", []string{"not directly below"}},
		{"apart", requiredNotice + "\n\n" + lineOfBusiness + "\n", []string{"not directly below"}},
		{"indented", "  " + requiredNotice + "\n  " + lineOfBusiness + "\n", []string{"lacks the line", "lacks the line"}},
		{"markdown quote", "> " + requiredNotice + "\n> " + lineOfBusiness + "\n", []string{"lacks the line", "lacks the line"}},
		{"crlf", strings.ReplaceAll(ShieldNotice+"\n", "\n", "\r\n"), []string{"lacks the line", "lacks the line", "another", "another"}},
		{"another holder", ShieldNotice + "\nRequired Notice: Copyright 2026 Popcan (https://popcan.app)\n", []string{"another \"Required Notice\" line"}},
		{"another business", ShieldNotice + "\nLicensor Line of Business: something else\n", []string{"another \"Licensor Line of Business\" line"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := noticeProblems(tt.notice)
			if len(got) != len(tt.want) {
				t.Fatalf("got %q, want %q", got, tt.want)
			}
			for i, w := range tt.want {
				if !strings.Contains(got[i], w) {
					t.Errorf("got %q, want %q", got[i], w)
				}
			}
			if HasShieldNotice([]byte(tt.notice)) != (len(tt.want) == 0) {
				t.Errorf("HasShieldNotice disagrees with %q", got)
			}
		})
	}
}

func TestPublicRepositoryFiles(t *testing.T) {
	a := testAssets(t)
	a.Registry.Repos["openrepo"] = config.Entry{Name: "openrepo", Status: "active", Stack: "ts", Visibility: "public", License: config.Apache}
	const workflow = ".github/workflows/ci.yml"
	apache, shield, gpl := string(a.Licenses[config.Apache]), string(a.Licenses[config.Shield]), string(a.Licenses[config.GPL])
	base := func(repo, license, pkg string) map[string]string {
		return map[string]string{
			"formula.toml":    "[repo]\nname = \"" + repo + "\"\n",
			"LICENSE":         license,
			"package.json":    `{"private": true, "license": "` + pkg + `"}`,
			"CLA.md":          string(a.Contributing["CLA.md"]),
			"CONTRIBUTING.md": string(a.Contributing["CONTRIBUTING.md"]),
			workflow:          "      - run: bash scripts/check-cla.sh\n",
		}
	}
	open := base("openrepo", apache, "Apache-2.0")
	closed := base("goodshield", shield, "SEE LICENSE IN LICENSE")
	closed["LICENSES/Apache-2.0.txt"] = apache
	closed["NOTICE"] = ShieldNotice + "\n"
	copyleft := base("goodgpl", gpl, "GPL-3.0-only")
	copyleft["LICENSES/Apache-2.0.txt"] = apache
	copyleft["NOTICE"] = "goodgpl\n"
	a.Registry.Repos["mixed"] = config.Entry{Name: "mixed", Status: "active", Stack: "image", Visibility: "public", License: config.Apache, GPL: []string{"speak"}}
	mixed := base("mixed", apache, "Apache-2.0")
	mixed["NOTICE"] = "mixed\n\nspeak/ is a separate program under GPL-3.0-or-later.\n"
	mixed["speak/LICENSE"] = gpl
	mixed["speak/NOTICE"] = "speak links example-library (GPL-3.0-or-later).\n"
	tests := []struct {
		name   string
		files  map[string]string
		change map[string]string
		want   []string
	}{
		{"apache", open, nil, nil},
		{"shield", closed, nil, nil},
		{"gpl", copyleft, nil, nil},
		{"gpl with the apache text", copyleft, map[string]string{"LICENSE": apache}, []string{"LIC-FILES LICENSE: differs from the copy embedded in formula"}},
		{"gpl with an added term", copyleft, map[string]string{"LICENSE": gpl + "No commercial use.\n"}, []string{"LIC-FILES LICENSE: differs from the copy embedded in formula"}},
		{"gpl without notice", copyleft, map[string]string{"NOTICE": ""}, []string{"LIC-FILES NOTICE: missing: a GPL-3.0-only repository"}},
		{"gpl with the shield notice", copyleft, map[string]string{"NOTICE": "goodgpl\n" + ShieldNotice + "\n"}, []string{"LIC-FILES NOTICE: has a \"Licensor Line of Business\" line", "LIC-FILES NOTICE: has a \"Required Notice\" line"}},
		{"gpl without the apache text", copyleft, map[string]string{"LICENSES/Apache-2.0.txt": ""}, []string{"LIC-FILES LICENSES/Apache-2.0.txt: missing"}},
		{"gpl package says or later", copyleft, map[string]string{"package.json": `{"private": true, "license": "GPL-3.0-or-later"}`}, []string{`license is "GPL-3.0-or-later", want "GPL-3.0-only"`}},
		{"gpl without the agreement", copyleft, map[string]string{"CLA.md": ""}, []string{"LIC-CLA CLA.md: missing"}},
		{"gpl text in an apache repository", open, map[string]string{"LICENSE": gpl}, []string{"LIC-FILES LICENSE: differs from the copy embedded in formula"}},
		{"gpl folder", mixed, nil, nil},
		{"gpl folder without its license", mixed, map[string]string{"speak/LICENSE": ""}, []string{"LIC-FILES speak/LICENSE: missing"}},
		{"gpl folder with the apache text", mixed, map[string]string{"speak/LICENSE": apache}, []string{"LIC-FILES speak/LICENSE: differs from the copy embedded in formula"}},
		{"gpl folder without its notice", mixed, map[string]string{"speak/NOTICE": ""}, []string{"LIC-FILES speak/NOTICE: missing: a GPL program names"}},
		{"gpl folder the notice hides", mixed, map[string]string{"NOTICE": "mixed\n"}, []string{"LIC-FILES NOTICE: lacks \"speak/ is a separate program under GPL-3.0-or-later\""}},
		{"gpl folder without any notice", mixed, map[string]string{"NOTICE": ""}, []string{"LIC-FILES NOTICE: missing: an image repository"}},
		{"gpl text over the whole repository", mixed, map[string]string{"LICENSE": gpl}, []string{"LIC-FILES LICENSE: differs from the copy embedded in formula"}},
		{"apache with the shield text", open, map[string]string{"LICENSE": shield}, []string{"LIC-FILES LICENSE: differs from the copy embedded in formula"}},
		{"shield with the apache text", closed, map[string]string{"LICENSE": apache}, []string{"LIC-FILES LICENSE: differs from the copy embedded in formula"}},
		{"shield with altered terms", closed, map[string]string{"LICENSE": shield + "Any use is allowed.\n"}, []string{"LIC-FILES LICENSE: differs from the copy embedded in formula"}},
		{"no license", closed, map[string]string{"LICENSE": ""}, []string{"LIC-FILES LICENSE: missing"}},
		{"no apache text", closed, map[string]string{"LICENSES/Apache-2.0.txt": ""}, []string{"LIC-FILES LICENSES/Apache-2.0.txt: missing"}},
		{"no notice", closed, map[string]string{"NOTICE": ""}, []string{"LIC-FILES NOTICE: missing: it carries the lines"}},
		{"shield package says apache", closed, map[string]string{"package.json": `{"private": true, "license": "Apache-2.0"}`}, []string{`LIC-FILES package.json: license is "Apache-2.0", want "SEE LICENSE IN LICENSE"`}},
		{"shield package says the SPDX reference", closed, map[string]string{"package.json": `{"private": true, "license": "LicenseRef-PolyForm-Shield-1.0.0"}`}, []string{`want "SEE LICENSE IN LICENSE"`}},
		{"apache package says see license", open, map[string]string{"package.json": `{"private": true, "license": "SEE LICENSE IN LICENSE"}`}, []string{`want "Apache-2.0"`}},
		{"apache without the agreement", open, map[string]string{"CLA.md": ""}, []string{"LIC-CLA CLA.md: missing"}},
		{"edited agreement", closed, map[string]string{"CLA.md": "# CLA\n"}, []string{"LIC-CLA CLA.md: differs"}},
		{"no job", open, map[string]string{workflow: ""}, []string{"LIC-CLA .github/workflows: no workflow runs scripts/check-cla.sh"}},
		{"commented job", open, map[string]string{workflow: "  # - run: bash scripts/check-cla.sh\n"}, []string{"LIC-CLA .github/workflows: no workflow runs scripts/check-cla.sh"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			files := maps.Clone(tt.files)
			maps.Copy(files, tt.change)
			dir := t.TempDir()
			for p, content := range files {
				if content == "" {
					continue
				}
				full := filepath.Join(dir, p)
				if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			rep, err := Run(dir, a)
			if err != nil {
				t.Fatal(err)
			}
			var got []string
			for _, f := range rep.Findings {
				if strings.HasPrefix(f.Check, "LIC-") {
					got = append(got, f.Check+" "+f.Path+": "+f.Message)
				}
			}
			if len(got) != len(tt.want) || !slices.EqualFunc(got, tt.want, strings.Contains) {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}
