# Decisions

Numbered and dated. A later decision supersedes an earlier one by number, never by a silent edit (RULES.md WORK-6). Decisions 1 to 14 were taken by the maintainer for the Popcan foundation on 2026-12-04; the rest were taken while building formula.

## 1. Popcan, the popcan-app organization, two repositories first (2026-12-04)

The product is named Popcan; the GitHub organization is popcan-app and the domain popcan.app. Stage 1 creates two private repositories, `formula` (rules) and `label` (UI kit with Storybook). No code, tokens or files are carried over from earlier projects in stage 1, and no image is built: the redroid image repository exists only as a registry entry, rules and a plan.

## 2. Go and TypeScript (2026-12-04)

Backends and CLIs are Go (1.27.4, golangci-lint 2.14.0); the web is TypeScript (Bun 1.4.3, React 19, TypeScript 7 `tsc`, Vite 8, Tailwind 4, shadcn `radix-nova`, Storybook 11, type-aware oxlint and oxfmt with print width 120, no semicolons, double quotes). Toolchains are pinned in `mise.toml` and run through `mise exec --`. formula's CLI is Go, unlike dojo's Rust.

## 3. Nothing is published (2026-12-04)

No npm or Bun publishing, no Go module consumers outside the organization, no semver promises, no CHANGELOG, no deprecation shims: a change to shared code updates its consumers in the same piece of work (RULES.md MOD-9, LIC-3). Every `package.json` is `"private": true`, `"license": "UNLICENSED"` in private repositories. dojo's licence tiers, CLA and noncommercial notice are dropped.

## 4. Visibility and licences per repository (2026-12-04, licences superseded by 29)

Private repositories carry no licence file. `redroid` is public Apache-2.0 like upstream redroid, with a `NOTICE` for third-party parts. The registry records visibility and licence; `LIC-FILES` checks them.

## 5. `make check` is the gate (2026-12-04)

Not dojo's `mise run check`. It runs `formula check "$PWD"`; `SHARED-GATE` parses the Makefile's `check` target and its prerequisites to verify that.

## 6. English docs, Russian conversation (2026-12-04)

Every tracked file is in English. The language of conversation lives in `AGENTS.local.md`, which is gitignored with `CLAUDE.local.md`.

## 7. Per-repository documents (2026-12-04)

README.md, AGENTS.md (first paragraph links docs/RULES.md), CLAUDE.md (`@docs/RULES.md`, `@AGENTS.md`, `@AGENTS.local.md`), docs/PLAN.md, docs/ARCHITECTURE.md, docs/DECISIONS.md, docs/QUESTIONS.md (each question with a recommended answer), and a README.md per Go package or TypeScript workspace package.

## 8. formula.toml and registry.toml (2026-12-04)

Each repository declares `[repo] name`; the registry lists status (active, planned, retired), stack (go, ts, go+ts, image), visibility and deps. Registered at the start: formula (go, private), label (ts, private), redroid (image, public, planned), popcan (go+ts, public, planned, deps label), relay (go, planned).

## 9. Commit style and comments (2026-12-04)

Conventional Commits, one line, no body, no trailers. Almost no code comments.

## 10. UI verification without browsers (2026-12-04)

UI is verified by types, lint, tests and reasoning; never a headless browser or a Storybook screenshot. Probing a running Storybook's `index.json` with curl is fine (RULES.md VERIFY-1).

## 11. Placeholders (2026-12-04)

Tracked files use reserved names only (`example.com`, `*.example`, `*.test`). No real domain or address of the maintainer's infrastructure; `popcan.app` itself may appear (RULES.md SEC-4).

## 12. Hardened CI, images only from CI (2026-12-04)

Actions pinned by full SHA, `permissions: {}` with per-job grants, `persist-credentials: false`, private sibling checkouts through each sibling's read-only deploy key (`<SIBLING>_DEPLOY_KEY`; GitHub Free gives private repositories no organization secrets, so the secret is set per repository). Images go only from CI to `ghcr.io/popcan-app/*`, pinned by digest, built for amd64 and arm64.

## 13. Popcan's own redroid images (2026-12-04)

Popcan ships `ghcr.io/popcan-app/redroid:<android>`, derived from upstream redroid: replaced system apps removed physically, the AOSP WebView replaced by holtdroid/chromium-builds' WebView, Chromium preinstalled as a system app and default browser. formula's IMG rules cover such repositories: digests, downloads pinned by version and SHA-256 and guarded, both architectures, a prune stage, registry build cache, licences in NOTICE and in the image, verification by booting.

