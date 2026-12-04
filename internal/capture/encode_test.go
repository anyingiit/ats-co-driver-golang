package capture

import (
	"bytes"
	"errors"
	"image"
	"image/jpeg"
	"testing"
)

// solidBGRA builds a uniformly coloured BGRA frame.
func solidBGRA(width, height int, b, g, r, a byte) RawFrame {
	stride := width * 4
	data := make([]byte, stride*height)
	for i := 0; i < len(data); i += 4 {
		data[i] = b
		data[i+1] = g
		data[i+2] = r
		data[i+3] = a
	}
	return RawFrame{Data: data, Width: width, Height: height, Stride: stride}
}

func TestBGRAtoRGBA(t *testing.T) {
	raw := solidBGRA(2, 2, 10, 20, 30, 255)
	img, err := bgraToRGBA(raw.Data, 2, 2, raw.Stride)
	if err != nil {
		t.Fatalf("bgraToRGBA: %v", err)
	}
	if img.Bounds().Dx() != 2 || img.Bounds().Dy() != 2 {
		t.Fatalf("bounds = %v", img.Bounds())
	}
	want := []byte{30, 20, 10, 255}
	if !bytes.Equal(img.Pix[:4], want) {
		t.Fatalf("pixel = %v want %v", img.Pix[:4], want)
	}
}

func TestBGRAtoRGBATransparentBecomesOpaque(t *testing.T) {
	raw := solidBGRA(1, 1, 1, 2, 3, 0)
	img, err := bgraToRGBA(raw.Data, 1, 1, raw.Stride)
	if err != nil {
		t.Fatalf("bgraToRGBA: %v", err)
	}
	if img.Pix[3] != 255 {
		t.Fatalf("alpha = %d want 255", img.Pix[3])
	}
}

func TestBGRAtoRGBAPadding(t *testing.T) {
	// stride larger than width*4: the padding bytes must be ignored.
	stride := 12
	data := make([]byte, stride*2)
	for i := 0; i < len(data); i++ {
		data[i] = 0xEE
	}
	// row 0: one red pixel then padding
	data[0], data[1], data[2], data[3] = 0, 0, 255, 255
	img, err := bgraToRGBA(data, 2, 2, stride)
	if err != nil {
		t.Fatalf("bgraToRGBA: %v", err)
	}
	if img.Pix[0] != 255 || img.Pix[1] != 0 || img.Pix[2] != 0 {
		t.Fatalf("first pixel = %v", img.Pix[:4])
	}
	// second row starts at stride offset and is all 0xEE bytes -> b,g,r = 0xEE, a=0xEE
	if img.Pix[img.Stride] != 0xEE {
		t.Fatalf("second row red = %d", img.Pix[img.Stride])
	}
}

func TestBGRAtoRGBAErrors(t *testing.T) {
	cases := []struct {
		name   string
		data   []byte
		w, h   int
		stride int
	}{
		{"zero width", make([]byte, 16), 0, 2, 8},
		{"zero height", make([]byte, 16), 2, 0, 8},
		{"negative", make([]byte, 16), -1, 2, 8},
		{"stride too small", make([]byte, 16), 4, 1, 8},
		{"buffer too small", make([]byte, 4), 2, 2, 8},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := bgraToRGBA(tc.data, tc.w, tc.h, tc.stride); !errors.Is(err, ErrInvalidOptions) {
				t.Fatalf("err = %v want ErrInvalidOptions", err)
			}
		})
	}
}

func TestEncodeJPEG(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 8, 8))
	for i := range img.Pix {
		img.Pix[i] = byte(i * 3)
	}
	data, err := encodeJPEG(img, 60)
	if err != nil {
		t.Fatalf("encodeJPEG: %v", err)
	}
	if len(data) < 2 || data[0] != 0xFF || data[1] != 0xD8 {
		t.Fatalf("not a JPEG: % x", data[:4])
	}
	decoded, err := jpeg.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	if decoded.Bounds().Dx() != 8 || decoded.Bounds().Dy() != 8 {
		t.Fatalf("decoded bounds = %v", decoded.Bounds())
	}
}

func TestEncodeJPEGQualityAffectsSize(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 64, 64))
	for y := 0; y < 64; y++ {
		for x := 0; x < 64; x++ {
			i := y*img.Stride + x*4
			img.Pix[i] = byte(x * 4)
			img.Pix[i+1] = byte(y * 4)
			img.Pix[i+2] = byte((x * y) % 256)
			img.Pix[i+3] = 255
		}
	}
	low, err := encodeJPEG(img, 10)
	if err != nil {
		t.Fatalf("low: %v", err)
	}
	high, err := encodeJPEG(img, 95)
	if err != nil {
		t.Fatalf("high: %v", err)
	}
	if len(high) <= len(low) {
		t.Fatalf("quality 95 (%d bytes) must exceed quality 10 (%d bytes)", len(high), len(low))
	}
}

func TestEncodeJPEGErrors(t *testing.T) {
	if _, err := encodeJPEG(nil, 60); !errors.Is(err, ErrInvalidOptions) {
		t.Fatalf("nil image err = %v", err)
	}
	img := image.NewRGBA(image.Rect(0, 0, 2, 2))
	if _, err := encodeJPEG(img, MinQuality-1); !errors.Is(err, ErrInvalidOptions) {
		t.Fatalf("low quality err = %v", err)
	}
	if _, err := encodeJPEG(img, MaxQuality+1); !errors.Is(err, ErrInvalidOptions) {
		t.Fatalf("high quality err = %v", err)
	}
}

func TestEncoderEncodeFrame(t *testing.T) {
	enc := newEncoder(60)
	raw := solidBGRA(16, 9, 200, 100, 50, 255)
	out, err := enc.encodeFrame(raw)
	if err != nil {
		t.Fatalf("encodeFrame: %v", err)
	}
	if out.Width != 16 || out.Height != 9 {
		t.Fatalf("dims = %dx%d", out.Width, out.Height)
	}
	if len(out.JPEG) == 0 {
		t.Fatal("empty JPEG")
	}
	if enc.lastSize != len(out.JPEG) {
		t.Fatalf("lastSize = %d want %d", enc.lastSize, len(out.JPEG))
	}
}

func TestEncoderDecodeError(t *testing.T) {
	enc := newEncoder(60)
	if _, err := enc.encodeFrame(RawFrame{Data: []byte{1}, Width: 0, Height: 0, Stride: 4}); !errors.Is(err, ErrInvalidOptions) {
		t.Fatalf("err = %v want ErrInvalidOptions", err)
	}
}

func TestEncoderEncodeError(t *testing.T) {
	enc := newEncoder(60)
	enc.encode = func(*image.RGBA, int) ([]byte, error) { return nil, errBoom }
	if _, err := enc.encodeFrame(solidBGRA(2, 2, 1, 2, 3, 255)); !errors.Is(err, errBoom) {
		t.Fatalf("err = %v want boom", err)
	}
}
