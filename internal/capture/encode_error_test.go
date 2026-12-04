package capture

import (
	"errors"
	"image"
	"image/jpeg"
	"io"
	"testing"
)

func TestEncodeJPEGEncodeFailure(t *testing.T) {
	original := jpegEncode
	t.Cleanup(func() { jpegEncode = original })
	jpegEncode = func(io.Writer, image.Image, *jpeg.Options) error { return errBoom }
	img := image.NewRGBA(image.Rect(0, 0, 2, 2))
	_, err := encodeJPEG(img, 60)
	if !errors.Is(err, errBoom) {
		t.Fatalf("err = %v want boom", err)
	}
}
