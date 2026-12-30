# Templates

Starting points a new repository copies and then owns (docs/RULES.md AGT-6). Replace `{repo}` with the repository name. Unlike `shared/`, these files may grow repository-specific entries; their baseline (lints on, pins, hardened CI) stays.

| File | Copy to | For |
| --- | --- | --- |
| `AGENTS.md` | `AGENTS.md` | every repository (AGT-2) |
| `CLAUDE.md` | `CLAUDE.md` | every repository (AGT-3) |
| `formula.toml` | `formula.toml` | every repository (AGT-5) |
| `NOTICE` | `NOTICE` | PolyForm Shield repositories (LIC-2); add the third-party parts (LIC-5). A GPL-3.0-only repository writes its own, without the two PolyForm lines; so does an Apache-2.0 repository with a `gpl` folder, which names that folder |
| `gitignore` | `.gitignore` | every repository (AGT-4, STYLE-6) |
| `docs/` | `docs/PLAN.md`, `ARCHITECTURE.md`, `DECISIONS.md`, `QUESTIONS.md` | every repository (DOC-3) |
| `Makefile-go` | `Makefile` | Go repositories |
| `Makefile-ts` | `Makefile` | TypeScript repositories; add `build-storybook` to `check` where Storybook lives |
| `Makefile-image` | `Makefile` | image repositories |
| `Makefile-content` | `Makefile` | content repositories, which have no `mise.toml`; add the check of the program the content is for |
| `mise-go.toml` | `mise.toml` | Go repositories (WORK-2) |
| `mise-ts.toml` | `mise.toml` | TypeScript repositories (WORK-2) |
| `mise-image.toml` | `mise.toml` | image repositories (WORK-2) |
| `.golangci.yml` | `.golangci.yml` | Go repositories (STYLE-7) |
| `.oxlintrc.json` | `.oxlintrc.json` | TypeScript repositories (STYLE-7) |
| `.oxfmtrc.json` | `.oxfmtrc.json` | TypeScript repositories (STYLE-7) |
| `tsconfig.base.json` | `tsconfig.base.json` | TypeScript repositories; members extend it (STYLE-7) |
| `bunfig.toml` | `bunfig.toml` | TypeScript repositories (SEC-5) |
| `ci.yml` | `.github/workflows/ci.yml` | every repository (REL-3, REL-4); a private one drops the `cla` job (LIC-6), a content repository the `vuln` and `fuzz` jobs |
| `holes.yml` | `.github/workflows/holes.yml` | repositories with npm packages or an image (SEC-5); drop the job that does not apply |
| `image.yml` | `.github/workflows/image.yml` | image repositories (IMG-4, IMG-7, REL-1) |

A repository whose Makefile is copied from these templates runs formula without installing it: `make formula` uses an installed `formula` when there is one, else `mise exec -C ../formula -- go run ./cmd/formula check "$PWD"` from the formula checkout beside it, and fails with a message naming `FORMULA_DIR` when neither exists. `formula sync` writes what is not a template: `docs/RULES.md`, the shared scripts and, in a public repository, `LICENSE`, `CLA.md` and `CONTRIBUTING.md`. In CI, `ci.yml` checks formula out beside the repository at the commit `siblings.toml` pins.