## 14. At most three parallel agents per task (2026-12-04)

Recorded as RULES.md WORK-7.

## 15. Rules adapted from dojo v5 (2026-12-04)

Kept: AGT, WORK, most of MOD, DOC, TEST, SEC, STYLE, REL, EXC, with Rust mechanisms mapped to Go and Bun (fuzzing with `testing.F`, `testdata/`, `forbidigo` instead of the anyhow check, `os.Root` for confinement). Dropped: licence tiers and their checks (`LIC-MANIFEST`, `LIC-PUBLISH`, `LIC-CLA`), `MOD-KIND` and per-package kinds, `MOD-15`, `SHARED-DENY` and `deny.toml`. Added: GEN, DB, IMG, UI, VERIFY and WORK-7. LIC is renumbered: LIC-1 registry, LIC-2 licence files, LIC-3 nothing published, LIC-4 dependency direction, LIC-5 third-party code.

## 16. Guarantees live in READMEs, not doc comments (2026-12-04)

dojo's MOD-8 requires doc comments on every public item; the maintainer's rule is almost no comments. MOD-8 now puts guarantees in the module README (DOC-1), and the templates keep `exported` off.

## 17. Checks implemented in stage 1 (2026-12-04)

The cheap, deterministic ones: CFG-MISSING, CFG-INVALID, CFG-UNUSED-ALLOW, RULES-COPY, RULES-AGENTS, SHARED-SCRIPTS, SHARED-GATE, MOD-MANIFEST, MOD-DOCS, TEST-PRESENT, TEST-FUZZ, PKG-PRIVATE, LIC-FILES, DEP-DIRECTION, GO-WORK, IMG-PIN, IMG-ROOT, SEC-UNSAFE, UI-STORIES, UI-TOKENS, REPO-READ. `SHARED-GATE` is an error, not dojo's warning, because the gate is decided. dojo's `DEP-UNKNOWN` warning is folded into `DEP-DIRECTION` as an error: every sibling must be registered. `MOD-MANIFEST`, `TEST-FUZZ` and `IMG-ROOT` were added beyond the brief's list because they cost a few lines each and close gaps (a broken manifest must not silently skip checks; fuzzing is on by default; IMG-2 needs a signal). `IMG-ROOT` is a warning because formula cannot see a base image's default user.

## 18. GO-WORK reads .gitignore, not git (2026-12-04)

"`go.work` is never committed" cannot be checked without git, and an uncommitted `go.work` from `make work` must not fail `make check` locally. The check therefore requires `.gitignore` to list `go.work` and `go.work.sum`, and forbids local-path `replace` directives.

## 19. testdata is never walked (2026-12-04, superseded by 26)

Go ignores `testdata/`, and fixtures there must be free to break the rules (formula's own fixture repositories do). The walk skips it like `node_modules`, `.git`, `dist` and `storybook-static`.

## 20. Go sources are scanned with go/scanner (2026-12-04)

`SEC-UNSAFE` finds `import "unsafe"`, `import "C"` and `//go:linkname` from Go's own tokenizer, so strings and comments neither hide nor fake a match and broken files still scan. TypeScript goes through `internal/lex`, which blanks comments and literals first (dojo's approach).

## 21. UI-TOKENS counts script matches only inside literals (2026-12-04)

Colours in TypeScript live in strings (class names, style values); counting matches only inside string and template literals keeps private class fields (`#add`) and identifiers from being reported. CSS is matched everywhere outside comments. `packages/tokens/` is the only place raw colours may live.

## 22. Shared scripts: check-fast, fuzz, siblings-refs (2026-12-04)

`check-fast.sh` and `fuzz.sh` are rewritten for Go and Bun (dojo's were cargo-specific); `siblings-refs.sh` is dojo's unchanged, being plain bash. dojo's `check-unsafe.sh` is dropped (the CLI's `SEC-UNSAFE` covers it) and `check-ci-siblings.sh` waits for the `DEP-PINS` work. `formula sync` installs `check-fast.sh` in Go and TypeScript repositories, `fuzz.sh` where Go fuzzing is on, `siblings-refs.sh` where `siblings.toml` exists.

## 23. formula runs from the sibling checkout through mise (2026-12-04)

