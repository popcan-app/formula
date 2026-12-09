package formula

import (
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func acceptance(login string) string {
	return "I have read and agree to the Popcan Contributor License Agreement, version 1 (CLA.md).\n\nGitHub account: " + login + "\n"
}

func TestCLAVersion(t *testing.T) {
	agreement, account, _ := strings.Cut(strings.TrimSpace(acceptance("<login>")), "\n\n")
	for p, want := range map[string]string{
		"CLA.md":              "\nVersion 1\n",
		"CONTRIBUTING.md":     "\n   " + agreement + "\n\n   " + account + "\n",
		"shared/check-cla.sh": "\nversion=1\n",
	} {
		data, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(data), want) {
			t.Errorf("%s lacks %q", p, want)
		}
	}
}

func TestCheckCLA(t *testing.T) {
	script, err := os.ReadFile(filepath.Join("shared", "check-cla.sh"))
	if err != nil {
		t.Fatal(err)
	}
	type files = map[string]string
	tests := []struct {
		name, author, association string
		base, pr                  files
		noMerge                   bool
		want                      string
	}{
		{name: "owner", author: "jane", association: "OWNER"},
		{name: "member", author: "jane", association: "MEMBER"},
		{name: "dependabot", author: "dependabot[bot]", association: "NONE"},
		{name: "dependabot without the suffix", author: "dependabot", association: "NONE", want: "cla/dependabot.md is missing"},
		{name: "another bot", author: "renovate[bot]", association: "NONE", want: "PR_AUTHOR is not"},
		{name: "accepts in this pull request", author: "jane", association: "FIRST_TIME_CONTRIBUTOR", pr: files{"cla/jane.md": acceptance("jane")}},
		{name: "accepted before", author: "jane", association: "CONTRIBUTOR", base: files{"cla/jane.md": acceptance("jane")}},
		{name: "login in capitals", author: "Jane-Doe", association: "NONE", pr: files{"cla/jane-doe.md": acceptance("jane-doe")}},
		{name: "no final newline", author: "jane", association: "NONE", pr: files{"cla/jane.md": strings.TrimSuffix(acceptance("jane"), "\n")}},
		{name: "no file", author: "jane", association: "NONE", want: "cla/jane.md is missing"},
		{name: "collaborator without a file", author: "jane", association: "COLLABORATOR", want: "cla/jane.md is missing"},
		{name: "no association", author: "jane", want: "cla/jane.md is missing"},
		{name: "association in lower case", author: "jane", association: "member", want: "cla/jane.md is missing"},
		{name: "association with a newline", author: "jane", association: "NONE\nMEMBER", want: "cla/jane.md is missing"},
		{name: "file of somebody else", author: "jane", association: "NONE", base: files{"cla/john.md": acceptance("john")}, want: "cla/jane.md is missing"},
		{name: "text names somebody else", author: "jane", association: "NONE", pr: files{"cla/jane.md": acceptance("john")}, want: "is not a plain file with the text"},
		{name: "another version", author: "jane", association: "NONE", pr: files{"cla/jane.md": strings.Replace(acceptance("jane"), "version 1", "version 0", 1)}, want: "is not a plain file with the text"},
		{name: "text with a reservation", author: "jane", association: "NONE", pr: files{"cla/jane.md": acceptance("jane") + "Except section 2.\n"}, want: "is not a plain file with the text"},
		{name: "empty file", author: "jane", association: "NONE", pr: files{"cla/jane.md": ""}, want: "is not a plain file with the text"},
		{name: "symlink", author: "jane", association: "NONE", base: files{"cla/john.md": acceptance("jane")}, pr: files{"cla/jane.md": "-> john.md"}, want: "is not a plain file with the text"},
		{name: "accepts for somebody else too", author: "jane", association: "NONE", pr: files{"cla/jane.md": acceptance("jane"), "cla/john.md": acceptance("john")}, want: "other than cla/jane.md"},
		{name: "removes somebody else", author: "jane", association: "NONE", base: files{"cla/jane.md": acceptance("jane"), "cla/john.md": acceptance("john")}, pr: files{"cla/john.md": "-"}, want: "other than cla/jane.md"},
		{name: "hostile file name", author: "jane", association: "NONE", pr: files{"cla/jane.md": acceptance("jane"), "cla/$(touch pwned)\n.md": "x"}, want: "other than cla/jane.md"},
		{name: "directory in capitals", author: "jane", association: "NONE", base: files{"cla/jane.md": acceptance("jane")}, pr: files{"CLA/John.md": "x"}, want: "other than cla/jane.md"},
		{name: "empty login", association: "NONE", want: "PR_AUTHOR is not"},
		{name: "empty login of a member", association: "MEMBER", want: "PR_AUTHOR is not"},
		{name: "path in the login", author: "../CLA", association: "NONE", want: "PR_AUTHOR is not"},
		{name: "command in the login", author: "$(touch pwned)", association: "NONE", want: "PR_AUTHOR is not"},
		{name: "option as the login", author: "--help", association: "NONE", want: "PR_AUTHOR is not"},
		{name: "two lines in the login", author: "jane\njohn", association: "NONE", want: "PR_AUTHOR is not"},
		{name: "login too long", author: strings.Repeat("a", 40), association: "NONE", want: "PR_AUTHOR is not"},
		{name: "not a merge commit", author: "jane", association: "NONE", base: files{"cla/jane.md": acceptance("jane")}, noMerge: true, want: "HEAD is not the merge commit"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			env := append(os.Environ(),
				"GIT_CONFIG_GLOBAL="+os.DevNull, "GIT_CONFIG_NOSYSTEM=1",
				"GIT_AUTHOR_NAME=Test", "GIT_AUTHOR_EMAIL=test@example.com", "GIT_COMMITTER_NAME=Test", "GIT_COMMITTER_EMAIL=test@example.com",
				"PR_AUTHOR="+tt.author, "PR_ASSOCIATION="+tt.association)
			git := func(stdin string, args ...string) string {
				t.Helper()
				cmd := exec.CommandContext(t.Context(), "git", args...)
				cmd.Dir, cmd.Env, cmd.Stdin = dir, env, strings.NewReader(stdin)
				out, err := cmd.Output()
				if err != nil {
					t.Fatalf("git %s: %v", args[0], err)
				}
				return strings.TrimSpace(string(out))
			}
			commit := func(changes files, parents ...string) string {
				t.Helper()
				for p, content := range changes {
					mode := "100644"
					if target, ok := strings.CutPrefix(content, "-> "); ok {
						mode, content = "120000", target
					}
					if content == "-" {
						git("0 0000000000000000000000000000000000000000\t"+p+"\x00", "update-index", "-z", "--index-info")
						continue
					}
					git(mode+" "+git(content, "hash-object", "-w", "--stdin")+"\t"+p+"\x00", "update-index", "-z", "--index-info")
				}
				args := []string{"commit-tree", "-m", "test", git("", "write-tree")}
				for _, p := range parents {
					args = append(args, "-p", p)
				}
				return git("", args...)
			}
			git("", "init", "-q", "-b", "main")
			base := commit(files{"README.md": "x"})
			if tt.base != nil {
				base = commit(tt.base, base)
			}
			head := base
			if !tt.noMerge {
				changes := files{"code.txt": "y"}
				maps.Copy(changes, tt.pr)
				head = commit(changes, base)
				head = commit(nil, base, head)
			}
			git("", "update-ref", "HEAD", head)

			if err := os.Mkdir(filepath.Join(dir, "scripts"), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(dir, "scripts", "check-cla.sh"), script, 0o755); err != nil {
				t.Fatal(err)
			}
			cmd := exec.CommandContext(t.Context(), "bash", "scripts/check-cla.sh")
			cmd.Dir, cmd.Env = dir, env
			out, err := cmd.CombinedOutput()
			if (err == nil) != (tt.want == "") || !strings.Contains(string(out), tt.want) {
				t.Errorf("err = %v, want failure with %q; output:\n%s", err, tt.want, out)
			}
			if _, err := os.Stat(filepath.Join(dir, "pwned")); err == nil {
				t.Error("a field of the event was executed")
			}
		})
	}
}
