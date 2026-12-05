package repo

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"slices"
	"strings"
)

type Kind int

const (
	None Kind = iota
	File
	Dir
	Symlink
	Other
)

const (
	MaxEntries   = 200_000
	MaxDepth     = 64
	MaxFileBytes = 4 << 20
)

func skip(parent, name string, parentIsPackage bool) bool {
	switch name {
	case ".git", "node_modules":
		return true
	case "dist", "storybook-static":
		return parent == "." || parentIsPackage
	case "testdata":
		return parent == "." || !parentIsPackage && !slices.Contains(strings.Split(parent, "/"), "src")
	}
	return false
}

type Entry struct {
	Path string
	Kind Kind
	Size int64
}

type Problem struct {
	Path    string
	Message string
}

type Repo struct {
	root     *os.Root
	dir      string
	entries  map[string]Entry
	all      []Entry
	files    []Entry
	Problems []Problem
}

var ErrNotRegular = errors.New("not a regular file")

func Open(dir string) (*Repo, error) {
	info, err := os.Lstat(dir)
	if err != nil {
		return nil, err
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("%s is not a directory", dir)
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, err
	}
	r := &Repo{root: root, dir: dir, entries: map[string]Entry{}}
	r.walk()
	return r, nil
}

func (r *Repo) nested(rel string) bool {
	_, err := r.root.Lstat(rel + "/.git")
	return err == nil
}

func (r *Repo) Close() error { return r.root.Close() }

func (r *Repo) Dir() string { return r.dir }

func (r *Repo) walk() {
	type item struct {
		rel   string
		depth int
	}
	queue := []item{{".", 0}}
	count := 0
	for len(queue) > 0 {
		it := queue[0]
		queue = queue[1:]
		f, err := r.root.Open(it.rel)
		if err != nil {
			r.problem(it.rel, "cannot be listed")
			continue
		}
		list, err := f.ReadDir(-1)
		_ = f.Close()
		if err != nil {
			r.problem(it.rel, "cannot be listed")
			continue
		}
		slices.SortFunc(list, func(a, b fs.DirEntry) int { return strings.Compare(a.Name(), b.Name()) })
		isPackage := slices.ContainsFunc(list, func(de fs.DirEntry) bool { return de.Name() == "package.json" && de.Type().IsRegular() })
		for _, de := range list {
			count++
			if count > MaxEntries {
				r.problem(".", fmt.Sprintf("the walk stopped at %d entries", MaxEntries))
				return
			}
			name := de.Name()
			rel := name
			if it.rel != "." {
				rel = it.rel + "/" + name
			}
			e := Entry{Path: rel}
			switch t := de.Type(); {
			case t&fs.ModeSymlink != 0:
				e.Kind = Symlink
			case t.IsDir():
				e.Kind = Dir
			case t.IsRegular():
				e.Kind = File
				if info, err := de.Info(); err == nil {
					e.Size = info.Size()
				}
			default:
				e.Kind = Other
			}
			if e.Kind == Dir && (skip(it.rel, name, isPackage) || r.nested(rel)) {
				continue
			}
			r.entries[rel] = e
			r.all = append(r.all, e)
			switch e.Kind {
			case Symlink:
				r.problem(rel, "is a symlink, not followed")
			case Dir:
				if it.depth+1 >= MaxDepth {
					r.problem(rel, fmt.Sprintf("deeper than %d levels, not walked", MaxDepth))
					continue
				}
				queue = append(queue, item{rel, it.depth + 1})
			case File:
				r.files = append(r.files, e)
			}
		}
	}
	slices.SortFunc(r.files, func(a, b Entry) int { return strings.Compare(a.Path, b.Path) })
	slices.SortFunc(r.all, func(a, b Entry) int { return strings.Compare(a.Path, b.Path) })
}

func (r *Repo) Entries() []Entry { return r.all }

func (r *Repo) Children(dir string) []Entry {
	var out []Entry
	for _, e := range r.all {
		if path.Dir(e.Path) == dir {
			out = append(out, e)
		}
	}
	return out
}

func (r *Repo) problem(p, msg string) {
	r.Problems = append(r.Problems, Problem{Path: p, Message: msg})
}

func (r *Repo) Files() []Entry { return r.files }

func (r *Repo) Kind(rel string) Kind {
	if rel == "." {
		return Dir
	}
	if e, ok := r.entries[rel]; ok {
		return e.Kind
	}
	info, err := r.root.Lstat(rel)
	if err != nil {
		return None
	}
	switch m := info.Mode(); {
	case m&fs.ModeSymlink != 0:
		return Symlink
	case m.IsDir():
		return Dir
	case m.IsRegular():
		return File
	default:
		return Other
	}
}

func (r *Repo) Exists(rel string) bool { return r.Kind(rel) != None }

func (r *Repo) Read(rel string, limit int64) ([]byte, error) {
	if limit <= 0 {
		limit = MaxFileBytes
	}
	parts := strings.Split(rel, "/")
	for i := range parts {
		p := strings.Join(parts[:i+1], "/")
		info, err := r.root.Lstat(p)
		if err != nil {
			return nil, err
		}
		if info.Mode()&fs.ModeSymlink != 0 {
			return nil, fmt.Errorf("%s is a symlink", p)
		}
	}
	f, err := r.root.Open(rel)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, ErrNotRegular
	}
	if info.Size() > limit {
		return nil, fmt.Errorf("larger than %d bytes", limit)
	}
	data, err := io.ReadAll(io.LimitReader(f, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > limit {
		return nil, fmt.Errorf("larger than %d bytes", limit)
	}
	return data, nil
}

func (r *Repo) WriteFile(rel string, data []byte) error {
	if err := r.root.MkdirAll(path.Dir(rel), 0o755); err != nil {
		return err
	}
	mode := os.FileMode(0o644)
	if strings.HasSuffix(rel, ".sh") {
		mode = 0o755
	}
	if err := r.root.WriteFile(rel, data, mode); err != nil {
		return err
	}
	return r.root.Chmod(rel, mode)
}