Repositories run `mise exec -C ../formula -- go run ./cmd/formula check "$PWD"` (or an installed `formula`), so nothing is installed and the pinned Go is used even in TypeScript repositories. CI checks formula out beside the repository at the `siblings.toml` pin. A `go run github.com/popcan-app/formula/cmd/formula@<sha>` form was rejected: it needs `GOPRIVATE` and a token in every developer environment for a private module.

## 24. formula fuzzes itself (2026-12-04)

formula parses untrusted repositories, so `[checks] fuzz` stays on: `FuzzParse` (config), `FuzzBlankJS` (lexer) and `FuzzScanners` (Go, TypeScript, CSS, Makefile, Dockerfile and package.json scanners).

## 25. Templates follow label, the first TypeScript repository (2026-12-04)

The TypeScript templates take what label proved: `tsconfig.base.json` with project references (`composite`, `emitDeclarationOnly`, `tsc -b`) instead of `noEmit`; oxfmt ignores `bun.lock`, the synced `docs/RULES.md` and `storybook-static/`, which STYLE-7 now names. The `formula` target of every Makefile template fails with a message naming `FORMULA_DIR` when neither an installed `formula` nor the sibling checkout exists, instead of a bare mise or Go error.

## 26. The walk skips only what no toolchain compiles (2026-12-04)

Supersedes 19. Skipping `dist` and `testdata` at any depth let `internal/dist/*.go` (compiled by Go) and `packages/*/src/testdata/*.ts` (compiled by TypeScript) bypass SEC-UNSAFE and MOD-DOCS. `dist` and `storybook-static` are now skipped only as build output (root, or beside a `package.json`); `testdata` only where Go ignores it and TypeScript does not reach (not beside a `package.json`, not below `src`). Every symlink is a `REPO-READ` finding, since Go and bundlers follow symlinked sources that formula never reads; a repository that needs one excuses it per path.

## 27. The redroid repository is named device (2026-12-04)

The maintainer renamed the planned `redroid` repository to `device`: it holds more than a redroid patch set (the Popcan system app, fake biometric HALs, the keyboard, the device control protocol). The registry entry is `device`, active, still an image repository meant to be public under Apache-2.0; its image is `ghcr.io/popcan-app/device:<android>`. Mentions of redroid images elsewhere in these docs mean this repository.

## 28. Every repository is public except portal (2026-12-05, Apache-2.0 for all superseded by 29)

Supersedes the private parts of 4. The maintainer decided on 2026-12-05 to make every popcan-app repository public under Apache-2.0 except `portal` (named `cannery` until its rename the same day), the popcan.app portal side, which stays private. The registry now lists formula, label, popcan and translations as public with `license = "Apache-2.0"`, next to device and contracts; each carries the official `LICENSE` text and names `Apache-2.0` in every `package.json` (LIC-2), stays `"private": true` because nothing is published (LIC-3), and lists third-party material in `NOTICE` where it needs attribution (LIC-5). relay is planned and stays private until it exists. Changing the GitHub visibility is the maintainer's step.

## 29. PolyForm Shield for popcan, device, label and translations (2026-12-09)

Supersedes the Apache-2.0-for-all part of 28 and the licences of 4. The maintainer, sole author and rights holder of these repositories, decided to license popcan, device, label and translations under the PolyForm Shield License 1.0.0. formula and contracts stay Apache-2.0: rules and wire contracts are more useful when anyone may build on them. portal stays private.

- **Why.** Everyone may use, change and share Popcan for free, at home and at work, which a noncommercial licence would not allow. Nobody may use it to provide a product that competes with Popcan, even a free one, which Apache-2.0 would allow.
- **What it is called.** "Source available", never "open source": the noncompete does not meet the open source definition.
- **Since when.** From the relicensing commit of each repository on. Versions published under Apache-2.0 before it stay available under Apache-2.0.
- **Notice.** PolyForm asks recipients to pass on `Required Notice:` lines, so `NOTICE` names the rights holder, Jonas Danila. The `Licensor Line of Business:` line keeps the noncompete in force for Popcan if it is ever discontinued ("Discontinued Products" in the licence). It says "virtual and cloud device platform" and names no operating system, because Popcan may support other platforms later. Formula checks both lines word for word.
- **Identifier.** PolyForm Shield is not on the SPDX licence list (checked 2026-12-09), so the registry, SPDX tags and image labels say `LicenseRef-PolyForm-Shield-1.0.0` and `package.json` says `SEE LICENSE IN LICENSE`.
- **Third parties.** Third-party code keeps its licence. Every Shield repository carries the Apache text in `LICENSES/Apache-2.0.txt`, because at least its `CLA.md` is adapted from Apache-licensed text.
- **Texts are compared byte for byte.** `LIC-FILES` looked for marker phrases before; an altered licence could pass.

