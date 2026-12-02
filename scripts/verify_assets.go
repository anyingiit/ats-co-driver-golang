// Script: verify embedded web/maplibre assets and optional build output invariants.
// Usage: go run ./scripts/verify_assets.go [--out DIR]
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"ats-co-driver/internal/assets"
	"ats-co-driver/internal/build"
)

func main() {
	out := ""
	if len(os.Args) > 2 && os.Args[1] == "--out" {
		out = os.Args[2]
	}
	if err := assets.Verify(); err != nil {
		fmt.Fprintln(os.Stderr, "asset verify:", err)
		os.Exit(1)
	}
	m, _ := assets.Manifest()
	fmt.Printf("assets: OK (%d web/maplibre entries)\n", len(m))
	am, err := build.LoadAssetManifest("assets/asset-manifest.json")
	if err != nil {
		fmt.Fprintln(os.Stderr, "asset manifest:", err)
		os.Exit(1)
	}
	if err := build.VerifyAssets(".", am); err != nil {
		fmt.Fprintln(os.Stderr, "sealed asset verify:", err)
		os.Exit(1)
	}
	fmt.Printf("sealed assets: OK (%d entries)\n", len(am.Files))
	if out != "" {
		files := []string{}
		filepath.Walk(out, func(p string, info os.FileInfo, err error) error {
			if err == nil && info != nil && !info.IsDir() {
				rel, _ := filepath.Rel(out, p)
				files = append(files, filepath.ToSlash(rel))
			}
			return nil
		})
		if err := build.CheckForbidden(files); err != nil {
			fmt.Fprintln(os.Stderr, "forbidden output:", err)
			os.Exit(1)
		}
		m, err := build.BuildManifestFor(out, "1.0.4", "dev", "2026-12-03T00:00:00Z", "host")
		if err != nil {
			fmt.Fprintln(os.Stderr, "build manifest:", err)
			os.Exit(1)
		}
		if err := m.Validate(); err != nil {
			fmt.Fprintln(os.Stderr, "manifest validate:", err)
			os.Exit(1)
		}
		_ = strings.TrimSpace(out)
		fmt.Println("output: OK (no forbidden legacy entries; manifest valid)")
	}
}
