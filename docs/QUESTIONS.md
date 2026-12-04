# Questions

What only the maintainer can decide, each with a recommended answer. An answered question moves to [DECISIONS.md](DECISIONS.md).

## 1. Visibility of molo-relay

The registry lists molo-relay as private because the brief gave no visibility. Recommended: private until Popcan's own repository is public and the relay's protocol is stable; a public relay can be self-hosted, which may matter later.

## 2. Molo is public Apache-2.0 and will vendor the private kit

The registry lets molo (public) depend on label (private). A vendored copy of label inside public Molo publishes the kit's code under Molo's licence. Recommended: make label public under Apache-2.0 before Molo vendors its first component (stage 2), so the copy carries a licence it may; until then nothing is vendored and the question costs nothing.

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
