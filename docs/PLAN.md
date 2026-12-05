# Plan

formula is the rules repository of popcan-app: the rules text, the registry, templates, shared scripts and the `formula` CLI. This plan covers formula itself and, because the registry lists them, the repositories that come next.

## Goals

- One set of rules for every popcan repository, synced byte-identical and checked in every `make check`.
- Cheap, deterministic checks: no network, no git, no sibling reads; everything else in the review checklist.
- Templates that make a new repository green on its first commit.

## Non-goals

- Publishing anything (packages, modules, binaries). formula runs from a checkout or `go install`.
- Licence tiers, contribution agreements, semver promises.
- Running a repository's own tools: `formula check` checks structure and pins, `make check` runs the tools.

## Phases

1. **Stage 1: foundation (2026-12-04) — done.** Rules v1 adapted from peleda's dojo (AGT, WORK, MOD, DOC, TEST, SEC, LIC, STYLE, REL, EXC) plus popcan's own GEN, DB, IMG, UI and VERIFY; registry with formula, label, redroid (planned), molo (planned, becomes popcan) and molo-relay (planned); templates for Go, TypeScript and image repositories; shared `check-fast.sh`, `fuzz.sh`, `siblings-refs.sh`; the CLI with `check`, `sync`, `report`, `rules` and the checks in [CHECKS.md](CHECKS.md). `label` started in parallel as an empty kit. No code moved from Molo.
2. **More checks — next.** In order of value:
   - `DEP-PINS`: workflow sibling checkouts use `ref: ${{ steps.siblings.outputs.<name> }}` after an `id: siblings` step, the canary schedule exists, `siblings.toml` is well-formed and complete (dojo's check, owner `popcan-app`).
   - `REL-HARDENED`: every `uses:` pinned by a 40-hex SHA, `permissions: {}` at the top, `persist-credentials: false` on every checkout.
   - `GEN-DIFF`: a `[generated]` list in `formula.toml` and a `check` recipe ending in `git diff --exit-code` over it (GEN-1).
   - `MOD-LINTS`: `.golangci.yml` keeps the template's baseline linters and formatters; `.oxlintrc.json` keeps correctness at error; `tsconfig` keeps `strict` and `noUncheckedIndexedAccess`.
   - `SHARED-DEPS`: Go repositories have a `vuln` target; TypeScript repositories have `bunfig.toml` with `exact = true`.
   - `MOD-EXIT`: `os.Exit`, `log.Fatal` and `panic` outside `cmd/` and tests (until then `forbidigo` in the template covers it).
   - `formula siblings bump [NAME...]` and `formula siblings status`, writing `siblings.toml` from the siblings' local HEADs (refusing dirty trees and warning on unpushed commits).
3. **Public repositories (2026-12-05) — done.** Every repository except cannery is public under Apache-2.0 (DECISIONS.md 28): the registry says so, and formula, label, popcan and translations carry `LICENSE`, `Apache-2.0` in their `package.json` files and `NOTICE` where third-party material needs it.
4. **CI for formula itself — when the repository is pushed.** `.github/workflows/ci.yml` runs `make check`, `make vuln` and the nightly fuzz job; it needs nothing beyond the default token.

## Next repositories

### redroid: Popcan's own Android images (planned, public, Apache-2.0)

`ghcr.io/popcan-app/redroid:<android>`, derived from holtdroid/holtdroid-redroid, built for what Popcan needs. Not created in stage 1; formula already carries its rules (IMG-1 to IMG-8) and its registry entry.

- **Targets.** Android 16 first (needs the kernel-compat shims and userfaultfd), 15 kept as the fallback e2e runs on, 11 to 14 dropped. `linux/amd64` and `linux/arm64`, both from redroid's `_64only` bases pinned by digest; no 32-bit ABIs, so no `libndk_translation` by default. Mesa only in a `-gpu` variant; the default renders in software.
- **WebView and browser.** The AOSP WebView at `/system/product/app/webview/webview.apk` is replaced by the `com.android.webview` build from holtdroid/chromium-builds for the target ABI; Chromium (`org.chromium.chrome`) is installed as a plain system app at `/system/product/app/Chromium/` and made the default browser through `config_defaultBrowser` in the overlay. Both are pinned by release version and SHA-256 (from the release's `release.json`, since GitHub reports no asset digest), downloaded on the build platform, checked with `sha256sum -c`, and guarded: `aapt2 dump packagename`, the signing certificate digest of Chromium's public debug key via `apksigner verify --print-certs`, the target ABI, and uncompressed native libraries. The re-sign stage of holtdroid-redroid goes away because the builds are already debug-signed. The provider overlay keeps `com.android.webview` with no `<signature>` element.
- **Removed system apps.** Physically removed in a prune stage (IMG-5): QuickSearchBox, Calendar (the provider stays), Music, MusicFX, PhotoTable, BasicDreams, LiveWallpapersPicker, WallpaperCropper, EasterEgg, Traceur, DeviceAsWebcam, BookmarkProvider, BuiltInPrintService, PrintRecommendationService, Provision, ManagedProvisioning, DeviceDiagnostics, DynamicSystemInstallationService, AccessibilityMenu, MtpService. Kept for now: Launcher3QuickStep (recents and the HOME fallback until Popcan's home is baked in), Browser2 hidden (e2e uses `org.chromium.webview_shell` until it has its own fixture), LatinIME (until Popcan's IME ships), Contacts, Gallery2, DocumentsUI, Camera2, DeskClock, Settings, SystemUI, Telecom, TeleService, DeviceLock and every provider and shell tool. Packages inside APEXes (OnDevicePersonalization, FederatedCompute, rkpd, NFC, Health Connect) stay excluded through sysconfig.
- **Prune stage.** A Debian stage copies the assembled root filesystem, deletes the removed apps and the old WebView's `oat/` and `lib/`, and is copied whole into `FROM scratch` with `ENTRYPOINT` and `CMD` repeated, because removing files in a later layer does not shrink the 700 MB base layer. File capabilities (`getcap /system/bin/run-as`) and xattrs are checked before and after.
- **CI.** One job per Android version and architecture on native runners, pushed by digest and merged (`templates/image.yml`); cache in the registry (`type=registry,ref=ghcr.io/popcan-app/redroid:cache-<android>-<arch>,mode=max,ignore-error=true`), never the 10 GB GitHub Actions cache that broke holtdroid-redroid's CI; provenance, SBOM, cosign and attestation from the `release` environment.
- **Licences.** Apache-2.0 like redroid and holtdroid-redroid, with `NOTICE` listing redroid, AOSP, Chromium and WebView (BSD with their bundled licences), Mesa (MIT) and every other component, and the licence texts inside the image (IMG-6).
- **Verification.** Every change boots in a local container or Lima VM (IMG-8): packages present or gone, `dumpsys webviewupdate` shows the new provider, the browser role holder is Chromium, boot reaches home. Chromium 157+ needs a boot and WebGL test under software rendering before relying on it.
- **Known costs and open points.** Chromium and WebView add about 640 MB uncompressed per architecture (unmeasured compressed; likely 250 to 350 MB), against the plan's 600 to 700 MB "lite" target; a smaller chromium-builds flavour is the lever. Whether WebViewUpdateService skips the factory version floor on debuggable builds, and whether `adb install -d` downgrades work, are unverified.
- **First steps when it starts.** Create the repository from `templates/` (`Makefile-image`, `mise-image.toml`, `image.yml`, `ci.yml`), `formula.toml` with `[[allow]] IMG-ROOT` (Android init runs as root), `NOTICE`, `versions/<android>.env` and `versions/chromium.env` with the pins, then the prune and download stages; move the registry entry to `active`.

### label stage 2: Molo's components move into the kit

Started empty in stage 1 (see label's own `docs/PLAN.md` for the order). The rules that matter: UI-1 to UI-8, MOD-10 (once the kit owns a component, Molo deletes its own), MOD-9 (Molo's consumption updates in the same piece of work), and DEP-DIRECTION: the registry already lets molo depend on label. Molo consumes the kit without publishing: a vendored copy at a pinned commit, the way Molo vendors holtdroid's device screen today, checked fresh by `make check` (GEN-1).

### molo → popcan

Molo (today github.com/holtdroid/molo) moves into the organization as `popcan` (registry entry `molo`, `becomes = "popcan"`). When it moves:

1. Transfer or recreate the repository under popcan-app; rename the registry entry to `popcan` with status `active`, keep `deps = ["label"]`.
2. Module path `github.com/popcan-app/popcan`, TypeScript scope `@popcan/`, images `ghcr.io/popcan-app/*`.
3. Adopt the rules: `formula.toml`, `formula sync`, AGENTS.md's first paragraph and CLAUDE.md's imports, the `formula` target in its Makefile; harden CI (REL-3: SHA pins, `permissions: {}`, `persist-credentials: false`); move placeholders from `example.dev` to reserved names (SEC-4); translate the Russian docs (STYLE-1); decide where the Rust `link/` sidecar lives (QUESTIONS.md).
4. molo-relay follows the same steps as its own repository.
