# Questions

What only the maintainer can decide, each with a recommended answer. An answered question moves to [DECISIONS.md](DECISIONS.md).

## 1. Visibility of molo-relay

The registry lists molo-relay as private because the brief gave no visibility. Popcan's own repository is public since 2026-12-05 (DECISIONS.md 28). Recommended: private until the relay's protocol is stable; a public relay can be self-hosted, which may matter later.

## 3. Where Molo's Rust `link/` sidecar lives

The rules know Go and TypeScript only. Recommended: its own repository `link` (stack would need a `rust` value and a Cargo template) once Molo moves; until then it stays a nested directory of popcan, with the exception to STYLE-5 recorded in popcan's DECISIONS.md.

## 4. Installing formula versus running it from the checkout

Templates fall back to `mise exec -C ../formula -- go run ./cmd/formula`. Recommended: keep it; when CI time matters, add `"go:github.com/popcan-app/formula/cmd/formula" = "<sha>"` to each repository's `mise.toml` with `GOPRIVATE` set, so the pinned version is installed once and cached.

## 5. Should IMG-ROOT be an error?

It is a warning because formula cannot see a base image's default user. Recommended: keep it a warning; image repositories that run as root (redroid) allow it with the reason anyway.

## 6. Native arm64 runners for private repositories

`templates/image.yml` builds arm64 on `ubuntu-24.04-arm`. Recommended: keep native runners (they are free for public repositories, which redroid is); a private image repository would switch to QEMU or a larger-runner plan.

## 7. Shared lint config files

`.golangci.yml`, `.oxlintrc.json` and `.oxfmtrc.json` are templates, so they can drift. Recommended: add `MOD-LINTS` (PLAN.md phase 2) that checks the baseline is kept rather than syncing the files byte-identical, since repositories legitimately add ignore paths.
