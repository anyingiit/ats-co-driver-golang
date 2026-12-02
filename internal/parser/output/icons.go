package output

// Parser icon/version sidecars (REQ-PARSER-OUT-001 file list). The full P1 icon
// atlas pipeline (tobj/DDS decode + atlas packing) is still P5; this stage
// emits a valid deterministic placeholder so mode=all has the complete file
// contract. Byte parity with P1 icons is explicitly NOT claimed.

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
)

// IconsPlaceholderVersion marks the placeholder icon sidecar in version.txt.
const IconsPlaceholderVersion = "P4-W3d-icons-placeholder"

// WriteIconsPlaceholder writes <map>-icons.png (1x1 transparent deterministic
// PNG) and <map>-version.txt. Consumers must treat the PNG as a placeholder
// until the P1 icon atlas port lands.
func WriteIconsPlaceholder(dir, mapName string) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	img := image.NewNRGBA(image.Rect(0, 0, 1, 1))
	img.Set(0, 0, color.NRGBA{A: 0})
	var buf bytes.Buffer
	_ = png.Encode(&buf, img)
	iconPath := filepath.Join(dir, mapName+"-icons.png")
	if err := os.WriteFile(iconPath, buf.Bytes(), 0o644); err != nil {
		return fmt.Errorf("write icons: %w", err)
	}
	versionPath := filepath.Join(dir, mapName+"-version.txt")
	if err := os.WriteFile(versionPath, []byte(IconsPlaceholderVersion+"\n"), 0o644); err != nil {
		return fmt.Errorf("write version: %w", err)
	}
	return nil
}
