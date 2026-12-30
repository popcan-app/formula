# internal/install

Plans and applies `formula sync`.

- `Make(dir, Assets)` reads `formula.toml` (falling back to the directory name and defaults, with a note), and plans `docs/RULES.md` always, `scripts/check-fast.sh` when the root has `go.mod` or `package.json`, `scripts/fuzz.sh` when it has `go.mod` and fuzzing is on, `scripts/siblings-refs.sh` when `siblings.toml` exists, `scripts/check-cla.sh`, `LICENSE`, `CLA.md` and `CONTRIBUTING.md` when the registry says public (plus `LICENSES/Apache-2.0.txt` under PolyForm Shield and GPL-3.0-only, and the GPL text as `LICENSE` in each folder the registry lists in `gpl`), and an update of any other shared script already present. Each write is `create`, `update` or `unchanged`. It refuses the whole plan when a target or a parent directory is a symlink or not what it should be. Notes list the lines `AGENTS.md`, `CLAUDE.md` and, under PolyForm Shield, `NOTICE` still need; those files are never written.
- `Plan.Apply()` writes only `create` and `update` entries through `internal/repo` (inside the repository root), scripts with mode 0755.
- Idempotent: applying a plan and planning again gives only `unchanged`.
