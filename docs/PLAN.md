# Plan

formula is the rules repository of popcan-app: the rules text, the registry, templates, shared scripts and the `formula` CLI. This plan covers formula itself and, because the registry lists them, the repositories that come next.

## Goals

- One set of rules for every popcan repository, synced byte-identical and checked in every `make check`.
- Cheap, deterministic checks: no network, no git, no sibling reads; everything else in the review checklist.
- Templates that make a new repository green on its first commit.

## Non-goals

- Publishing anything (packages, modules, binaries). formula runs from a checkout or `go install`.
- Licence tiers, semver promises.
- Running a repository's own tools: `formula check` checks structure and pins, `make check` runs the tools.

## Phases

1. **Stage 1: foundation (2026-12-04) — done.** Rules v1 adapted from peleda's dojo (AGT, WORK, MOD, DOC, TEST, SEC, LIC, STYLE, REL, EXC) plus popcan's own GEN, DB, IMG, UI and VERIFY; registry with formula, label, redroid (planned), popcan (planned) and relay (planned); templates for Go, TypeScript and image repositories; shared `check-fast.sh`, `fuzz.sh`, `siblings-refs.sh`; the CLI with `check`, `sync`, `report`, `rules` and the checks in [CHECKS.md](CHECKS.md). `label` started in parallel as an empty kit. No code was carried over from earlier projects.
2. **More checks — next.** In order of value:
   - `DEP-PINS`: workflow sibling checkouts use `ref: ${{ steps.siblings.outputs.<name> }}` after an `id: siblings` step, the canary schedule exists, `siblings.toml` is well-formed and complete (dojo's check, owner `popcan-app`).
   - `REL-HARDENED`: every `uses:` pinned by a 40-hex SHA, `permissions: {}` at the top, `persist-credentials: false` on every checkout.
   - `GEN-DIFF`: a `[generated]` list in `formula.toml` and a `check` recipe ending in `git diff --exit-code` over it (GEN-1).
   - `MOD-LINTS`: `.golangci.yml` keeps the template's baseline linters and formatters; `.oxlintrc.json` keeps correctness at error and, once label has gone through its findings, the `jsx-a11y` plugin with a curated rule set (DECISIONS.md 34); `tsconfig` keeps `strict` and `noUncheckedIndexedAccess`.
   - `SHARED-DEPS`: Go repositories have a `vuln` target; TypeScript repositories have `bunfig.toml` with `exact = true`.
   - `MOD-EXIT`: `os.Exit`, `log.Fatal` and `panic` outside `cmd/` and tests (until then `forbidigo` in the template covers it).
   - `A11Y-AXE`: with `[checks] ui = true`, a kit with stories has an automated accessibility pass in its tests (an axe dependency in the root `package.json` and a test or Storybook test configuration that runs it over every story), so A11Y-11 cannot be dropped silently.
   - `formula siblings bump [NAME...]` and `formula siblings status`, writing `siblings.toml` from the siblings' local HEADs (refusing dirty trees and warning on unpushed commits).
3. **Public repositories (2026-12-05) — done.** Every repository except portal is public under Apache-2.0 (DECISIONS.md 28): the registry says so, and formula, label, popcan and translations carry `LICENSE`, `Apache-2.0` in their `package.json` files and `NOTICE` where third-party material needs it.
4. **PolyForm Shield and the contributor agreement (2026-12-09) — done in formula.** Rules v2 (DECISIONS.md 29, 30): popcan, device, label and translations move to the PolyForm Shield License 1.0.0, formula and contracts stay Apache-2.0, and every public repository carries the CLA, `CONTRIBUTING.md` and the `cla` job. Each repository follows with `formula sync` and its `siblings.toml` pin.
5. **CI for formula itself — when the repository is pushed.** `.github/workflows/ci.yml` runs `make check`, `make vuln` and the nightly fuzz job; it needs nothing beyond the default token.
6. **GPL-3.0-only for store (2026-12-17) — done in formula.** Rules v4 (DECISIONS.md 33). Every other repository follows with `formula sync` and its `siblings.toml` pin.
7. **Accessibility (2026-12-19) — done in formula.** Rules v5 (DECISIONS.md 34): the A11Y section and the checks `A11Y-TABINDEX`, `A11Y-OUTLINE`, `A11Y-ALT` and `A11Y-ZOOM`. Every repository follows with `formula sync` and its `siblings.toml` pin; label, popcan and portal replace `outline-none` with `outline-hidden` in the same piece of work.
8. **Widget module house style (2026-12-20) — done.** Rules v6 (DECISIONS.md 35, 36): STYLE-8 for modules in `widgets/<slug>/`. Synced on 2026-12-20 after the widgets rework landed: popcan, label, agents, translations, contracts and device carry the v6 copy and pin formula `f3744dd` in `siblings.toml`, and the shared formula checkout moved to head. formula itself never reads module trees, so it does not check STYLE-8.
9. **Less waiting (2026-12-24) — done in formula.** Rules v7 (DECISIONS.md 37): WORK-8 to WORK-11, TEST-12 and TEST-13. Every repository follows with `formula sync` and its `siblings.toml` pin; popcan first splits its CI and speeds up its tests.
10. **A GPL program beside Apache-2.0 code, for voice (2026-12-30) — done in formula.** Rules v8 (DECISIONS.md 41): the registry field `gpl` and its part of `LIC-FILES`. Every other repository follows with `formula sync` and its `siblings.toml` pin.
11. **A repository of content (2026-12-30) — done in formula.** The stack `content`, its Makefile and the registry entry of `community` (DECISIONS.md 42). Open: AGT-5 names the stack with the next change of the rules, and the entry becomes active when the repository exists.
12. **A weekly look for known holes (2026-12-30) — done in formula.** SEC-5 and `templates/holes.yml` (DECISIONS.md 43). Every repository follows with `formula sync`; those with npm packages or an image add the workflow.

## Next repositories

### redroid: Popcan's own Android images (now `device`, DECISIONS.md 27; PolyForm Shield since 29)

`ghcr.io/popcan-app/redroid:<android>`, derived from upstream redroid, built for what Popcan needs. Not created in stage 1; formula already carries its rules (IMG-1 to IMG-8) and its registry entry.

- **Targets.** Android 16 first (needs the kernel-compat shims and userfaultfd), 15 kept as the fallback e2e runs on, 11 to 14 dropped. `linux/amd64` and `linux/arm64`, both from redroid's `_64only` bases pinned by digest; no 32-bit ABIs, so no `libndk_translation` by default. Mesa only in a `-gpu` variant; the default renders in software.
- **WebView and browser.** The AOSP WebView at `/system/product/app/webview/webview.apk` is replaced by the `com.android.webview` build from holtdroid/chromium-builds for the target ABI; Chromium (`org.chromium.chrome`) is installed as a plain system app at `/system/product/app/Chromium/` and made the default browser through `config_defaultBrowser` in the overlay. Both are pinned by release version and SHA-256 (from the release's `release.json`, since GitHub reports no asset digest), downloaded on the build platform, checked with `sha256sum -c`, and guarded: `aapt2 dump packagename`, the signing certificate digest of Chromium's public debug key via `apksigner verify --print-certs`, the target ABI, and uncompressed native libraries. No re-sign stage is needed because the builds are already debug-signed. The provider overlay keeps `com.android.webview` with no `<signature>` element.
- **Removed system apps.** Physically removed in a prune stage (IMG-5): QuickSearchBox, Calendar (the provider stays), Music, MusicFX, PhotoTable, BasicDreams, LiveWallpapersPicker, WallpaperCropper, EasterEgg, Traceur, DeviceAsWebcam, BookmarkProvider, BuiltInPrintService, PrintRecommendationService, Provision, ManagedProvisioning, DeviceDiagnostics, DynamicSystemInstallationService, AccessibilityMenu, MtpService. Kept for now: Launcher3QuickStep (recents and the HOME fallback until Popcan's home is baked in), Browser2 hidden (e2e uses `org.chromium.webview_shell` until it has its own fixture), LatinIME (until Popcan's IME ships), Contacts, Gallery2, DocumentsUI, Camera2, DeskClock, Settings, SystemUI, Telecom, TeleService, DeviceLock and every provider and shell tool. Packages inside APEXes (OnDevicePersonalization, FederatedCompute, rkpd, NFC, Health Connect) stay excluded through sysconfig.
- **Prune stage.** A Debian stage copies the assembled root filesystem, deletes the removed apps and the old WebView's `oat/` and `lib/`, and is copied whole into `FROM scratch` with `ENTRYPOINT` and `CMD` repeated, because removing files in a later layer does not shrink the 700 MB base layer. File capabilities (`getcap /system/bin/run-as`) and xattrs are checked before and after.
- **CI.** One job per Android version and architecture on native runners, pushed by digest and merged (`templates/image.yml`); cache in the registry (`type=registry,ref=ghcr.io/popcan-app/redroid:cache-<android>-<arch>,mode=max,ignore-error=true`), never the 10 GB GitHub Actions cache; provenance, SBOM, cosign and attestation from the `release` environment.
- **Licences.** Popcan's own code under PolyForm Shield (DECISIONS.md 29), with `NOTICE` listing redroid (Apache-2.0), AOSP, Chromium and WebView (BSD with their bundled licences), Mesa (MIT) and every other component, and the licence texts inside the image (IMG-6).
- **Verification.** Every change boots in a local container or Lima VM (IMG-8): packages present or gone, `dumpsys webviewupdate` shows the new provider, the browser role holder is Chromium, boot reaches home. Chromium 157+ needs a boot and WebGL test under software rendering before relying on it.
- **Known costs and open points.** Chromium and WebView add about 640 MB uncompressed per architecture (unmeasured compressed; likely 250 to 350 MB), against the plan's 600 to 700 MB "lite" target; a smaller chromium-builds flavour is the lever. Whether WebViewUpdateService skips the factory version floor on debuggable builds, and whether `adb install -d` downgrades work, are unverified.
- **First steps when it starts.** Create the repository from `templates/` (`Makefile-image`, `mise-image.toml`, `image.yml`, `ci.yml`), `formula.toml` with `[[allow]] IMG-ROOT` (Android init runs as root), `NOTICE`, `versions/<android>.env` and `versions/chromium.env` with the pins, then the prune and download stages; move the registry entry to `active`.

### label stage 2: the panel's components move into the kit

Started empty in stage 1 (see label's own `docs/PLAN.md` for the order). The rules that matter: UI-1 to UI-8, MOD-10 (once the kit owns a component, no app grows its own), MOD-9 (popcan's consumption updates in the same piece of work), and DEP-DIRECTION: the registry lets popcan depend on label. popcan consumes the kit without publishing: a vendored copy at a pinned commit, checked fresh by `make check` (GEN-1).
