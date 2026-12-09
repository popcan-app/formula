# formula

The rules every repository of the popcan-app workspace follows, and the tool that checks them. A formula is what goes into every can; this is what goes into every Popcan repository.

- [docs/RULES.md](docs/RULES.md): the rules, synced byte-identical into every repository by `formula sync`
- [docs/CHECKS.md](docs/CHECKS.md): what `formula check` enforces
- [docs/REVIEW.md](docs/REVIEW.md): the review checklist for the rules no check covers
- [registry.toml](registry.toml): every repository, its status, stack, visibility and allowed dependencies
- [templates/](templates/README.md): files a new repository starts from
- [shared/](shared): scripts and licence texts installed byte-identical by `formula sync`
- [CLA.md](CLA.md), [CONTRIBUTING.md](CONTRIBUTING.md): the contributor agreement and how to accept it, synced into every public repository

Status: public, internal tooling. Nothing here is published as a package; the rules have no version promise beyond the `<!-- formula-rules vN -->` line.

formula itself is licensed under the [Apache License 2.0](LICENSE). Other popcan-app repositories may not be: [registry.toml](registry.toml) names the licence of each.

## Using it from another repository

Every repository's `make check` ends with `formula check "$PWD"`. Without installing anything, from a repository that has this one checked out beside it (`../formula`):

```sh
mise exec -C ../formula -- go run ./cmd/formula check "$PWD"
mise exec -C ../formula -- go run ./cmd/formula sync "$PWD"
```

`-C` changes the working directory, so always pass an absolute path. Run `mise trust ../formula/mise.toml` once. The `formula` target of `templates/Makefile-*` prefers an installed `formula` and falls back to exactly that command. To install it: `go install ./cmd/formula` from this checkout.

```sh
formula check [PATH] [--format text|json]   # exit 1 on any error finding
formula sync [PATH] [--dry-run]             # write docs/RULES.md, the shared scripts, LICENSE, CLA.md, CONTRIBUTING.md
formula report ~/Developer/popcan-app       # every repository of the workspace at once
formula rules                               # print the rules
```

## Docs

- [AGENTS.md](AGENTS.md): how to work in this repository
- [docs/PLAN.md](docs/PLAN.md): what exists, what comes next (redroid images, the kit's stage 2)
- [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md): packages, data flow, trust model
- [docs/DECISIONS.md](docs/DECISIONS.md), [docs/QUESTIONS.md](docs/QUESTIONS.md)
