# Review checklist

`formula check`, golangci-lint, oxlint, `tsc` and the tests catch what can be caught mechanically. This list is for the rest: read the change against it before approving. Rule ids refer to [RULES.md](RULES.md). The WORK rules govern how a change is made rather than what it contains: the reviewer confirms `make check` passed and that nothing was committed, pushed or published without the maintainer's instruction or a standing permission in `AGENTS.local.md`.

## Modules and contracts

- [ ] A contract holds only interfaces, the types in their signatures, its errors and pure helpers; its suite lives in `<contract>test` (MOD-1, TEST-4).
- [ ] No implementation imports another implementation; only `cmd/` and the wiring package pick implementations (MOD-2, MOD-4).
- [ ] Libraries are pure: no clock, file, socket, randomness, environment or mutable package state slipped in; kit components stay dumb (MOD-3, UI-2).
- [ ] Interface methods that block take `context.Context` first; concurrency guarantees are stated (MOD-5).
- [ ] No third-party type crosses a contract boundary, including through `%w` (MOD-6).
- [ ] Error messages carry no content; no `os.Exit`, `log.Fatal` or `panic` on input outside `cmd/` and tests (MOD-7, SEC-3).
- [ ] The README states guarantees (ordering, idempotency, limits, concurrency, failure), not mechanics (MOD-8).
- [ ] A change to shared code updated its consumers in the same piece of work; no deprecation shim was added (MOD-9).
- [ ] Nothing duplicates what this or a sibling repository already owns; a generic layer did not learn about one consumer (MOD-10, MOD-11).
- [ ] Each package still has one job (MOD-12).
- [ ] Every new cache, queue, channel, list or upload has a cap (MOD-13).
- [ ] Stored, signed or compared output does not depend on map order, locale, clock or scheduling (MOD-14).

## Docs

- [ ] The README of every touched package reflects the change (DOC-1, DOC-2).
- [ ] Every new security claim has a test that tries to break it (DOC-4).
- [ ] Decisions taken alone are in `docs/DECISIONS.md`; open questions in `docs/QUESTIONS.md` with a recommended answer (WORK-6).
- [ ] Parallel work was split by package or folder; nobody waited for CI in a loop; one push carries the wave (WORK-7, WORK-8, WORK-9).
- [ ] Review happened on the local commit, before the push (WORK-10). Live checks cover the whole stage at once; security, installer and image changes were checked right away (WORK-11).
- [ ] The repository documents exist and the status line in `AGENTS.md` is current (DOC-3).
- [ ] `AGENTS.local.md` and `CLAUDE.local.md` are listed in `.gitignore` (AGT-4).

## Tests

- [ ] The change has tests, and they test the change, not just compile (TEST-1); Go tests are table-driven with fixtures in `testdata/` (TEST-2).
- [ ] CI runs `make check`, and `make check` runs `formula check` (AGT-7).
- [ ] No network beyond loopback, no wall-clock sleeps (TEST-3).
- [ ] New implementations run their contract's suite; new security properties are in the suite (TEST-4).
- [ ] Attack tests hit the real break-in points of the change with the real attacks (TEST-5).
- [ ] A bug fix comes with a regression test that fails without the fix; failing fuzz inputs are committed (TEST-6).
- [ ] Every new decoder of untrusted input has a fuzz target, and CI fuzzes nightly (TEST-7).
- [ ] Code where throughput matters has a benchmark or load test with stated numbers (TEST-8).
- [ ] Integration tests against real servers and images run only in local containers or Lima (TEST-9).
- [ ] Linux-only code is tested on Linux; both GOARCH values compile (TEST-10).
- [ ] Golden files changed on purpose; generated files were regenerated, not edited (TEST-11, GEN-1, GEN-2).
- [ ] The gate did not get slower without a recorded reason; new Go tests are parallel where they share nothing, and none takes more than 5 seconds (TEST-12). No slow suite was added to a push (TEST-13).

## Security and data

- [ ] Every file in `unsafe-allowlist.txt` has its reason in the module README (SEC-1).
- [ ] Untrusted device, app and model content is parsed only behind the boundary `AGENTS.md` declares, with caps (SEC-2).
- [ ] No log, metric, trace, error or test failure message carries content or secrets (SEC-3).
- [ ] Fixtures, docs and commit messages contain no real data, domains, hostnames or addresses (SEC-4).
- [ ] Every new dependency is justified; TypeScript versions are exact; a repository with npm packages or an image has the weekly look for known holes, and no file names an open one (SEC-5).
- [ ] State is recorded only after every check passed (SEC-6).
- [ ] New wire formats between machines are versioned and signed (SEC-7).
- [ ] Nothing an untrusted party writes raises privilege; security decisions prefer precision (SEC-8, SEC-9).
- [ ] Hostile input cannot panic or abort the whole operation (SEC-10).
- [ ] Untrusted text is matched in linear time with caps (SEC-11).
- [ ] Model output reaches no decision (SEC-12).
- [ ] Edge components gained no secret or power; commands to devices and hosts stay closed vocabularies (SEC-13).
- [ ] No secret entered the repository (SEC-14).

## Databases, images and UI

