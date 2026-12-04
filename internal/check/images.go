package check

import (
	"fmt"
	"path"
	"regexp"
	"slices"
	"strings"
)

var (
	digestRef = regexp.MustCompile(`^[^@\s]+@sha256:[0-9a-f]{64}$`)
	argRef    = regexp.MustCompile(`\$\{([A-Za-z_][A-Za-z0-9_]*)(?:(:?-)([^}]*))?\}|\$([A-Za-z_][A-Za-z0-9_]*)`)
)

func IsDockerfile(p string) bool {
	base := strings.ToLower(path.Base(p))
	return base == "dockerfile" || base == "containerfile" ||
		strings.HasSuffix(base, ".dockerfile") || strings.HasSuffix(base, ".containerfile") ||
		strings.HasPrefix(base, "dockerfile.") || strings.HasPrefix(base, "containerfile.")
}

type Instruction struct {
	Line int
	Cmd  string
	Args string
}

func ParseDockerfile(src string) []Instruction {
	var out []Instruction
	var cur strings.Builder
	start := 0
	escape := "\\"
	lines := strings.Split(strings.ReplaceAll(src, "\r\n", "\n"), "\n")
	for i, raw := range lines {
		t := strings.TrimSpace(raw)
		if cur.Len() == 0 {
			if strings.HasPrefix(t, "#") {
				if d, ok := strings.CutPrefix(strings.ToLower(strings.ReplaceAll(t, " ", "")), "#escape="); ok && len(out) == 0 && d != "" {
					escape = d[:1]
				}
				continue
			}
			if t == "" {
				continue
			}
			start = i + 1
		} else if strings.HasPrefix(t, "#") || t == "" {
			continue
		}
		if s, ok := strings.CutSuffix(t, escape); ok {
			cur.WriteString(s + " ")
			continue
		}
		cur.WriteString(t)
		cmd, args, _ := strings.Cut(strings.TrimSpace(cur.String()), " ")
		out = append(out, Instruction{Line: start, Cmd: strings.ToUpper(cmd), Args: strings.TrimSpace(args)})
		cur.Reset()
	}
	if cur.Len() > 0 {
		cmd, args, _ := strings.Cut(strings.TrimSpace(cur.String()), " ")
		out = append(out, Instruction{Line: start, Cmd: strings.ToUpper(cmd), Args: strings.TrimSpace(args)})
	}
	return out
}

type ImageProblem struct {
	Line    int
	Message string
	Root    bool
}

type globalArg struct {
	name, value string
	hasDefault  bool
}

var platforms = []map[string]string{
	{"ARCH": "amd64", "OS": "linux", "PLATFORM": "linux/amd64", "VARIANT": ""},
	{"ARCH": "arm64", "OS": "linux", "PLATFORM": "linux/arm64", "VARIANT": ""},
}

func platformEnv(p map[string]string) map[string]string {
	env := map[string]string{}
	for k, v := range p {
		if v != "" {
			env["TARGET"+k] = v
			env["BUILD"+k] = v
		}
	}
	return env
}

func globalEnv(globals []globalArg, p map[string]string) map[string]string {
	env := platformEnv(p)
	for _, g := range globals {
		if !g.hasDefault {
			continue
		}
		if v, ok := resolveArgs(g.value, env); ok {
			env[g.name] = v
		} else {
			delete(env, g.name)
		}
	}
	return env
}

func CheckDockerfile(src string) []ImageProblem {
	var probs []ImageProblem
	var globals []globalArg
	stages := map[string]string{}
	user, current := "", ""
	lastFrom := 0
	for _, in := range ParseDockerfile(src) {
		switch in.Cmd {
		case "ARG":
			if lastFrom > 0 {
				continue
			}
			for kv := range strings.FieldsSeq(in.Args) {
				k, v, ok := strings.Cut(kv, "=")
				globals = append(globals, globalArg{k, strings.Trim(v, `"'`), ok})
			}
		case "FROM":
			fields := strings.Fields(in.Args)
			var image, alias string
			for i := 0; i < len(fields); i++ {
				f := fields[i]
				switch {
				case strings.HasPrefix(f, "--"):
				case image == "":
					image = f
				case strings.EqualFold(f, "as") && i+1 < len(fields):
					alias = strings.ToLower(fields[i+1])
					i++
				}
			}
			lastFrom = in.Line
			next := ""
			var msgs []string
			for i, p := range platforms {
				u, msg := fromUser(image, globalEnv(globals, p), stages)
				if i == 0 {
					next = u
				}
				if msg != "" && !slices.Contains(msgs, msg) {
					msgs = append(msgs, msg)
				}
			}
			for _, m := range msgs {
				probs = append(probs, ImageProblem{Line: in.Line, Message: m})
			}
			user = next
			if alias != "" {
				stages[alias] = user
			}
			current = alias
		case "USER":
			user = strings.TrimSpace(in.Args)
			if current != "" {
				stages[current] = user
			}
		}
	}
	if lastFrom > 0 && isRoot(user) {
		probs = append(probs, ImageProblem{Line: lastFrom, Message: "the final stage runs as root (no USER, or USER root)", Root: true})
	}
	return probs
}

func fromUser(image string, env, stages map[string]string) (string, string) {
	if image == "" {
		return "", "FROM without an image"
	}
	resolved, ok := resolveArgs(image, env)
	if !ok {
		return "", fmt.Sprintf("FROM %s uses a build argument without a default, so the pin cannot be verified", image)
	}
	if parent, isStage := stages[strings.ToLower(resolved)]; isStage {
		return parent, ""
	}
	if strings.EqualFold(resolved, "scratch") || digestRef.MatchString(resolved) {
		return "", ""
	}
	return "", fmt.Sprintf("FROM %s is not pinned by @sha256 digest", resolved)
}

func isRoot(u string) bool {
	name, _, _ := strings.Cut(u, ":")
	return name == "" || name == "root" || name == "0"
}

func resolveArgs(s string, args map[string]string) (string, bool) {
	ok := true
	out := argRef.ReplaceAllStringFunc(s, func(ref string) string {
		m := argRef.FindStringSubmatch(ref)
		name, op, def := m[1]+m[4], m[2], m[3]
		v, found := args[name]
		switch {
		case found && v != "":
			return v
		case op != "":
			return def
		default:
			ok = false
			return ref
		}
	})
	return out, ok
}

func (c *ctx) checkImages() {
	for _, f := range c.r.Files() {
		if !IsDockerfile(f.Path) {
			continue
		}
		data, ok := c.read(f.Path)
		if !ok {
			continue
		}
		for _, p := range CheckDockerfile(string(data)) {
			id := "IMG-PIN"
			if p.Root {
				id = "IMG-ROOT"
			}
			c.addf(id, f.Path, "line %d: %s", p.Line, p.Message)
		}
	}
}