## 30. A contributor agreement kept in git (2026-12-09)

Supersedes the dropped CLA of 3 and 15. Outside contributors to any public repository accept `CLA.md`, version 1: they keep authorship and copyright and grant the Popcan rights holder a broad copyright and patent licence, including the right to relicense under any terms. Without that grant, one merged contribution would fix the licence of the whole repository, and the licence could not change later or be sold to somebody who needs other terms. A licence is enough for that, so there is no copyright assignment, which is also not possible everywhere.

The text is adapted from the Apache Individual Contributor License Agreement 2.2. Acceptance is the file `cla/<login>.md`, login in lower case, added by the contributor in their own first pull request in each repository, so the record is in git history and depends on no service. The job `cla` runs `scripts/check-cla.sh` on `pull_request` with `contents: read`; CLA bots were rejected because they need a write token, a secret or `pull_request_target`. `OWNER` and `MEMBER` are exempt. Dependabot is exempt by its exact login, which no person can register; its changes are version bumps. Any other bot fails, and the maintainer opens that change themselves. `COLLABORATOR` and `CONTRIBUTOR` are not exempt: neither means the agreement was accepted.

## 31. The CI template is whole again (2026-12-09)

The change to deploy keys had cut the `make check` step and the heads of the `vuln` and `fuzz` jobs out of `templates/ci.yml`. They are back, and a test looks for every job.

## 32. The pointer on every interactive element (2026-12-09)

Supersedes the desktop-style cursors of UI-5 (the pointer only for links, the arrow for buttons and other controls). The maintainer asked for it on 2026-12-09 together with the portal admin redesign: people using the panels in a browser expect the pointer wherever a click does something, and the arrow on a button read as "not clickable". UI-5 now asks for the pointer on every interactive element (links, buttons, tabs, selects, checkboxes, radios, `summary`, clickable rows and cards, labels of checkboxes and radios), the text cursor on text inputs and `not-allowed` on disabled controls. The rules version goes to v3 so every copy shows it is the new wording.

## 33. GPL-3.0-only for store (2026-12-17)

Extends 29, which left two licences. The maintainer approved `popcan-app/store` under GPL-3.0-only: its program links `gplayapi`, a GPL library, so the whole program can be distributed only under the GPL.

- **Only where a GPL library is linked.** GPL-3.0-only is not a third choice for new repositories. Each one needs the maintainer's approval and an entry here. "Or later" is not accepted by the registry: the rights holder does not agree to terms nobody has written yet.
- **It stays a leaf.** No repository lists store in `deps`, and the registry refuses it, so GPL code never reaches a Shield, Apache-2.0 or private build through a dependency. A GPL repository may list only Apache-2.0 siblings, because PolyForm Shield's noncompete and private code are further restrictions the GPL does not allow in one program.
- **Shipped as a separate program.** The device image carries store's released APK, and the system app of device, which is under PolyForm Shield (29), talks to it only between processes, so the two are an aggregate (GPL section 5). Whoever ships the binary carries the GPL text and names the exact source commit (section 6).
- **Files.** `LICENSE` is the text from gnu.org, compared byte for byte. `LICENSES/Apache-2.0.txt` is there for the same reason as in 29: `CLA.md` is adapted from Apache-licensed text. `NOTICE` is required, because the GPL library is the reason for the licence.
- **Contributor agreement.** Version 1 stays and applies as it is. It lets the rights holder relicense what a contributor wrote, not `gplayapi` or anything derived from it.
- **Stack.** `android` is new: store is a Gradle application, which none of the other values describes.
- **Rules version.** The wording of LIC-1, LIC-2, LIC-4 and LIC-6 changes, so the version goes to v4. Any change of the text already makes `RULES-COPY` fail in a repository with the old copy; the number only makes the reason visible. Repositories pin formula in `siblings.toml`, so their push CI stays green until they move the pin, and they run `formula sync` in the same commit.

## 34. Accessibility rules and their lexical checks (2026-12-19)

