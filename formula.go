package formula

import (
	"embed"
	"io/fs"
	"path"

	"github.com/popcan-app/formula/internal/check"
	"github.com/popcan-app/formula/internal/config"
)

//go:embed docs/RULES.md
var Rules []byte

//go:embed registry.toml
var RegistryTOML []byte

//go:embed shared/*.sh
var shared embed.FS

func Assets() (check.Assets, error) {
	reg, err := config.ParseRegistry(RegistryTOML)
	if err != nil {
		return check.Assets{}, err
	}
	scripts := map[string][]byte{}
	entries, err := fs.ReadDir(shared, "shared")
	if err != nil {
		return check.Assets{}, err
	}
	for _, e := range entries {
		data, err := fs.ReadFile(shared, path.Join("shared", e.Name()))
		if err != nil {
			return check.Assets{}, err
		}
		scripts[e.Name()] = data
	}
	return check.Assets{Rules: Rules, Registry: reg, Shared: scripts}, nil
}
