# cmd/formula

The `formula` binary, the only composition root: it loads the embedded assets (`docs/RULES.md`, `registry.toml`, `shared/`, `LICENSE`, `CLA.md`, `CONTRIBUTING.md` through the root package) and wires them into `internal/check` and `internal/install`.

| Command | Does | Exit |
| --- | --- | --- |
| `formula check [PATH] [--format text\|json]` | runs every check of [docs/CHECKS.md](../../docs/CHECKS.md) on one repository | 1 on any error finding |
| `formula sync [PATH] [--dry-run]` | writes `docs/RULES.md` and the shared scripts the repository needs, and in a public repository the licence texts, `CLA.md` and `CONTRIBUTING.md`; prints the lines `AGENTS.md`, `CLAUDE.md` and `NOTICE` still lack | 0 |
| `formula report WORKSPACE [--format text\|json]` | checks every repository directory of a workspace (rows keyed by directory name), lists unregistered checkouts and symlinked entries, and the registry's repositories that are missing or not created yet | 1 when a repository fails, a directory is unregistered, misnamed or a symlink, or an active one is missing |
| `formula rules` | prints the embedded rules | 0 |

Usage errors and unreadable paths exit 2. Output is deterministic: findings and repositories are sorted, and JSON field names are stable within a rules version.

Guarantees: `check` and `report` never write; `sync` writes only the files its plan lists, refuses the whole plan when a target or one of its parents is a symlink or not a regular file, and is idempotent (a second run reports every file unchanged).