Popcan's panel and kit target WCAG 2.2 AA for people who bring their own assistive technology: screen readers, switch access, eye tracking and voice control. UI-5 said in one line that controls need keyboard access, focus rings and names; that left focus management, key-capturing surfaces, live regions, preferences, time limits, translated names, testing, claims and the device side unwritten. They are now the A11Y section, and UI-5 points to it. The rules version goes to v5.

- **A section, not more UI rules.** The A11Y rules also cover pages outside the kit and views a device-side app draws, which the UI section does not. No existing id moved.
- **Voice control and the device side.** A11Y-4 asks that a control's accessible name start with its visible text (WCAG 2.5.3), because voice control users say what they see. A11Y-13 forbids hiding or spoofing the accessibility state toward other apps: a device app that lied about enabled services would break the assistive technology of the person using the device, so each exception needs a recorded decision.
- **One persistent live region.** Screen readers often miss text written into a region in the same update that mounts it, and per-token announcements of streamed output are unusable, so A11Y-9 asks for mounted regions and completed pieces.
- **Headless tests are not looking.** VERIFY-1 forbids opening a browser or Storybook to look at UI; the axe pass of A11Y-11 renders stories in a headless browser, but inside `make check` and CI with a pass or fail result, so VERIFY-1 now says that such runs are tests.
- **No claims without an audit.** An automated engine finds a fraction of WCAG failures; A11Y-11 and A11Y-12 keep an axe pass from being sold as conformance.
- **Four checks, all errors.** `A11Y-TABINDEX` (positive tabindex), `A11Y-ALT` (`<img` without a name), `A11Y-ZOOM` (a viewport that stops zooming) and `A11Y-OUTLINE` (Tailwind `outline-none`). Each is a construct that is wrong wherever it appears, so a lexical match has almost no false positives; run over label, popcan, portal, device, contracts and translations on 2026-12-19, the only matches were real `outline-none` uses. `A11Y-OUTLINE` runs only with `[checks] ui = true`, because the class exists only where Tailwind does; the other three run everywhere, because markup served by any repository can have them. Tests are skipped: their markup is never shipped and is often hostile on purpose.
- **What was left out.** `autoFocus` is right in dialogs that open on a text field (rename, new folder), so a check would mostly report correct code. `role="application"` is the right role for a remote screen that captures keys; whether its way out is documented needs reading, not matching. CSS `outline: none` is often correct inside `:not(:focus-visible)` or forced-colours blocks. Android views are built in code, not layout XML, so content descriptions cannot be matched. All of these stay review (A11Y-2, A11Y-3, A11Y-13).
- **oxlint's jsx-a11y plugin, later.** It sees far more than a lexer, but switched on as it is it reports about 200 findings in label, most of them `prefer-tag-over-role` on Radix-style roles. It belongs in the planned `MOD-LINTS` baseline with a curated rule set once the kit has gone through it (docs/PLAN.md).

## 35. One house style for widget and page modules (2026-12-20)

Popcan's widgets and pages are becoming modules in `widgets/<slug>/`: one folder with the widget, its pages, its database, its sources and its actions. Agents write most of them, learn from the examples catalogue and fix each other's code in repairs, so one shape for every module matters more than in hand-written code. STYLE-8 records it: one default export (the widget, or the page in a file under `pages/`), named exports for `meta`, `db`, sources, actions and pages, unexported helpers, imports only from `popcan/widgets` and locked packages, pure renders, English and almost no comments. The rules version goes to v6.

- **Enforced where the code runs.** formula never reads module trees inside a Popcan workspace, and the shape is about exports, not text, so there is no `formula check` for it. The runner's lint in the agents repository enforces it, because the runner image carries no formatter, and the example tests in popcan show it. Review covers the rest (`docs/REVIEW.md`).
- **The sync follows the widgets work.** Every other repository holds a v5 copy and pins formula in `siblings.toml`, so their CI stays green (33). Their local gates read the formula checkout beside them; moving that checkout to v6 while the widgets rework is still landing in those repositories would fail `RULES-COPY` everywhere at once. The `formula sync` and pin bump of every active repository is therefore one separate step after that rework, not part of this change.

## 36. STYLE-8 fits the shipped module contract; the v6 sync is tracked (2026-12-20)

