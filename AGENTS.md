# Agent guide

Read [docs/RULES.md](docs/RULES.md) first: the rules of every popcan-app repository. In this repository it is the source, not a copy. Then [docs/PLAN.md](docs/PLAN.md) and [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md). [docs/DECISIONS.md](docs/DECISIONS.md) records what was decided and why; [docs/QUESTIONS.md](docs/QUESTIONS.md) lists what the maintainer still has to decide.

formula holds the rules every popcan-app repository follows, the registry of those repositories, the templates and shared scripts they start from, and the `formula` CLI that checks a repository against the rules and syncs the shared files into it. It never reads a sibling repository's files when checking another, never writes outside the repository it syncs, and never publishes anything. Its first users are `label` and the planned `redroid`, then `popcan`.

Status: rules v7, registry, templates, shared scripts and the CLI (`check`, `sync`, `report`, `rules`) with the checks listed in [docs/CHECKS.md](docs/CHECKS.md) exist. `formula siblings bump`, `DEP-PINS` and the other checks in [docs/PLAN.md](docs/PLAN.md) do not. Run `make check` before considering a change done.

## Layout

- `docs/RULES.md`: the rules (embedded into the binary; the source of every copy)
- `docs/CHECKS.md`, `docs/REVIEW.md`: what `formula check` enforces, and the review checklist for the rest
- `registry.toml`: every repository with status, stack, visibility, licence and allowed deps (embedded)
- `shared/`: scripts `formula sync` installs byte-identical into `scripts/`, and the PolyForm Shield and GPL-3.0 texts in `shared/licenses/` (embedded)
- `LICENSE`, `CLA.md`, `CONTRIBUTING.md`: formula's own, and the source of the copies in other public repositories (embedded)
- `templates/`: files a new repository copies and then owns
- `formula.go`: the root package, embedding the assets above
- `cmd/formula`: the CLI, the only composition root
- `internal/check`: the checks; `internal/install`: `formula sync`; `internal/config`: `formula.toml` and the registry; `internal/repo`: the bounded, symlink-free repository view; `internal/lex`: comment and string blanking for TypeScript and CSS
- `testdata/` beside each package: fixtures (not walked by `formula check` outside TypeScript trees)

Go module `github.com/popcan-app/formula`.

## Commands

- `make check`: golangci-lint (with gofumpt and goimports), `go vet`, `go test -race`, linux/amd64 and arm64 vet, build, and `formula check` on this repository
- `make sync`: `formula sync` on this repository (after changing `shared/`)
- `make fuzz`, `make vuln`, `make check-fast`

## Rules for this repository

- A change to `docs/RULES.md` is a rules change: bump the version line (`<!-- formula-rules vN -->`) when a rule is added, removed or renumbered, keep `docs/CHECKS.md` and `docs/REVIEW.md` in step, and plan the `formula sync` of every active repository in the same piece of work (MOD-9). `TestRulesNameEveryCheck` fails when a check has no rule or no CHECKS.md section.
- A new check gets: an entry in `internal/check/catalog.go`, a section in `docs/CHECKS.md`, a mention in the rule it enforces, table-driven tests and a fixture case in `internal/check/testdata/repos`.
- Licence texts come byte-exact from their official source and are never edited. `CLA.md` is never changed under the same version: a new wording gets a new number, in `CLA.md`, `CONTRIBUTING.md` and `shared/check-cla.sh` together, and everyone accepts again.
- Checks stay cheap and deterministic: no network, no git, no subprocess, no reading of siblings. Anything that needs those is review (`docs/REVIEW.md`) or a script in `shared/`.
- Untrusted input here is the repository being checked (SEC-2): every parser of it (`formula.toml`, `package.json`, `go.mod`, Makefiles, Dockerfiles, Go and TypeScript sources) must not panic, has bounded reads, and is covered by a fuzz target (`FuzzParse`, `FuzzBlankJS`, `FuzzScanners`).
- `shared/` scripts are bash, `set -euo pipefail`, and use only git, Go, Bun and POSIX tools.
