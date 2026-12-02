package scs

import (
	"fmt"

	"ats-co-driver/third_party/cityhash"
	"ats-co-driver/third_party/gdeflate"
)

// Open parses a hashfs v2 archive from disk. Invalid archives still return an
// Archive with Header populated and a descriptive error (P1 semantics: the
// caller may warn+ignore).
func Open(path string) (*Archive, error) {
	return parseHashfs(path)
}

// CityHash64 is the pure-Go CityHash 1.0.2 port (PG-02; MIT).
func CityHash64(b []byte) uint64 { return cityhash.CityHash64(b) }

// Lookup returns the entry for a lowercase logical path.
func (a *Archive) Lookup(path string) *Entry { return a.lookup(path) }

// Read returns the logical file contents (TOBJ entries are converted to DDS,
// matching P1 ScsArchive.readFile).
func (a *Archive) Read(path string) ([]byte, error) {
	e := a.lookup(path)
	if e == nil {
		return nil, fmt.Errorf("entry not found: %s", path)
	}
	return a.readFile(e)
}

// ReadEntry is Read by resolved entry.
func (a *Archive) ReadEntry(e *Entry) ([]byte, error) { return a.readFile(e) }

// ReadPlainData returns the decompressed data of the first Plain/Dir/MipTail
// metadata of e (no TOBJ conversion).
func (a *Archive) ReadPlainData(e *Entry) ([]byte, error) {
	p, err := a.plainFor(e)
	if err != nil {
		return nil, err
	}
	return a.readData(p)
}

// ReadPlain decompresses p using the archive bytes (test/port API).
func (a *Archive) ReadPlain(p PlainMeta) ([]byte, error) { return a.readData(p) }

// RawData returns the stored (still compressed) bytes for p.
func (a *Archive) RawData(p PlainMeta) ([]byte, error) { return a.rawData(p) }

// PlainFor exposes metadata selection for callers that need the raw descriptor.
func (a *Archive) PlainFor(e *Entry) (PlainMeta, error) { return a.plainFor(e) }

// DirectoryListing decodes a directory entry payload into (files, subdirs).
func DirectoryListing(data []byte) (files, subdirs []string, err error) {
	return decodeDirectoryListing(data)
}

// TobjToDDS builds the implicit DDS header for a TOBJ image descriptor.
func TobjToDDS(img ImageMeta, raw []byte) ([]byte, error) { return tobjToDDS(img, raw) }

// GDeflatePage decodes one 64KiB GDEFLATE page. Kept for PG-03/P4-M1 tests.
func GDeflatePage(in []byte, outSize int) ([]byte, int) {
	return gdeflate.DecompressPage(in, outSize)
}

// GDeflateStream decodes a GDEFLATE tile stream into uncompressedSize bytes.
func GDeflateStream(in []byte, uncompressedSize int) ([]byte, error) {
	return gdeflate.DecompressTileStream(in, uncompressedSize)
}

// EntryPaths returns the entry paths known to the archive (hash order).
func (a *Archive) EntryPaths() []string {
	out := make([]string, 0, len(a.Entries))
	for _, e := range a.Entries {
		if e.Path != "" {
			out = append(out, e.Path)
		}
	}
	return out
}