Review of 35 found that STYLE-8 as first written would refuse code Popcan already ships and ships its agents. Its scope named guide snippets, so it covered the skill guide, which tells agents to start a page with `export const page = definePage(...)` and to import `definePage` from `popcan` and the database from `../db`; the runner enforces that shape and picks views by named export. It also allowed imports only from `popcan/widgets` and locked packages, which left a page in `pages/` no way to reach its own module's `db` or sources and left `test.ts` no way to reach `popcan/test`. And it gave a second widget and a module of pages only no allowed export. STYLE-8 now reads as follows; the version stays v6, because no repository holds a v6 copy yet. This entry replaces the shape described in 35.

- **Scope.** Only modules in `widgets/<slug>/` and the examples, templates and guide snippets that show them. Skill views (`widgets.tsx`, `widgets/<name>.tsx`, `wallet.ts`) and loose `pages/*.mdx|tsx` keep the shape the runner reads today and are not migrated, so invariant "nothing existing breaks" of the widgets rework holds.
- **Exports.** `index.tsx` has at most one default export, the main widget; a page-only module has none. Further widgets, pages, `meta`, `db`, sources and actions are named exports. A file in `pages/` has one default export, its page, and nothing else, so `meta`, `db`, sources and actions are found in `index.tsx` only.
- **Imports.** The SDK comes from `popcan/widgets`, plus `popcan/test` in `test.ts`; JSX needs no import. Files of the same module folder and locked packages are allowed; paths outside the folder and other modules are not.
- **Hooks.** Hooks run while a view draws: in a `render` or in a component a render draws, which the runner already supports. Never in sources, actions, `load`, migrations or at module scope.

The rollout in 35 was also wrong on one point: repositories on their pin keep their push CI green, but the nightly canary (REL-4) checks out formula at head. In popcan, label, agents, translations, contracts and device that run fails `RULES-COPY` from the first night after v6 until each repository runs `formula sync` and moves its pin; the red canary is the known signal of this gap, not a regression. The sync step is item 8 in `docs/PLAN.md`, owned by whoever finishes the widgets rework: in each active repository `formula sync` plus the `siblings.toml` pin in one commit, then the shared formula checkout moves to head. Until then the shared formula checkout beside the repositories stays at the v5 commit, because every local `make check` reads it (`FORMULA_DIR`).

## 37. Less waiting: how agents work and how long the gate may take (2026-12-24)

Four waves of agent work on popcan and device were measured: 28 agents, 33 agent hours, of which 44% was waiting for CI, 27% other sleeps, 19% other tools and 10% the model. Almost every agent pushed on its own and then followed its CI run; reviews of a few minutes started only after that. The rules version goes to v7.

- **WORK-8 to WORK-11** take the waiting out: check locally, review the local commit, push a wave once, one integrator follows CI, live checks once per stage. WORK-7 now says that work is split by package and that the maintainer may raise the number of agents.
- **TEST-12 and TEST-13** keep the gate short. In popcan `make check` took 20 minutes in CI, 17 of them `go test -race`, and 10 of 676 test files used `t.Parallel()`. The limits are targets for popcan, which does not meet them yet.
- **Race detector.** SQLite translated from C runs about thirty times slower under it. Leaving out `modernc.org/sqlite/lib`, `modernc.org/libc` and `modernc.org/memory` cut `internal/backup` from 202 to 25 seconds and `internal/store` from 153 to 15; the whole suite passed. Leaving out the driver package as well gave race reports that vanish when it is instrumented, most likely because its atomics order our own goroutines. So the exclusion is per package, proven, and off at night.
- **Cost.** A wave pushed together makes a red CI run harder to trace. Commits stay separate, so `git bisect` still finds the one at fault.
- **No new checks.** Durations and habits cannot be seen in a repository's files; `docs/REVIEW.md` covers them.

## 38. No relay repository (2026-12-25, amends 8 and 28)

The maintainer decided on 2026-12-24 that Popcan has no hosted relay (popcan DECISIONS 275). `registry.toml` no longer lists `relay` as planned, and the question about its visibility is closed. Nothing depended on it.

## 39. Migrations may be squashed before the first public release (2026-12-25)

popcan replaced 162 migrations with one before its launch (popcan DECISIONS 350), which DB-1 did not allow.

- **DB-1** now allows it until the first public release. The one migration takes the number of the newest it replaces, so a database that has them all skips it. An instance that is behind could not go on, so each is updated to the newest migration first. After the release nothing changes: a pushed migration is never edited.
- **The version stays v7**, because no rule was added, removed or renumbered. Every repository still needs a `formula sync` for the new text.

