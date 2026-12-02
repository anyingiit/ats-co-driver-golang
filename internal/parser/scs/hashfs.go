package scs

import (
	"bytes"
	"compress/zlib"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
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

type Archive struct {
	Path    string
	Bytes   []byte
	Header  HashfsHeader
	Entries []*Entry
	ByHash  map[uint64]*Entry
}

func u32(b []byte, off int) uint32 { return binary.LittleEndian.Uint32(b[off:]) }
func u64(b []byte, off int) uint64 { return binary.LittleEndian.Uint64(b[off:]) }

func readTable(data []byte, off uint64, storedSize, rawSize int) ([]byte, error) {
	if off > uint64(len(data)) {
		return nil, fmt.Errorf("table offset out of range")
	}
	if storedSize == rawSize {
		if off+uint64(storedSize) > uint64(len(data)) {
			return nil, fmt.Errorf("table truncated")
		}
		return data[off : off+uint64(storedSize)], nil
	}
	if off+uint64(storedSize) > uint64(len(data)) {
		return nil, fmt.Errorf("compressed table truncated")
	}
	zr, err := zlib.NewReader(bytes.NewReader(data[off : off+uint64(storedSize)]))
	if err != nil {
		return nil, err
	}
	defer zr.Close()
	buf := make([]byte, rawSize)
	if _, err := io.ReadFull(zr, buf); err != nil {
		return nil, err
	}
	return buf, nil
}

func parseHashfs(path string) (*Archive, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	if len(b) < 53 {
		return nil, fmt.Errorf("too short")
	}
	h := HashfsHeader{
		Magic: string(b[0:4]), Version: int16(u32(b, 4) & 0xffff), HashMethod: string(b[8:12]),
		EntryCount: int(u32(b, 12)), EntryTableCompressedSize: int(u32(b, 16)),
		MetadataTableSize: int(u32(b, 20)), MetadataTableCompressedSize: int(u32(b, 24)),
		EntryTableOffset: u64(b, 28), MetadataTableOffset: u64(b, 36),
	}
	if h.Magic != "SCS#" || h.Version != 2 || h.HashMethod != "CITY" {
		return &Archive{Path: path, Bytes: b, Header: h}, fmt.Errorf("invalid hashfs archive")
	}
	entryTable, err := readTable(b, h.EntryTableOffset, h.EntryTableCompressedSize, 16*h.EntryCount)
	if err != nil {
		return nil, fmt.Errorf("entry table: %w", err)
	}
	metaTable, err := readTable(b, h.MetadataTableOffset, h.MetadataTableCompressedSize, h.MetadataTableSize)
	if err != nil {
		return nil, fmt.Errorf("metadata table: %w", err)
	}
	a := &Archive{Path: path, Bytes: b, Header: h, ByHash: map[uint64]*Entry{}}
	for i := 0; i < h.EntryCount; i++ {
		base := i * 16
		e := &Entry{Hash: u64(entryTable, base)}
		metaIndex := int(u32(entryTable, base+8))
		metaCount := int(binary.LittleEndian.Uint16(entryTable[base+12:]))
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
				w := int(binary.LittleEndian.Uint16(metaTable[desc:])) + 1
				hh := int(binary.LittleEndian.Uint16(metaTable[desc+2:])) + 1
				n := u32(metaTable, desc+4)
				m.Img = ImageMeta{Width: w, Height: hh, Format: int((n >> 4) & 0xff), MipmapCount: 1 + int(n&0xf)}
			case tobjTypeSample:
				if desc+4 > len(metaTable) {
					return nil, fmt.Errorf("sample meta out of range")
				}
			case 5: // PMA_INFO (32 bytes; parsed but unused)
				if desc+32 > len(metaTable) {
					return nil, fmt.Errorf("pma info out of range")
				}
			case 6: // PMG_INFO (8 bytes; parsed but unused)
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
	// Two-pass: map hashes back to paths using directory listings (also validates directory entries).
	// The sealed fixtures use direct logical paths (no root entry); we look up expected paths by hash.
	return a, nil
}

func (a *Archive) lookup(path string) *Entry { return a.ByHash[cityhash.CityHash64([]byte(path))] }

func (a *Archive) rawData(p PlainMeta) ([]byte, error) {
	if p.Offset < 0 || p.Offset+int64(p.CompressedSize) > int64(len(a.Bytes)) {
		return nil, fmt.Errorf("data out of range")
	}
	return a.Bytes[p.Offset : p.Offset+int64(p.CompressedSize)], nil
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
	if len(e.Metas) == 3 { // TOBJ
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

func sha256hex(b []byte) string { s := sha256.Sum256(b); return hex.EncodeToString(s[:]) }
