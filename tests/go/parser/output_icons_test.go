package parser

import (
	"os"
	"path/filepath"
	"testing"

	"ats-co-driver/internal/parser/output"
)

func TestOutputIconsPlaceholderErrors(t *testing.T) {
	dir := t.TempDir()
	if err := output.WriteIconsPlaceholder(dir, "usa"); err != nil {
		t.Fatal(err)
	}
	blocker := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(blocker, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := output.WriteIconsPlaceholder(filepath.Join(blocker, "sub"), "usa"); err == nil {
		t.Fatal("mkdir error expected")
	}
	badIcon := t.TempDir()
	if err := os.Mkdir(filepath.Join(badIcon, "usa-icons.png"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := output.WriteIconsPlaceholder(badIcon, "usa"); err == nil {
		t.Fatal("icons write error expected")
	}
	badVer := t.TempDir()
	if err := os.Mkdir(filepath.Join(badVer, "usa-version.txt"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := output.WriteIconsPlaceholder(badVer, "usa"); err == nil {
		t.Fatal("version write error expected")
	}
}