- [ ] No pushed migration was edited; the feature works on an empty database (DB-1, DB-2).
- [ ] Every downloaded artifact is pinned by version and SHA-256 and guarded (package name, signing certificate, ABI, uncompressed native libraries) (IMG-1, IMG-3).
- [ ] The image builds for amd64 and arm64 without heavy emulation (IMG-4).
- [ ] Removals happen in a prune stage copied into `FROM scratch`; capabilities and xattrs survived (IMG-5).
- [ ] `NOTICE` and the licence texts inside the image cover every new third-party part (IMG-6, LIC-5).
- [ ] CI caches in the registry, not the GitHub Actions cache (IMG-7).
- [ ] The image was booted and the change was seen working (IMG-8, VERIFY-2).
- [ ] Components use tokens only, pass `className` and `data-slot`, handle long and right-to-left text, are keyboard-operable with focus rings and names (A11Y), and have a story with every state (UI-1 to UI-6).
- [ ] No setState in effects, no ref access or impure calls during render; motion through the shared primitives (UI-7, UI-8).
- [ ] UI was verified by types, lint, tests and reasoning, not by opening a browser, Storybook or screenshots to look at it; headless test runs such as the axe pass are tests (VERIFY-1, A11Y-11).

## Accessibility

- [ ] The change keeps WCAG 2.2 AA; a gap it leaves is in `docs/DECISIONS.md` and the accessibility statement (A11Y-1).
- [ ] Everything new works by keyboard alone; a key-capturing surface has a documented way out that is never forwarded; single-key shortcuts are scoped to focus or can be turned off (A11Y-2).
- [ ] Route changes move focus and set the title; dialogs take, keep and return focus; nothing sticky hides the focused element; the focus indicator is an outline that forced-colours mode shows (A11Y-3).
- [ ] Every control and meaningful image has a name; icon-only controls have a tooltip or title with the same text, and tooltips open on focus and close with Escape; a control's name starts with its visible text (A11Y-4).
- [ ] Names, descriptions, `aria-*` text, tooltips and announcements come from the translation catalogue; kit defaults can be replaced through props (A11Y-5).
- [ ] Colour is not the only signal; new colour pairs have contrast tests (4.5:1 text, 3:1 non-text) in every theme (A11Y-6).
- [ ] Targets are at least 24 px, 44 px in the large density; dragging has a click and keyboard alternative (A11Y-7).
- [ ] Reduced motion, forced colours and more contrast are handled; text at 200% and a 320 px wide viewport still work (A11Y-8).
- [ ] Async status and streamed output go through persistent live regions, announced in completed pieces, never by mounting a region with its text (A11Y-9).
- [ ] Any new time limit can be turned off, adjusted or extended after a warning; actionable notifications stay while focused or hovered (A11Y-10).
- [ ] The axe pass over the stories is green without new blanket exclusions; composite widgets have keyboard and ARIA tests (A11Y-11).
- [ ] No text claims "accessible", "compliant" or "conformant" without a dated audit; the accessibility statement lists the change's known limits (A11Y-12).
- [ ] Device-side views have content descriptions, and nothing hides or spoofs the accessibility state toward other apps without a recorded decision (A11Y-13).

## Licensing, style and CI

- [ ] Code or data from elsewhere has a licence the distribution can carry and attribution in `NOTICE`, and keeps its own licence (LIC-5).
- [ ] A PolyForm Shield repository is called "source available", not "open source" (LIC-2).
- [ ] A program from a GPL-3.0-only repository is shipped only as a pinned separate program with the GPL text and its source commit in `NOTICE`, reached only between processes, and no `[[allow]]` excuses a dependency on it (LIC-4); a GPL-3.0-only repository names its GPL libraries in `NOTICE` and adds no further terms (LIC-2).
- [ ] A folder in the registry's `gpl` shares no code with the rest of its repository and is reached only between processes; every release that carries its program carries `<folder>`'s complete source, what it links included, and that source builds (LIC-2, LIC-4).
- [ ] In a pull request from outside, everyone who authored a commit has an acceptance file, not only the person who opened it, and the pull request does not touch `scripts/check-cla.sh` or the `cla` job, which run from the pull request itself (LIC-6).
- [ ] Commit messages and PR titles are one Conventional Commits line with scope, no body, no footers; PR descriptions are empty (STYLE-3).
- [ ] Comments explain only the non-obvious (STYLE-2).
- [ ] Every file is in English (STYLE-1); names and layout follow STYLE-4 and STYLE-5.
- [ ] Lint configs were not loosened; no `//nolint` without a reason, no `@ts-ignore` (STYLE-7).
- [ ] Modules in `widgets/<slug>/` and the examples, templates and guide snippets that show them keep STYLE-8: at most one default export per file (the main widget in `index.tsx`, the page in `pages/<name>.tsx`), named exports for the rest, imports only from `popcan/widgets`, `popcan/test` in `test.ts`, the module's own files and locked packages, hooks only while a view draws; skill views and loose pages keep their existing shape (STYLE-8).
- [ ] Every `[[allow]]` in `formula.toml` has a reason that still holds (EXC-1); departures from unchecked rules are in `docs/DECISIONS.md` (EXC-3, EXC-4).
- [ ] Workflows: actions pinned by SHA, `permissions: {}` with per-job grants, `persist-credentials: false`, the checkout token only where needed (REL-3).
- [ ] Sibling checkouts use the `siblings.toml` pins, and the jobs that check out siblings run on the `23 2 * * *` canary (REL-4).
- [ ] Images are pushed only from CI, signed and attested (REL-1, REL-2).
