# Agent guide

Read [docs/RULES.md](docs/RULES.md) first: the rules of every popcan-app repository, synced from formula. Then [docs/PLAN.md](docs/PLAN.md) and [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md). [docs/DECISIONS.md](docs/DECISIONS.md) records what was decided and why; [docs/QUESTIONS.md](docs/QUESTIONS.md) lists what the maintainer still has to decide, each with a recommended answer.

{What this repository is, in two or three sentences: what it does, what it never does, who uses it first.}

Status: {what exists and what does not}. Run `make check` before considering a change done.

## Layout

- `cmd/*`: binaries, the only composition roots (Go)
- `internal/*`: packages no sibling imports (Go)
- `packages/*`: TypeScript libraries, `@popcan/<name>`
- `apps/*`: TypeScript applications and Storybook
- `images/`: Dockerfiles
- `scripts/`: scripts; `check-fast.sh`, `fuzz.sh`, `siblings-refs.sh` and `check-cla.sh` are written by `formula sync`
- `docs/`: repository documents; every package also has its own `README.md`

Go module `github.com/popcan-app/{repo}`; TypeScript scope `@popcan/`; images `ghcr.io/popcan-app/{repo}`.

## Commands

- `make check`: the gate (lint, types, tests, build, `formula check`)
- `make check-fast`: the quick loop over what changed
- `make fmt`: format this repository only
- `make fuzz`, `make it`, `make network`: the suites `make check` leaves out

## Rules for this repository

{Only what is specific to this repository and stricter than docs/RULES.md: its trust boundaries (SEC-2), what it must never depend on, its platform checks. Never restate docs/RULES.md.}
