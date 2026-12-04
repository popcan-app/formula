package config

import (
	"bytes"
	"errors"
	"fmt"
	"path"
	"regexp"
	"slices"
	"strings"

	"github.com/BurntSushi/toml"
)

const MaxConfigBytes = 1 << 20

type Allow struct {
	Check  string `toml:"check"`
	Path   string `toml:"path"`
	Reason string `toml:"reason"`
}

type Checks struct {
	Fuzz *bool `toml:"fuzz"`
	UI   bool  `toml:"ui"`
}

type Repo struct {
	Name string `toml:"name"`
}

type Config struct {
	Repo   Repo    `toml:"repo"`
	Checks Checks  `toml:"checks"`
	Allow  []Allow `toml:"allow"`
}

var namePattern = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,62}$`)

func ValidName(name string) bool { return namePattern.MatchString(name) }

func Parse(data []byte) (Config, error) {
	var c Config
	if len(data) > MaxConfigBytes {
		return c, errors.New("larger than 1 MiB")
	}
	if !IsText(data) {
		return c, errors.New("not UTF-8 text")
	}
	md, err := toml.NewDecoder(bytes.NewReader(data)).Decode(&c)
	if err != nil {
		return Config{}, fmt.Errorf("does not parse: %s", firstLine(err.Error()))
	}
	if undecoded := md.Undecoded(); len(undecoded) > 0 {
		keys := make([]string, 0, len(undecoded))
		for _, k := range undecoded {
			keys = append(keys, k.String())
		}
		slices.Sort(keys)
		return Config{}, fmt.Errorf("unknown fields: %s", strings.Join(keys, ", "))
	}
	if c.Repo.Name == "" {
		return Config{}, errors.New("[repo] name is missing")
	}
	if !ValidName(c.Repo.Name) {
		return Config{}, errors.New("[repo] name must be lowercase letters, digits and dashes")
	}
	for i, a := range c.Allow {
		if a.Check == "" {
			return Config{}, fmt.Errorf("[[allow]] #%d has no check", i+1)
		}
		if strings.TrimSpace(a.Reason) == "" {
			return Config{}, fmt.Errorf("[[allow]] #%d (%s) has no reason", i+1, a.Check)
		}
		if !CleanRelPath(a.Path) {
			return Config{}, fmt.Errorf("[[allow]] #%d (%s) path must be a clean repository-relative path", i+1, a.Check)
		}
	}
	return c, nil
}

func (c Config) FuzzEnabled(def bool) bool {
	if c.Checks.Fuzz == nil {
		return def
	}
	return *c.Checks.Fuzz
}

func CleanRelPath(p string) bool {
	if p == "." {
		return true
	}
	if p == "" || strings.ContainsAny(p, "\\\x00") || strings.HasPrefix(p, "/") {
		return false
	}
	if path.Clean(p) != p {
		return false
	}
	return p != ".." && !strings.HasPrefix(p, "../")
}

func IsText(data []byte) bool {
	return !bytes.ContainsRune(data, 0) && strings.ToValidUTF8(string(data), "�") == string(data)
}

func firstLine(s string) string {
	if before, _, ok := strings.Cut(s, "\n"); ok {
		return before
	}
	return s
}
