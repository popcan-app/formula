# internal/repo

Read-only, bounded view of one repository directory, used by every check.

- `Open(dir)` walks the tree breadth-first in name order through Go's `os.Root`, never following a symlink (symlinks are listed with kind `Symlink` and recorded in `Problems`), and skips `.git` and `node_modules` at any depth, any directory below the root that holds its own `.git` (a nested repository or worktree), `dist` and `storybook-static` at the root or beside a `package.json`, and `testdata` except beside a `package.json` or below a `src` directory. It stops at 200 000 entries or 64 levels and records each limit hit or unreadable directory in `Problems`.
- `Read(rel, limit)` refuses a path any component of which is a symlink, anything but a regular file, anything outside the root, and anything larger than `limit` (default 4 MiB).
- `Kind`, `Exists`, `Files`, `Entries`, `Children` answer from the walk, falling back to `Lstat` for skipped paths.
- `WriteFile(rel, data)` is used only by `formula sync`: it creates parent directories inside the root and sets mode 0755 for `.sh`, 0644 otherwise.
