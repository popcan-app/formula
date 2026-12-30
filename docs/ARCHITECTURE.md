# Architecture

## Pieces

| Piece | Role |
| --- | --- |
| `docs/RULES.md` | The rules. Embedded into the binary; `formula sync` writes it byte-identical into every repository and `RULES-COPY` compares against the embedded copy. |
| `registry.toml` | Every repository: status, stack, visibility, licence, folders with a GPL program, allowed sibling deps, the name a planned move gives it. Embedded; parsed and validated at start (no cycles, no unknown or retired deps). |
| `shared/*.sh` | Scripts installed byte-identical into `scripts/` (`check-fast.sh`, `fuzz.sh`, `siblings-refs.sh`, `check-cla.sh`). Embedded. |
| `LICENSE`, `shared/licenses/` | The official licence texts (Apache-2.0, PolyForm Shield, GPL-3.0) written as `LICENSE` (and `LICENSES/Apache-2.0.txt`, and `LICENSE` of a `gpl` folder) into public repositories. Embedded. |
| `CLA.md`, `CONTRIBUTING.md` | The contributor agreement and how to accept it, written into public repositories. Embedded. |
| `templates/` | Starting points copied once and then owned by each repository. Not embedded; nothing checks them byte for byte. |
| `formula.go` | The root package: `//go:embed` of the embedded pieces and `Assets()`, which parses the registry once per run. |
| `cmd/formula` | The CLI (cobra), the only composition root. |
| `internal/check` | The checks, the catalog of check ids, the workspace report. |
| `internal/install` | The sync plan and its application. |
| `internal/config` | `formula.toml` and registry parsers. |
| `internal/repo` | The bounded, symlink-free view of a repository directory. |
| `internal/lex` | Blanking of comments and literals in TypeScript and CSS. |

Direction: `cmd/formula` → root package → `internal/check` → `internal/config`, `internal/repo`, `internal/lex`; `internal/install` → `internal/check` (paths and the agent-line logic), `internal/config`, `internal/repo`. No package below `cmd/` writes to stdout, reads the environment or exits.

## Data flow of `formula check PATH`

1. `Assets()` gives the rules bytes, the parsed registry, the shared scripts, the licence texts and the contributor documents.
2. `repo.Open` walks PATH once through `os.Root`: sorted, breadth-first, symlinks recorded as problems and never followed, `.git` and `node_modules` skipped, `dist` and `storybook-static` skipped as build output (root or beside a `package.json`), `testdata` skipped where Go ignores it but walked in TypeScript trees, at most 200 000 entries and 64 levels.
3. `formula.toml` gives the repository name (else the directory name), `[checks]` and `[[allow]]`; the registry entry for that name gives visibility, stack and deps.
4. Each check reads only what it needs, with size limits, and appends findings. Manifests (`go.mod` via `golang.org/x/mod/modfile`, `package.json` via `encoding/json`) are parsed once and shared by the module, package, licence and dependency checks.
5. `[[allow]]` entries move findings to `Excused`; unused entries become warnings; findings are sorted and deduplicated; errors set the exit code.

`formula sync` uses the same repository view to classify each planned file as create, update or unchanged, refuses the plan if any target or parent is a symlink or a non-directory, and writes inside the root only.

`formula report WORKSPACE` runs the check on every subdirectory with a `formula.toml` or a registered name, then lists registered repositories that are absent (planned ones as "not created", active ones as "missing").

## Trust model

The repository being checked is untrusted input (SEC-2): a branch from anyone can carry a hostile `formula.toml`, symlinks out of the tree, giant or binary files, deep trees, malformed manifests. Therefore:

- nothing outside the repository is opened, and no symlink is followed (Go's `os.Root` plus a component-wise `Lstat` before every read);
- every read has a size cap, the walk has entry and depth caps, and hitting a cap is a `REPO-READ` error rather than a silent partial check;
- parsers never panic on input: TOML and JSON decoders, `modfile`, `go/scanner`, the hand-written Makefile, Dockerfile and TypeScript scanners, all fuzzed;
- siblings are resolved lexically from paths and module names; formula never opens `../<name>` while checking a repository;
- only Go's RE2 regular expressions are used (SEC-11).

`formula sync` writes only `docs/RULES.md`, `scripts/*.sh` and, in a public repository, `LICENSE`, `LICENSES/Apache-2.0.txt`, `CLA.md` and `CONTRIBUTING.md`, and only after the whole plan validated; it never edits `AGENTS.md`, `CLAUDE.md` or `NOTICE`, it prints the lines they need.

`scripts/check-cla.sh` runs on pull requests from strangers with a read-only token and no secret. The login and the association come through the environment and are validated, the acceptance file is compared by its git object and never executed, and a pull request may only touch its author's own file. A pull request can still change the script or the job itself, because `pull_request` runs the pull request's version: the job is a reminder with a record in git history, and the review (REVIEW.md) is the control. `pull_request_target` would close that gap at the price of a privileged trigger, which is worse.

## How other repositories run formula

Without installing it: the formula checkout beside the repository, through mise so the pinned Go is used:

```sh
mise exec -C ../formula -- go run ./cmd/formula check "$PWD"
```

The `formula` target of `templates/Makefile-*` prefers an installed `formula` and falls back to that command. In CI, `templates/ci.yml` checks formula out beside the repository at the commit pinned in `siblings.toml` (REL-4) with formula's read-only deploy key (`FORMULA_DEPLOY_KEY`), and the nightly canary checks out formula's default branch instead, so a rules change that would break a repository shows up before the pin moves.

## Limits

| Limit | Value |
| --- | --- |
| entries walked | 200 000 |
| directory depth | 64 |
| file read | 4 MiB |
| `formula.toml`, `go.mod`, `package.json` | 1 MiB |
| Makefile prerequisite targets followed | 256 |
| Makefile variable expansion depth | 4 |
