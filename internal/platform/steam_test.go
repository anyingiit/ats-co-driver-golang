package platform

import "testing"

func TestParseLibraryFoldersVDF(t *testing.T) {
	text := "\"libraryfolders\"\n{\n  \"0\"\n  {\n    \"path\"\t\t\"C:\\\\Program Files (x86)\\\\Steam\"\n  }\n  \"1\"\n  {\n    \"path\"\t\t\"D:\\\\SteamLibrary\"\n  }\n}\n"
	got := ParseLibraryFoldersVDF(text)
	if len(got) != 2 || got[0] != "C:\\Program Files (x86)\\Steam" || got[1] != "D:\\SteamLibrary" {
		t.Fatalf("paths=%q", got)
	}
	if ParseLibraryFoldersVDF("") != nil {
		t.Fatal("empty vdf must be nil")
	}
}
