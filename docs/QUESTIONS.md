# Questions

What only the maintainer can decide, each with a recommended answer. An answered question moves to [DECISIONS.md](DECISIONS.md).

## 1. Visibility of relay

The registry lists relay as private because the brief gave no visibility. Popcan's own repository is public since 2026-12-05 (DECISIONS.md 28). Recommended: private until the relay's protocol is stable; a public relay can be self-hosted, which may matter later.

## 3. Where a Rust sidecar would live

The rules know Go and TypeScript only. Recommended: if popcan needs a Rust sidecar, give it its own repository (stack would need a `rust` value and a Cargo template); until then it stays a nested directory of popcan, with the exception to STYLE-5 recorded in popcan's DECISIONS.md.

## 4. Installing formula versus running it from the checkout

Templates fall back to `mise exec -C ../formula -- go run ./cmd/formula`. Recommended: keep it; when CI time matters, add `"go:github.com/popcan-app/formula/cmd/formula" = "<sha>"` to each repository's `mise.toml` with `GOPRIVATE` set, so the pinned version is installed once and cached.

## 5. Should IMG-ROOT be an error?

It is a warning because formula cannot see a base image's default user. Recommended: keep it a warning; image repositories that run as root (redroid) allow it with the reason anyway.

## 6. Native arm64 runners for private repositories

`templates/image.yml` builds arm64 on `ubuntu-24.04-arm`. Recommended: keep native runners (they are free for public repositories, which redroid is); a private image repository would switch to QEMU or a larger-runner plan.

## 7. Shared lint config files

`.golangci.yml`, `.oxlintrc.json` and `.oxfmtrc.json` are templates, so they can drift. Recommended: add `MOD-LINTS` (PLAN.md phase 2) that checks the baseline is kept rather than syncing the files byte-identical, since repositories legitimately add ignore paths.

## 8. A lawyer's review of the licence setup

`CLA.md` version 1, the two `NOTICE` lines and the way they work with PolyForm Shield were written without a lawyer. Open points: whether accepting by a committed file is enough where the contributors live, how far moral rights can be waived there, whether the agreement needs a governing law, whether companies need an agreement of their own, and whether the separation of the GPL-3.0-only store from the programs shipped beside it (DECISIONS.md 33) holds. Recommended: have a lawyer review them before the first outside contribution is merged, and before a licence under other terms is sold; changes become version 2.
