package scs

import (
	"bytes"
	"compress/zlib"
	"fmt"
	"io"
	"os"

	"ats-co-driver/third_party/cityhash"
	"ats-co-driver/third_party/gdeflate"
)

const (
	plainType       = 128
	tobjTypeImage   = 1
	tobjTypeSample  = 2
	tobjTypeMipTail = 132
	dirType         = 129
)

type PlainMeta struct {
	Compression          int
	CompressedSize, Size int
	Offset               int64
}
type ImageMeta struct {
	Width, Height       int
	Format, MipmapCount int
}
type SampleMeta struct{}
type PmaMeta struct{}
type PmgMeta struct{}
type Meta struct {
	Type  int
	Plain PlainMeta
	Img   ImageMeta
}
type Entry struct {
	Hash  uint64
	IsDir bool
	Metas []Meta
	Path  string
}

type HashfsHeader struct {
	Magic                       string
	Version                     int16
	HashMethod                  string
	EntryCount                  int
	EntryTableCompressedSize    int
	MetadataTableSize           int
	MetadataTableCompressedSize int
	EntryTableOffset            uint64
	MetadataTableOffset         uint64
}

// Archive is a streaming hashfs v2 reader. The archive file is opened once and
// table/data reads use ReadAt, so multi-GB archives (real ATS base.scs) do not
// need to fit in memory. Bytes is only used by test-only in-memory archives.
type Archive struct {
	Path    string
	Bytes   []byte
	Header  HashfsHeader
	Entries []*Entry
	ByHash  map[uint64]*Entry
	file    *os.File
	size    int64
}

func u32(b []byte, off int) uint32 { return binaryLE.Uint32(b[off:]) }
func u64(b []byte, off int) uint64 { return binaryLE.Uint64(b[off:]) }

func (a *Archive) readAt(off int64, size int) ([]byte, error) {
	if a.Bytes != nil {
		return a.Bytes[off : off+int64(size)], nil
	}
	buf := make([]byte, size)
	if _, err := a.file.ReadAt(buf, off); err != nil {
		return nil, err
	}
	return buf, nil
}

func (a *Archive) fileSize() int64 {
	if a.Bytes != nil {
		return int64(len(a.Bytes))
	}
	return a.size
}

// readTable reads a table section and returns its uncompressed bytes.
// Real archives declare a metadata table size that is smaller than the actual
// zlib output; therefore compressed tables are always decoded to their actual
// length instead of trusting the header's raw size.
func (a *Archive) readTable(off uint64, storedSize, rawSize int) ([]byte, error) {
	if int64(off) > a.fileSize() {
		return nil, fmt.Errorf("table offset out of range")
	}
	if storedSize == rawSize {
		if int64(off)+int64(storedSize) > a.fileSize() {
			return nil, fmt.Errorf("table truncated")
		}
		return a.readAt(int64(off), storedSize)
	}
	if int64(off)+int64(storedSize) > a.fileSize() {
		return nil, fmt.Errorf("compressed table truncated")
	}
	raw, _ := a.readAt(int64(off), storedSize)
	zr, err := zlib.NewReader(bytes.NewReader(raw))
	if err != nil {
		return nil, err
	}
	defer zr.Close()
	buf, err := io.ReadAll(zr)
	if err != nil {
		return nil, err
	}
	if len(buf) < rawSize {
		return nil, fmt.Errorf("short table: got %d want >=%d", len(buf), rawSize)
	}
	return buf, nil
}

