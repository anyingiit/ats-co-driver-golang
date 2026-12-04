package capture

import (
	"bytes"
	"fmt"
	"image"
	"image/jpeg"
)

// bgraToRGBA converts a BGRA pixel buffer (ScreenCaptureKit's native
// kCVPixelFormatType_32BGRA layout) into an RGBA image. Rows are Stride bytes
// apart and may contain padding after width*4 bytes.
func bgraToRGBA(data []byte, width, height, stride int) (*image.RGBA, error) {
	if width <= 0 || height <= 0 {
		return nil, fmt.Errorf("%w: invalid frame size %dx%d", ErrInvalidOptions, width, height)
	}
	if stride < width*4 {
		return nil, fmt.Errorf("%w: stride %d shorter than row width %d", ErrInvalidOptions, stride, width*4)
	}
	if len(data) < stride*height {
		return nil, fmt.Errorf("%w: frame buffer %d bytes shorter than %d", ErrInvalidOptions, len(data), stride*height)
	}
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	for y := 0; y < height; y++ {
		src := data[y*stride:]
		dst := img.Pix[y*img.Stride:]
		for x := 0; x < width; x++ {
			b, g, r, a := src[x*4], src[x*4+1], src[x*4+2], src[x*4+3]
			if a == 0 {
				a = 255
			}
			dst[x*4] = r
			dst[x*4+1] = g
			dst[x*4+2] = b
			dst[x*4+3] = a
		}
	}
	return img, nil
}

// jpegEncode is the JPEG encode seam; tests replace it to exercise the
// encoder-failure branch (a real *image.RGBA never fails to encode).
var jpegEncode = jpeg.Encode

// encodeJPEG scales-to-width is already done natively (SCStreamConfiguration
// width/height) and encodes the frame as baseline JPEG.
func encodeJPEG(img *image.RGBA, quality int) ([]byte, error) {
	if img == nil {
		return nil, fmt.Errorf("%w: nil image", ErrInvalidOptions)
	}
	if quality < MinQuality || quality > MaxQuality {
		return nil, fmt.Errorf("%w: quality %d outside %d..%d", ErrInvalidOptions, quality, MinQuality, MaxQuality)
	}
	var buf bytes.Buffer
	if err := jpegEncode(&buf, img, &jpeg.Options{Quality: quality}); err != nil {
		return nil, fmt.Errorf("capture: jpeg encode: %w", err)
	}
	return buf.Bytes(), nil
}

// encoder converts raw BGRA frames into JPEG frames with fixed parameters.
type encoder struct {
	quality  int
	encode   func(*image.RGBA, int) ([]byte, error)
	decode   func([]byte, int, int, int) (*image.RGBA, error)
	lastSize int
}

func newEncoder(quality int) *encoder {
	return &encoder{quality: quality, encode: encodeJPEG, decode: bgraToRGBA}
}

// encodeFrame converts one native frame into an Encoded JPEG frame.
func (e *encoder) encodeFrame(raw RawFrame) (Encoded, error) {
	img, err := e.decode(raw.Data, raw.Width, raw.Height, raw.Stride)
	if err != nil {
		return Encoded{}, err
	}
	jpg, err := e.encode(img, e.quality)
	if err != nil {
		return Encoded{}, err
	}
	e.lastSize = len(jpg)
	return Encoded{JPEG: jpg, Width: raw.Width, Height: raw.Height}, nil
}
