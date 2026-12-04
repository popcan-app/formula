# internal/install

Plans and applies `formula sync`.

- `Make(dir, Assets)` reads `formula.toml` (falling back to the directory name and defaults, with a note), and plans `docs/RULES.md` always, `scripts/check-fast.sh` when the root has `go.mod` or `package.json`, `scripts/fuzz.sh` when it has `go.mod` and fuzzing is on, `scripts/siblings-refs.sh` when `siblings.toml` exists, and an update of any other shared script already present. Each write is `create`, `update` or `unchanged`. It refuses the whole plan when a target or a parent directory is a symlink or not what it should be. Notes list the lines `AGENTS.md` and `CLAUDE.md` still need; those files are never written.
- `Plan.Apply()` writes only `create` and `update` entries through `internal/repo` (inside the repository root), scripts with mode 0755.
- Idempotent: applying a plan and planning again gives only `unchanged`.
