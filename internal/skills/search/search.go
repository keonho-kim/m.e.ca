// Purpose: Search current installed engineering references without executing installed code.
// Pattern: Read-only filesystem traversal under a pinned skill root.
// Usage: The develop command and optional load_skill topic lookup call Find.
// Related: internal/skills/search/query.go, internal/skills/search/markdown.go, internal/skills/search/ranking.go.
package search

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"slices"
	"strings"
	"syscall"
)

var names = []string{"architecture", "backend", "frontend", "design"}

func Supports(skill string) bool { return slices.Contains(names, skill) }

// Find reads the installed dictionary and current files on every invocation.
func Find(ctx context.Context, home, skill, keywords string) ([]Match, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if skill != "" && !Supports(skill) {
		return nil, fs.ErrInvalid
	}
	account, err := os.OpenRoot(home)
	if err != nil {
		return nil, err
	}
	defer account.Close()
	root, err := subdir(account, ".meca/skills")
	if err != nil {
		return nil, err
	}
	defer root.Close()
	scripts, err := subdir(root, "architecture/scripts")
	if err != nil {
		return nil, err
	}
	defer scripts.Close()
	dict, err := regular(scripts, "terms.txt")
	if err != nil {
		return nil, err
	}
	q, err := parse(dict, keywords)
	if err = errors.Join(err, dict.Close()); err != nil {
		return nil, err
	}
	if len(q.terms) == 0 {
		return nil, nil
	}
	var best results
	buf := make([]byte, 16<<10)
	found := false
	for _, name := range names {
		if skill != "" && skill != name {
			continue
		}
		refs, err := subdir(root, name+"/references")
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, err
		}
		found = true
		err = fs.WalkDir(refs.FS(), ".", func(path string, entry fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if err = ctx.Err(); err != nil {
				return err
			}
			if !entry.Type().IsRegular() || !strings.HasSuffix(path, ".md") || strings.ContainsAny(path, "\n\r\t") {
				return nil
			}
			f, err := regular(refs, path)
			if err != nil {
				return err
			}
			match, err := q.scan(ctx, f, name, "references/"+path, buf)
			if err = errors.Join(err, f.Close()); err != nil {
				return &fs.PathError{Op: "scan", Path: path, Err: err}
			}
			best.add(match)
			return nil
		})
		if err = errors.Join(err, refs.Close()); err != nil {
			return nil, err
		}
	}
	if !found {
		return nil, fs.ErrNotExist
	}
	return best, ctx.Err()
}

func subdir(root *os.Root, path string) (*os.Root, error) {
	if !fs.ValidPath(path) {
		return nil, fs.ErrInvalid
	}
	var item string
	for part := range strings.SplitSeq(path, "/") {
		if item != "" {
			item += "/"
		}
		item += part
		info, err := root.Lstat(item)
		if err != nil {
			return nil, err
		}
		if !info.IsDir() {
			return nil, fs.ErrNotExist
		}
	}
	return root.OpenRoot(path)
}

func regular(root *os.Root, path string) (*os.File, error) {
	before, err := root.Lstat(path)
	if err != nil {
		return nil, err
	}
	if !before.Mode().IsRegular() {
		return nil, fs.ErrInvalid
	}
	f, err := root.OpenFile(path, os.O_RDONLY|syscall.O_NONBLOCK, 0)
	if err != nil {
		return nil, err
	}
	actual, err := f.Stat()
	if err != nil || !os.SameFile(before, actual) {
		return nil, errors.Join(fs.ErrInvalid, err, f.Close())
	}
	return f, nil
}