## 40. check-fast passes when only generated files changed (2026-12-25, amends 22)

`oxfmt` and `oxlint` end with an error when their own settings leave out every file they are given, so `make check-fast` failed on a change whose only TypeScript file is generated. Both get `--no-error-on-unmatched-pattern`. Rejected: leaving out `*.gen.ts` in the script, because each repository names its own exceptions in the settings of the tools. The other repositories get the script with their next `formula sync`.

## 41. One GPL program inside an Apache-2.0 repository, for voice (2026-12-30)

Extends 33. The maintainer approved `popcan-app/voice` as a public repository under Apache-2.0 whose folder `speak/` is GPL-3.0-or-later. The repository holds two programs that belong to one image: the one that hears is ours and Apache-2.0, the one that speaks links eSpeak NG, which is GPL-3.0-or-later.

- **A folder, not a second repository.** The GPL covers a program and what is linked into it, not what lies beside it (section 5, "aggregate"). `speak/` is a program of its own with its own lock file, tests and licence; the others start it as a process and talk over sockets. Splitting it off would give two repositories for one image, one list of voices and one release.
- **"Or later" here, "only" in store.** 33 keeps "or later" out because the rights holder does not agree to terms nobody has written yet. `speak/` contains tables and patches of projects that say "or later", and corrections should be able to go back to them, so it takes their terms. The registry still refuses `GPL-3.0-or-later` for a whole repository.
- **Declared in the registry.** `gpl = ["speak"]` names the folder. Only an Apache-2.0 repository may have one: a Shield or private repository around a GPL program would invite the question of whether the noncompete reaches it.
- **Checked.** The GPL text and a `NOTICE` in the folder, and one sentence about the folder in the root `NOTICE`. Whether the two sides share code, and whether a release carries the complete source and builds from it, cannot be read from file names and stays in `docs/REVIEW.md`.
- **Never a dependency.** No repository lists voice in `deps`. Popcan names the image by digest, the user's machine fetches it, and Popcan talks to it over a socket. Whoever ships the image instead takes on LIC-4's conditions.
- **No stack for Rust.** No check needs one: voice is an `image` repository, which already asks for `NOTICE`, pinned images and a user other than root.
- **Rules version.** The wording of LIC-1, LIC-2, LIC-4 and LIC-6 changes, so the version goes to v8 as in 33. The nightly run of the other repositories reads formula at head and fails `RULES-COPY` until each one has run `formula sync`.

## 42. A repository of content (2026-12-30)

`community` joins the registry as planned: packs people share for Popcan, public under Apache-2.0, without dependencies. popcan may depend on it, since it will carry a vendored copy.

- **The stack `content`.** It holds files people write for a program elsewhere and demands no toolchain. Its `package.json` and `go.mod` files are parts of what people contributed, so formula does not read them: `"private": true` and a licence field mean nothing there and would only stop strangers. The program the content is for checks them. Every other check stays, those for unsafe code and symlinks too.
- **Its template** is a Makefile alone.
- **The text of the rules stays as it is for now.** AGT-5 lists the stacks as an example of what the registry says. One more word there would make every repository sync at once, so it waits for the next change of the rules (docs/PLAN.md, 11).

## 43. A weekly look for known holes of npm packages and images (2026-12-30)

`govulncheck` runs on every push and knows only Go. npm packages were compared with nothing, and an image grows old while nobody pushes.

- **Weekly and in a workflow of its own.** A hole becomes known without a change of ours. In the `CI` workflow it would turn `main` red and stop pushes (WORK-9) for a package that may have no newer release yet. GitHub tells the maintainer that the scheduled run failed.
- **`osv-scanner` for both.** One program, pinned by checksum, reads `bun.lock` and the packages and Go binaries inside an image. Rejected: `bun audit`, which knows nothing of images; a scanner run as a third-party action, one more party with a token.
- **Every finding fails the job**, whatever its severity: Go's database gives none, so a threshold would hide it. The two jobs are separate, so an image that waits for somebody else's release does not hide a new hole in an npm package.
- **No list of exceptions in the repository.** It would publish which open holes we know of. A finding that cannot be fixed yet keeps the job red.
- **One architecture.** Both are built from the same versions.
- **The version stays v8**, because no rule was added, removed or renumbered. Every repository still needs a `formula sync` for the new text.
