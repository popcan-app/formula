# internal/config

Parses `formula.toml` (`Parse`) and `registry.toml` (`ParseRegistry`).

- `Parse` accepts at most 1 MiB of UTF-8, rejects unknown fields, requires `[repo] name` (lowercase letters, digits, dashes, at most 63), and requires every `[[allow]]` to have a check, a non-blank reason and a clean repository-relative path (`.` or a path with no `..`, leading `/`, backslash, empty or `.` component). Check ids are validated by `internal/check`, which owns the catalog. Fuzzed by `FuzzParse`: whatever it accepts satisfies these invariants.
- `ParseRegistry` rejects unknown fields and validates every entry: status `active | planned | retired`, stack `go | ts | go+ts | image | android`, visibility `private | public`, a licence exactly when public and one of `Apache`, `Shield` and `GPL`, deps that exist, are not the repository itself, not retired (unless the dependant is retired too), not listed twice, never with GPL code (`Entry.HasGPL()`: under `GPL` or with `gpl` folders), only under `Apache` when the dependant has GPL code itself, `gpl` folders that are plain names of the root, not listed twice and only in a repository under `Apache`, and no dependency cycle (reported as `a -> b -> a`). `Names()` is sorted. `Entry.PackageLicense()` is the `license` value its `package.json` files carry.
- Errors carry the field and the problem, never the file's content beyond a key name.