// Open opens a hashfs v2 archive without reading the whole file.
func Open(path string) (*Archive, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	st, _ := f.Stat()
	var size int64
	if st != nil {
		size = st.Size()
	}
	a := &Archive{Path: path, file: f, size: size}
	if st.Size() < 53 {
		f.Close()
		return nil, fmt.Errorf("too short")
	}
	head, err := a.readAt(0, 53)
	if err != nil {
		f.Close()
		return nil, err
	}
	a.Header = HashfsHeader{
		Magic: string(head[0:4]), Version: int16(u32(head, 4) & 0xffff), HashMethod: string(head[8:12]),
		EntryCount: int(u32(head, 12)), EntryTableCompressedSize: int(u32(head, 16)),
		MetadataTableSize: int(u32(head, 20)), MetadataTableCompressedSize: int(u32(head, 24)),
		EntryTableOffset: u64(head, 28), MetadataTableOffset: u64(head, 36),
	}
	if a.Header.Magic != "SCS#" || a.Header.Version != 2 || a.Header.HashMethod != "CITY" {
		return a, fmt.Errorf("invalid hashfs archive")
	}
	entryTable, err := a.readTable(a.Header.EntryTableOffset, a.Header.EntryTableCompressedSize, 16*a.Header.EntryCount)
	if err != nil {
		return nil, fmt.Errorf("entry table: %w", err)
	}
	metaTable, err := a.readTable(a.Header.MetadataTableOffset, a.Header.MetadataTableCompressedSize, a.Header.MetadataTableSize)
	if err != nil {
		return nil, fmt.Errorf("metadata table: %w", err)
	}
	a.ByHash = map[uint64]*Entry{}
	for i := 0; i < a.Header.EntryCount; i++ {
		base := i * 16
		e := &Entry{Hash: u64(entryTable, base)}
		metaIndex := int(u32(entryTable, base+8))
		metaCount := int(binaryLE.Uint16(entryTable[base+12:]))
		e.IsDir = entryTable[base+14]&1 != 0
		for j := 0; j < metaCount; j++ {
			slot := 4 * (metaIndex + j)
			if slot+4 > len(metaTable) {
				return nil, fmt.Errorf("metadata slot out of range")
			}
			idx := int(uint32(metaTable[slot]) | uint32(metaTable[slot+1])<<8 | uint32(metaTable[slot+2])<<16)
			typ := int(metaTable[slot+3])
			desc := 4 * idx
			m := Meta{Type: typ}
			switch typ {
			case plainType, dirType, tobjTypeMipTail:
				if desc+16 > len(metaTable) {
					return nil, fmt.Errorf("plain meta out of range")
				}
				packed := u32(metaTable, desc)
				m.Plain = PlainMeta{Compression: int((packed >> 28) & 0xf), CompressedSize: int(packed & 0x0fffffff), Size: int(u32(metaTable, desc+4) & 0x0fffffff), Offset: int64(u32(metaTable, desc+12)) * 16}
			case tobjTypeImage:
				if desc+8 > len(metaTable) {
					return nil, fmt.Errorf("image meta out of range")
				}
				w := int(binaryLE.Uint16(metaTable[desc:])) + 1
				hh := int(binaryLE.Uint16(metaTable[desc+2:])) + 1
				n := u32(metaTable, desc+4)
				m.Img = ImageMeta{Width: w, Height: hh, Format: int((n >> 4) & 0xff), MipmapCount: 1 + int(n&0xf)}
			case tobjTypeSample:
				if desc+4 > len(metaTable) {
					return nil, fmt.Errorf("sample meta out of range")
				}
			case 5:
				if desc+32 > len(metaTable) {
					return nil, fmt.Errorf("pma info out of range")
				}
			case 6:
				if desc+8 > len(metaTable) {
					return nil, fmt.Errorf("pmg info out of range")
				}
			default:
				return nil, fmt.Errorf("unsupported metadata type %d", typ)
			}
			e.Metas = append(e.Metas, m)
		}
		a.Entries = append(a.Entries, e)
		a.ByHash[e.Hash] = e
	}
	return a, nil
}

// Close releases the archive file handle. It is idempotent.
func (a *Archive) Close() error {
	if a.file != nil {
		err := a.file.Close()
		a.file = nil
		return err
	}
	return nil
}

func (a *Archive) lookup(path string) *Entry { return a.ByHash[cityhash.CityHash64([]byte(path))] }

func (a *Archive) rawData(p PlainMeta) ([]byte, error) {
	if p.Offset < 0 || p.Offset+int64(p.CompressedSize) > a.fileSize() {
		return nil, fmt.Errorf("data out of range")
	}
	return a.readAt(p.Offset, p.CompressedSize)
}

func (a *Archive) plainFor(e *Entry) (PlainMeta, error) {
	for _, m := range e.Metas {
		if m.Type == plainType || m.Type == dirType || m.Type == tobjTypeMipTail {
			return m.Plain, nil
		}
	}
	return PlainMeta{}, fmt.Errorf("no plain metadata")
}

func (a *Archive) readData(p PlainMeta) ([]byte, error) {
	raw, err := a.rawData(p)
	if err != nil {
		return nil, err
	}
	switch p.Compression {
	case 0:
		if len(raw) != p.Size {
			return nil, fmt.Errorf("size mismatch %d != %d", len(raw), p.Size)
		}
		return raw, nil
	case 1:
		zr, err := zlib.NewReader(bytes.NewReader(raw))
		if err != nil {
			return nil, err
		}
		defer zr.Close()
		buf := make([]byte, p.Size)
		if _, err := io.ReadFull(zr, buf); err != nil {
			return nil, err
		}
		return buf, nil
	case 3:
		return gdeflate.DecompressTileStream(raw, p.Size)
	default:
		return nil, fmt.Errorf("unsupported compression type %d", p.Compression)
	}
}

func decodeDirectoryListing(data []byte) (files, subdirs []string, err error) {
	if len(data) < 4 {
		return nil, nil, fmt.Errorf("directory too short")
	}
	n := int(u32(data, 0))
	if 4+n > len(data) {
		return nil, nil, fmt.Errorf("directory lengths out of range")
	}
	off := 4 + n
	for i := 0; i < n; i++ {
		l := int(data[4+i])
		if off+l > len(data) {
			return nil, nil, fmt.Errorf("directory string out of range")
		}
		s := string(data[off : off+l])
		off += l
		if len(s) > 0 && s[0] == '/' {
			subdirs = append(subdirs, s[1:])
		} else {
			files = append(files, s)
		}
	}
	return files, subdirs, nil
}

func (a *Archive) readFile(e *Entry) ([]byte, error) {
	if len(e.Metas) == 3 {
		var img *ImageMeta
		var tail *PlainMeta
		for i := range e.Metas {
			switch e.Metas[i].Type {
			case tobjTypeImage:
				img = &e.Metas[i].Img
			case tobjTypeMipTail:
				tail = &e.Metas[i].Plain
			}
		}
		if img == nil || tail == nil {
			return nil, fmt.Errorf("tobj metadata incomplete")
		}
		raw, err := a.readData(*tail)
		if err != nil {
			return nil, err
		}
		return tobjToDDS(*img, raw)
	}
	p, err := a.plainFor(e)
	if err != nil {
		return nil, err
	}
	return a.readData(p)
}
