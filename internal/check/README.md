# internal/check

Runs the checks of [docs/CHECKS.md](../../docs/CHECKS.md) on one repository (`Run`) or every repository of a workspace (`Workspace`), from the assets it is given (rules text, registry, shared scripts, licence texts, contributor documents), so tests use small fixtures and the binary uses the embedded copies.

API:

- `Run(dir, Assets) (Report, error)`: the error is only for a directory that cannot be opened; everything else is a finding. Findings are sorted errors first, then by check id, path and message, and deduplicated. `[[allow]]` entries move covered findings to `Excused`; unused entries become `CFG-UNUSED-ALLOW`.
- `Workspace(dir, Assets)`: keyed by directory name, runs `Run` on each non-hidden subdirectory that has a `formula.toml` or a registered name (failing when `formula.toml` names another repository), lists git checkouts the registry does not know and symlinked entries as failing rows, and adds a row for every registered repository that is absent.
- `Catalog`, `Lookup`, `Excusable`: every check id with its severity, rules and fix hint.
- `LicenseFiles`, `ShieldNotice`, `HasShieldNotice`: the licence files a registry entry needs and the two `NOTICE` lines of a PolyForm Shield repository, shared with `internal/install`.
- Pure helpers with their own tests: `ScanGo`, `ScanScript`, `ScanColors`, `ScanTabIndex`, `ScanImgAlt`, `ScanZoom`, `ScanOutline`, `CheckDockerfile`, `ParseMakefile`, `ParsePackage`, `FirstParagraph`.

Guarantees:

- Reads only through `internal/repo`: no symlink is followed, nothing outside the repository is opened, siblings are named lexically and never read.
- Never panics on repository content and never fails as a whole on it: an unreadable file is a `REPO-READ` finding and the other checks still run.
- Bounded: the walk limits of `internal/repo`, 1 MiB per manifest and `formula.toml`, 4 MiB per scanned file.
- Equal input gives equal output.

Fixture repositories live in `testdata/repos/<case>/` with the expected findings in `<case>.golden`; `go test ./internal/check -update` rewrites the golden files.
