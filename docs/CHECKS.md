# Checks

Every check `formula check` runs. Errors make `formula check` exit 1; warnings never do. A usage or I/O failure exits 2. Paths in findings are repository-relative, findings are sorted (errors first, then by check, path and message) and every finding carries a short fix hint. `--format json` prints the same report as JSON.

**Escape hatch.** Any check except `SEC-UNSAFE`, `CFG-INVALID` and `CFG-UNUSED-ALLOW` can be excused by an `[[allow]]` entry in `formula.toml` (EXC-1):

```toml
[[allow]]
check = "MOD-DOCS"
path = "internal/db/gen"   # covers this path and everything under it by whole components; "." covers the whole repository
reason = "sqlc output, documented in internal/db/README.md"
```

An entry needs a non-empty reason and a clean relative path; an unknown check id makes `formula.toml` invalid. Findings without a path (the repository as a whole) are covered only by `path = "."`. `SEC-UNSAFE` is excused only by `unsafe-allowlist.txt` (EXC-2) and `CFG-INVALID` only by correcting `formula.toml`; an `[[allow]]` for either is ignored and reported as `CFG-INVALID`.

**What formula reads.** It walks the repository breadth-first, sorted by name, without following a symlink and without reading outside the repository (Go's `os.Root`). It skips `.git` and `node_modules` at any depth; `dist` and `storybook-static` only at the root or directly in a directory with a `package.json` (build output); `testdata` at the root and wherever Go would ignore it, but not directly in a directory with a `package.json` or anywhere below a `src` directory, where TypeScript tooling compiles it. Every symlink in the walked tree is a `REPO-READ` finding (never followed), so a symlinked source file cannot slip past the checks. The walk stops at 200 000 entries or 64 levels; a file is read only up to 4 MiB, manifests and `formula.toml` up to 1 MiB. Everything is resolved lexically: siblings are named, never opened.

| Id | Severity | Rule |
| --- | --- | --- |
| `CFG-MISSING` | warning | AGT-5 |
| `CFG-INVALID` | error | AGT-5, LIC-1 |
| `CFG-UNUSED-ALLOW` | warning | EXC-1 |
| `RULES-COPY` | error | AGT-1 |
| `RULES-AGENTS` | error | AGT-2, AGT-3 |
| `SHARED-SCRIPTS` | error | AGT-6 |
| `SHARED-GATE` | error | AGT-7, WORK-1 |
| `MOD-MANIFEST` | error | AGT-7 |
| `MOD-DOCS` | error | DOC-1 |
| `TEST-PRESENT` | warning | TEST-1 |
| `TEST-FUZZ` | error | TEST-7, EXC-4 |
| `PKG-PRIVATE` | error | LIC-3 |
| `LIC-FILES` | error | LIC-2 |
| `LIC-CLA` | error | LIC-6 |
| `DEP-DIRECTION` | error | LIC-4 |
| `GO-WORK` | error | STYLE-6 |
| `IMG-PIN` | error | IMG-1 |
| `IMG-ROOT` | warning | IMG-2 |
| `SEC-UNSAFE` | error | SEC-1, EXC-2 |
| `UI-STORIES` | error | UI-6, TEST-1 |
| `UI-TOKENS` | error | UI-1 |
| `A11Y-TABINDEX` | error | A11Y-2 |
| `A11Y-OUTLINE` | error | A11Y-3 |
| `A11Y-ALT` | error | A11Y-4 |
| `A11Y-ZOOM` | error | A11Y-8 |
| `REPO-READ` | error | AGT-7 |

## CFG-MISSING (warning)

The root has no `formula.toml`. The repository is checked under its directory name with every default; when that name is in the registry, its entry still drives the licence and dependency checks. **Fix:** copy `templates/formula.toml` and set `[repo] name`.

## CFG-INVALID (error)

`formula.toml` is not a regular file, is over 1 MiB or not UTF-8, does not parse, has unknown fields, has no valid `[repo] name` (lowercase letters, digits and dashes, at most 63), names a repository missing from the registry, or has an `[[allow]]` without a check, a reason or a clean relative path; an `[[allow]]` names an unknown check id or one that cannot be excused. Without a usable `formula.toml` the repository is checked under its directory name. **Fix:** correct `formula.toml`, or add the repository to formula's `registry.toml`.

## CFG-UNUSED-ALLOW (warning)

An `[[allow]]` entry covered no finding. **Fix:** remove the stale entry. Not itself excusable.

## RULES-COPY (error)

`docs/RULES.md` is missing, not a regular file (a symlink is never followed), another version (its first line is not this formula's `<!-- formula-rules vN -->`), or not byte-identical to the copy embedded in formula. **Fix:** `formula sync`.

## RULES-AGENTS (error)

`AGENTS.md` is missing, not a regular file, or its first paragraph (after headings and HTML comments) does not mention `docs/RULES.md`; `CLAUDE.md` is missing, not a regular file, or lacks one of the lines `@docs/RULES.md` and `@AGENTS.md`. `@AGENTS.local.md` belongs there too (AGT-3) but is not checked, since the file it imports is gitignored. **Fix:** start from `templates/AGENTS.md` and `templates/CLAUDE.md`; `formula sync` prints the lines to add.

## SHARED-SCRIPTS (error)

A file `scripts/check-fast.sh`, `scripts/fuzz.sh`, `scripts/siblings-refs.sh` or `scripts/check-cla.sh` exists and is not byte-identical to formula's `shared/` copy, or is not a regular file. Required: `scripts/fuzz.sh` in a repository with a root `go.mod` and fuzzing enabled; `scripts/siblings-refs.sh` when `siblings.toml` exists; `scripts/check-cla.sh` in a public repository. A missing `scripts/check-fast.sh` is no finding. **Fix:** `formula sync`; improvements go to formula.

## SHARED-GATE (error)

The root has no `Makefile` (or `GNUmakefile`), the Makefile has no `check` target, or neither the `check` recipe nor the recipe of any target it depends on (followed transitively) runs `formula ... check` or `cmd/formula ... check`. Recipes are read with line continuations joined, `#` comments dropped (Makefile comments, commented recipe lines and trailing shell comments), quoted strings ignored, `echo`/`printf` commands skipped and `$(VAR)`/`${VAR}` expanded from the Makefile's own variable assignments, so `FORMULA ?= go run ./cmd/formula` with `$(FORMULA) check "$(CURDIR)"` passes. A guarded recipe (an installed `formula`, else the checkout beside the repository) passes. Whether CI runs `make check` is review. **Fix:** copy the `formula` target of `templates/Makefile-go`, `Makefile-ts` or `Makefile-image`.

## MOD-MANIFEST (error)

In a repository whose stack is `content` no check reads a `go.mod` or `package.json`: they are parts of what people contributed, and the program the content is for checks them.

A `go.mod` or `package.json` of the tree is a symlink, over 1 MiB, not UTF-8 or malformed; a `package.json` field formula reads has the wrong type (`private` not a boolean, `license` not a string, a dependency map with non-string values, `workspaces` neither a list nor `{"packages": [...]}`); a workspace pattern of the root `package.json` is neither an exact path nor `dir/*`; an exact workspace has no `package.json`. **Fix:** repair the manifest; spell out workspaces formula cannot expand.

## MOD-DOCS (error)

A directory with non-test `.go` files has no `README.md` beside them; a TypeScript workspace package (every workspace of the root `package.json`, or the root itself when it has no `workspaces`) has no `README.md` at its root. **Fix:** write it: what the module does and what it guarantees (DOC-1, MOD-8).

## TEST-PRESENT (warning)

A directory with non-test `.go` files has no `_test.go`; a TypeScript workspace package with `.ts`/`.tsx` sources (declaration files aside) has no `*.test.*` or `*.spec.*` file, files of nested workspace packages not counted. **Fix:** add tests.

## TEST-FUZZ (error)

A repository with a root `go.mod` and `[checks] fuzz` true (the default when there is a root `go.mod`) has no `_test.go` with a line starting `func FuzzX(f *testing.F)`. Whether every decoder has a target and CI fuzzes nightly (TEST-7) is review. **Fix:** a fuzz target per decoder, or `fuzz = false` with the reason in `docs/DECISIONS.md` (EXC-4).

## PKG-PRIVATE (error)

A `package.json` anywhere in the tree lacks `"private": true` or has `publishConfig`; a line of a root `.github/workflows/*.yml` or `*.yaml` that is not a comment runs `npm publish`, `bun publish`, `pnpm publish`, `yarn publish` or `npm pack`. **Fix:** set `"private": true`, drop `publishConfig` and the publish step.

## LIC-FILES (error)

Skipped when the repository is not in the registry. Private: a root file named `LICENSE`, `LICENCE` or `COPYING`, alone or followed by `.` or `-` and anything (case-insensitive: `License.md`, `licence-mit`, `COPYING.txt`), exists; a `package.json` has no `license` or one other than `UNLICENSED`. Public:

- `LICENSE` is missing, not a regular file, or not byte-identical to the official text of the registry's licence embedded in formula (`Apache-2.0`: formula's own `LICENSE`; `LicenseRef-PolyForm-Shield-1.0.0`: `shared/licenses/PolyForm-Shield-1.0.0.md`; `GPL-3.0-only`: `shared/licenses/GPL-3.0.txt`);
- a `package.json` whose `license` is not `Apache-2.0`, `GPL-3.0-only` under the GPL, or `SEE LICENSE IN LICENSE` under PolyForm Shield;
- a repository whose stack is `image` has no `NOTICE`;
- under GPL-3.0-only, `LICENSES/Apache-2.0.txt` is missing or not the official text, or there is no `NOTICE`, or it carries one of the two PolyForm lines;
- for each folder in the registry's `gpl`: `<folder>/LICENSE` is missing or not the official GPL text, `<folder>/NOTICE` is missing, or the root `NOTICE` lacks the words `<folder>/ is a separate program under GPL-3.0-or-later`. Whether the programs are really apart and each release carries the source is review;
- under PolyForm Shield, `LICENSES/Apache-2.0.txt` is missing or not the official text; `NOTICE` is missing, lacks the exact `Required Notice:` or `Licensor Line of Business:` line of LIC-2, has them apart or in the other order, or has another line starting with `Required Notice:` or `Licensor Line of Business:`.

**Fix:** `formula sync` writes the licence texts and prints the `NOTICE` lines; set `license` in every `package.json`; in a private repository remove the licence file.

## LIC-CLA (error)

Only in a public repository of the registry. `CLA.md` or `CONTRIBUTING.md` is missing, not a regular file, or not byte-identical to formula's copy; or no line of a root `.github/workflows/*.yml` or `*.yaml` that is not a comment names `scripts/check-cla.sh`. Whether that job runs on `pull_request` with `contents: read` only, and who accepted, is the job itself and review. **Fix:** `formula sync`, and copy the `cla` job of `templates/ci.yml` into a workflow that runs on `pull_request`.

## DEP-DIRECTION (error)

Skipped when the repository is not in the registry. Read lexically from every `go.mod` and `package.json` of the tree:

- `go.mod` `require` of `github.com/popcan-app/<name>/...`, and `replace` whose target is such a module (a local-path `replace` is `GO-WORK`);
- `package.json` `dependencies`, `devDependencies`, `peerDependencies` and `optionalDependencies` given as `file:`, `link:`, `portal:` or a bare `./`, `../` or `/` path, resolved against that manifest's directory; `workspace:`, `catalog:` and `npm:` specs are internal or third-party;
- git sources (`github:`, `git+https://`, `git+ssh://`, `git://`, `git@github.com:`, `owner/repo`) whose host is GitHub and whose owner is `popcan-app` (compared without case).

A path that stays inside the repository is internal, unless one of its components is a symlink in the repository. A path `../<name>/...` names the sibling `<name>`; its own name is internal. Reported: a sibling not in the registry, a retired sibling, a GPL-3.0-only sibling or one with a `gpl` folder (from any repository), a sibling the registry does not list in this repository's `deps`, a path that leaves the workspace (`../../x`, absolute, backslashes), a bare `link:<package>` (the providing repository cannot be told), and a path through a symlink. **Fix:** add the sibling to `deps` in formula's `registry.toml` (no cycles, never a repository with GPL code), or remove the dependency.

## GO-WORK (error)

In a repository with any `go.mod`: the root `.gitignore` does not list `go.work` and `go.work.sum` (as `go.work` or `/go.work`), or a `go.mod` has a `replace` whose target is a local path. formula does not read git, so an ignored, uncommitted `go.work` from `make work` is fine. **Fix:** list both in `.gitignore` (`templates/gitignore`); replace the local path with a `require` at a commit and an uncommitted `go.work`.

## IMG-PIN (error)

Every `Dockerfile`, `Containerfile`, `*.Dockerfile`, `*.containerfile`, `Dockerfile.*` and `Containerfile.*` of the tree is parsed: line continuations (including a `# escape=` directive) joined, comments dropped, instructions case-insensitive. Each `FROM` image, after flags such as `--platform` and with `$VAR`, `${VAR}` and `${VAR:-default}` resolved from the global `ARG` defaults (those before the first `FROM`, each expanded against the ones above it; an `ARG` inside a stage never reaches a `FROM`), must be `scratch`, an earlier stage name, or end in `@sha256:` and 64 lowercase hex digits. The automatic platform arguments (`TARGETARCH`, `TARGETOS`, `TARGETPLATFORM`, `BUILDARCH`, …) are expanded for both linux/amd64 and linux/arm64, and every expansion must pass, so `FROM redroid-${TARGETARCH} AS redroid` passes when both `redroid-amd64` and `redroid-arm64` are stages. A `FROM` whose build argument has no default cannot be verified and is reported. Downloaded artifacts (IMG-1, IMG-3) are review. **Fix:** pin as `name:tag@sha256:<digest>` (`docker buildx imagetools inspect name:tag` prints it).

## IMG-ROOT (warning)

The final stage of a Dockerfile has no `USER`, or its last `USER` is `root`, `0` or `0:<group>`. A stage built `FROM` an earlier stage inherits that stage's user; a stage built from an external image starts as root, because formula cannot see the base image's user, so a final stage that relies on a base image's non-root default (distroless `:nonroot`) still needs its own `USER`. **Fix:** end with `USER 65532:65532` (or another non-root user), or allow `IMG-ROOT` with the reason (an Android image runs init as root).

## SEC-UNSAFE (error)

In a file not listed in `unsafe-allowlist.txt`:

- `.go`: an import of `"unsafe"` or `"C"` (single or grouped) and a `//go:linkname` comment, found with `go/scanner`, so strings and other comments neither hide nor fake a match;
- `.ts`, `.tsx`, `.mts`, `.cts`, `.js`, `.jsx`, `.mjs`, `.cjs` (declaration files aside): `dangerouslySetInnerHTML`, a call of `eval(` that is not a method, `new Function(`, an assignment (`=`, `+=`, `??=`, `||=` or `&&=`) to `.innerHTML` or `.outerHTML`, `.insertAdjacentHTML(` and `document.write(`/`writeln(`, after a small lexer blanked comments, strings, template text (not `${}` expressions) and regular expression literals.

`unsafe-allowlist.txt` lists one repository-relative path per line (`#` starts a comment); a listed path that is not a regular file of the repository is reported. **Fix:** remove the construct, or list the file and explain why in its module README. Not excusable through `[[allow]]`.

## UI-STORIES (error)

Only with `[checks] ui = true`. A `.tsx` file under `packages/<name>/src/` that is not a story (`*.stories.tsx`), a test (`*.test.tsx`, `*.spec.tsx`) or `index.tsx` has no `<same name>.stories.tsx` beside it. A helper that is not a component (a Storybook decorator, a provider) is allowed by path with the reason. **Fix:** add the story with the states of TEST-2.

## UI-TOKENS (error)

Only with `[checks] ui = true`. In `.css` and script files under `packages/` outside `packages/tokens/`, with comments blanked: a hex colour (`#rgb`, `#rgba`, `#rrggbb`, `#rrggbbaa`), a colour function (`rgb(`, `rgba(`, `hsl(`, `hsla(`, `hwb(`, `oklch(`, `oklab(`) or a Tailwind palette class (`bg-`, `text-`, `border-`, `ring-`, `fill-`, `stroke-`, `from-`, `via-`, `to-` and the like followed by a palette colour and shade, or `white`/`black`). In script files a match counts only inside a string or template literal, so private fields such as `#add` are not colours. **Fix:** use a token from `@popcan/tokens`.

**Accessibility scans.** The `A11Y-*` checks read script files (as `SEC-UNSAFE` does), `.html` and `.htm` files and, for `A11Y-OUTLINE`, `.css` files anywhere in the tree, except tests (`*.test.*`, `*.spec.*`), whose markup is never shipped. Comments are blanked (`<!-- -->` in HTML); in script files a construct that belongs in code (an attribute, a tag) counts only outside strings, and a class name only inside one. They catch the few mistakes a lexer can see without false alarms; everything else in A11Y is review and the kit's own tests (A11Y-11).

## A11Y-TABINDEX (error)

A positive `tabindex`: `tabIndex={1}`, `tabIndex="2"`, `tabindex="3"` in HTML, `tabIndex: 4` in an object, `el.tabIndex = 5`. `0`, `-1` and expressions pass. **Fix:** use `0` or `-1` and put the element where it belongs in the DOM.

## A11Y-OUTLINE (error)

Only with `[checks] ui = true`. The Tailwind class `outline-none`, with or without variants and the important mark (`focus:outline-none`, `!outline-none`, `outline-none!`), in a string or template literal of a script file, in an HTML file or in CSS (`@apply outline-none`). Tailwind's `outline-hidden` looks the same but keeps a transparent outline that forced-colours mode shows. Plain CSS declarations such as `outline: none` are not reported: they are often right inside a `:not(:focus-visible)` or forced-colours block, which a lexer cannot tell. **Fix:** `outline-hidden`, with the focus indicator as an outline.

## A11Y-ALT (error)

An `<img` tag (lower case, so components such as `<Image>` are not read) in code or HTML whose attributes, up to the closing `>` (JSX braces and quoted values followed, 8 KiB at most), name none of `alt`, `aria-label`, `aria-labelledby`, `title`, a spread `{...props}`, or `role` `presentation` or `none`. A tag that does not close within the limit is not reported. **Fix:** `alt` with a short description, or `alt=""` for a decorative image.

## A11Y-ZOOM (error)

In script and HTML files: `user-scalable=no` or `user-scalable=0`, or a `maximum-scale` below 2, the values a viewport meta uses to stop people zooming. **Fix:** drop both; `width=device-width, initial-scale=1` is enough.

## REPO-READ (error)

formula could not see all of the repository: a directory could not be listed, the walk hit 200 000 entries or 64 levels, a file a check needs is over 4 MiB, unreadable or not a regular file, `unsafe-allowlist.txt` is not a regular file, or an entry of the tree is a symlink. The affected files were not checked. **Fix:** remove generated trees from the repository, or allow `REPO-READ` for a generated path with its reason.
