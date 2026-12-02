package parser

// P4-W3b parser performance harness (synthetic + optional real ATS archive).

import (
	"os"
	"path/filepath"
	"strconv"
	"testing"

	"ats-co-driver/internal/parser/scs"
	"ats-co-driver/internal/parser/sii"
)

func benchRoot(b *testing.B) string {
	b.Helper()
	dir, err := os.Getwd()
	if err != nil {
		b.Fatal(err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			b.Fatal("go.mod not found")
		}
		dir = parent
	}
}

func BenchmarkParserHashfsOpen(b *testing.B) {
	path := filepath.Join(benchRoot(b), "assets/golden/G-07/hashfs/basic.scs")
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		if _, err := scs.Open(path); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkParserHashfsRead(b *testing.B) {
	path := filepath.Join(benchRoot(b), "assets/golden/G-07/hashfs/basic.scs")
	a, err := scs.Open(path)
	if err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		if _, err := a.Read("def/z.txt"); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkParserSIIParse(b *testing.B) {
	data, err := os.ReadFile(filepath.Join(benchRoot(b), "assets/golden/G-08/sii/types.sii"))
	if err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		if _, err := sii.ParseText(data); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkParserGDeflateRead(b *testing.B) {
	path := filepath.Join(benchRoot(b), "assets/golden/G-07/hashfs/basic.scs")
	a, err := scs.Open(path)
	if err != nil {
		b.Fatal(err)
	}
	b.SetBytes(65536)
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		if _, err := a.Read("comp/one-tile.bin"); err != nil {
			b.Fatal(err)
		}
	}
}

// BenchmarkParserHashfsRealATS measures real game archive open on the local ATS
// installation when CODRIVER_ATS_DIR is set (P5 real-data baseline).
func BenchmarkParserHashfsRealATS(b *testing.B) {
	dir := os.Getenv("CODRIVER_ATS_DIR")
	if dir == "" {
		b.Skip("CODRIVER_ATS_DIR not set")
	}
	var pick string
	for _, name := range []string{"base.scs", "base_map.scs", "def.scs"} {
		p := filepath.Join(dir, name)
		if _, err := os.Stat(p); err == nil {
			pick = p
			break
		}
	}
	if pick == "" {
		b.Skip("no ATS base archive found")
	}
	info, _ := os.Stat(pick)
	b.Logf("archive=%s bytes=%d", pick, info.Size())
	if info.Size() > 512<<20 {
		b.Skipf("archive is %d bytes: product Open currently reads whole file; streaming implementation required before full-chain real benchmark", info.Size())
	}
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		if _, err := scs.Open(pick); err != nil {
			b.Fatal(err)
		}
	}
}

// BenchmarkParserSIILargeDirectory models a large synthetic map directory:
// one 1 MiB SII text document (many units/properties) parsed repeatedly.
func BenchmarkParserSIILargeDirectory(b *testing.B) {
	var sb []byte
	for i := 0; i < 20000; i++ {
		sb = append(sb, []byte("unit_")...)
		sb = strconv.AppendInt(sb, int64(i), 10)
		sb = append(sb, []byte(" : .city { name: \"c\" x: 1 y: 2 }\n")...)
	}
	src := append([]byte("SiiNunit {\n"), sb...)
	src = append(src, '}')
	b.SetBytes(int64(len(src)))
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := sii.ParseText(src); err != nil {
			b.Fatal(err)
		}
	}
}
