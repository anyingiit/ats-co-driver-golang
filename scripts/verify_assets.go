// Script: verify embedded web/maplibre assets against the sealed manifest.
// Usage: go run ./scripts/verify_assets.go
package main

import (
	"fmt"
	"os"

	"ats-co-driver/internal/assets"
)

func main() {
	if err := assets.Verify(); err != nil {
		fmt.Fprintln(os.Stderr, "asset verify:", err)
		os.Exit(1)
	}
	n, _ := assets.Manifest()
	fmt.Printf("assets: OK (%d web/maplibre entries)\n", len(n))
}
