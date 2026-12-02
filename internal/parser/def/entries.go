package def

import (
	"fmt"
	"path"
	"sync"

	"ats-co-driver/internal/parser/scs"
)

// Entries is the read-only logical file view the def pipeline consumes. It is
// the Go equivalent of the P1 CombinedEntries file map: directory listings keep
// archive/listing order and lookups are lowercase logical paths.
type Entries interface {
	// Read returns the contents of the logical file path.
	Read(path string) ([]byte, error)
	// Files returns the direct file names of dir in listing order.
	Files(dir string) ([]string, error)
	// Subdirectories returns the direct subdirectory names of dir in listing order.
	Subdirectories(dir string) ([]string, error)
}

// ArchiveEntries adapts one or more hashfs v2 archives to Entries
// (REQ-PARSER-SCS-024/025): directory listings are the ordered union across
// archives and file contents come from the last archive that defines the path.
type ArchiveEntries struct {
	archives []*scs.Archive

	mu    sync.Mutex
	files map[string][]string
	subs  map[string][]string
}

// NewArchiveEntries merges the logical file view of the given archives in
// input order (base archives first, DLC archives after).
func NewArchiveEntries(archives ...*scs.Archive) *ArchiveEntries {
	return &ArchiveEntries{archives: archives, files: map[string][]string{}, subs: map[string][]string{}}
}

// Read returns the file contents from the last archive that defines path.
func (e *ArchiveEntries) Read(p string) ([]byte, error) {
	for i := len(e.archives) - 1; i >= 0; i-- {
		a := e.archives[i]
		if entry := a.Lookup(p); entry != nil && !entry.IsDir {
			return a.Read(p)
		}
	}
	return nil, fmt.Errorf("%s does not exist", p)
}

// Files returns the ordered union of direct file names of dir.
func (e *ArchiveEntries) Files(dir string) ([]string, error) {
	files, _, err := e.listing(dir)
	return files, err
}

// Subdirectories returns the ordered union of direct subdirectory names of dir.
func (e *ArchiveEntries) Subdirectories(dir string) ([]string, error) {
	_, subs, err := e.listing(dir)
	return subs, err
}

func (e *ArchiveEntries) listing(dir string) ([]string, []string, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if files, ok := e.files[dir]; ok {
		return append([]string(nil), files...), append([]string(nil), e.subs[dir]...), nil
	}
	var files, subs []string
	seenFiles := map[string]bool{}
	seenSubs := map[string]bool{}
	for _, a := range e.archives {
		entry := a.Lookup(dir)
		if entry == nil || !entry.IsDir {
			continue
		}
		raw, err := a.ReadPlainData(entry)
		if err != nil {
			return nil, nil, err
		}
		archiveFiles, archiveSubs, err := scs.DirectoryListing(raw)
		if err != nil {
			return nil, nil, err
		}
		for _, f := range archiveFiles {
			if !seenFiles[f] {
				seenFiles[f] = true
				files = append(files, f)
			}
		}
		for _, s := range archiveSubs {
			if !seenSubs[s] {
				seenSubs[s] = true
				subs = append(subs, s)
			}
		}
	}
	if files == nil && subs == nil {
		return nil, nil, fmt.Errorf("%s does not exist", dir)
	}
	e.files[dir] = files
	e.subs[dir] = subs
	return append([]string(nil), files...), append([]string(nil), subs...), nil
}

// dirExists reports whether dir can be listed (P1 entries.files.get semantics).
func dirExists(entries Entries, dir string) bool {
	if _, err := entries.Files(dir); err != nil {
		return false
	}
	return true
}

// filesOnly filters names ending with suffix.
func filesOnly(names []string, suffix string) []string {
	out := make([]string, 0, len(names))
	for _, n := range names {
		if len(n) > len(suffix) && n[len(n)-len(suffix):] == suffix {
			out = append(out, n)
		}
	}
	return out
}

// fileExists reports whether the logical file exists.
func fileExists(entries Entries, p string) bool {
	_, err := entries.Read(p)
	return err == nil
}

var _ = path.Join
