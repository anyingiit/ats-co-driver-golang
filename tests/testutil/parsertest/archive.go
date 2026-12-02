package parsertest

// Archive directory walker (test/diagnostic only; approved by lead W3d).
// Builds a path -> archive entry index by walking hashfs directory entries;
// it does not change product path semantics (product parser has no path index).

import (
	"fmt"
	"path"
	"sort"
	"testing"

	"ats-co-driver/internal/parser/scs"
)

// WalkArchive returns logical paths discovered by walking directory entries.
// Paths use forward slashes and exclude the leading slash.
func WalkArchive(t *testing.T, a *scs.Archive) (map[string]*scs.Entry, error) {
	t.Helper()
	out := map[string]*scs.Entry{}
	root := a.Lookup("")
	if root == nil {
		return nil, fmt.Errorf("archive has no root directory entry")
	}
	var walk func(prefix string, dir *scs.Entry) error
	walk = func(prefix string, dir *scs.Entry) error {
		raw, err := a.ReadPlainData(dir)
		if err != nil {
			return err
		}
		files, subdirs, err := scs.DirectoryListing(raw)
		if err != nil {
			return err
		}
		for _, name := range files {
			full := path.Join(prefix, name)
			e := a.Lookup(full)
			if e == nil {
				continue
			}
			out[full] = e
		}
		for _, name := range subdirs {
			full := path.Join(prefix, name)
			e := a.Lookup(full)
			if e == nil {
				continue
			}
			if err := walk(full, e); err != nil {
				return err
			}
		}
		return nil
	}
	if err := walk("", root); err != nil {
		return nil, err
	}
	return out, nil
}

// WalkArchivePaths is WalkArchive returning sorted logical paths.
func WalkArchivePaths(t *testing.T, a *scs.Archive) ([]string, map[string]*scs.Entry, error) {
	t.Helper()
	m, err := WalkArchive(t, a)
	if err != nil {
		return nil, nil, err
	}
	paths := make([]string, 0, len(m))
	for p := range m {
		paths = append(paths, p)
	}
	sort.Strings(paths)
	return paths, m, nil
}
