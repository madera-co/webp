package webp

import (
	"bytes"
	"image"
	"image/color"
	"testing"
)

// gradient is an opaque NRGBA image with content, so the encoder has work to
// do and its output is not a few constant bytes.
func gradient(w, h int) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		for x := range w {
			img.SetNRGBA(x, y, color.NRGBA{R: uint8(x), G: uint8(y), B: uint8(x + y), A: 255})
		}
	}
	return img
}

// One Encoder encodes images of different sizes, larger and smaller than the
// one before, and each comes back at its own size.
func TestEncoderReuse(t *testing.T) {
	e := NewEncoder()
	for _, size := range []int{64, 480, 160, 960, 32} {
		var buf bytes.Buffer
		if err := e.Encode(&buf, gradient(size, size*3/4), Options{Quality: 75}); err != nil {
			t.Fatalf("encode %d: %v", size, err)
		}
		cfg, err := DecodeConfig(bytes.NewReader(buf.Bytes()))
		if err != nil {
			t.Fatalf("decode %d: %v", size, err)
		}
		if cfg.Width != size || cfg.Height != size*3/4 {
			t.Fatalf("encode %d: got %dx%d", size, cfg.Width, cfg.Height)
		}
	}
}

// An Encoder writes the same bytes as Encode.
func TestEncoderMatchesEncode(t *testing.T) {
	img := gradient(200, 100)
	var want, got bytes.Buffer
	if err := Encode(&want, img, Options{Quality: 75}); err != nil {
		t.Fatal(err)
	}
	e := NewEncoder()
	for range 2 { // the second call runs on the reused instance
		got.Reset()
		if err := e.Encode(&got, img, Options{Quality: 75}); err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(got.Bytes(), want.Bytes()) {
			t.Fatal("Encoder output differs from Encode")
		}
	}
}

// The comparison the Encoder exists for: allocation per encode of a
// Display-Copy-sized image, with and without a reused instance.
func BenchmarkEncodeNew(b *testing.B) {
	img := gradient(960, 960)
	b.ReportAllocs()
	for range b.N {
		if err := Encode(&bytes.Buffer{}, img, Options{Quality: 75}); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkEncoderReused(b *testing.B) {
	img := gradient(960, 960)
	e := NewEncoder()
	b.ReportAllocs()
	for range b.N {
		if err := e.Encode(&bytes.Buffer{}, img, Options{Quality: 75}); err != nil {
			b.Fatal(err)
		}
	}
}
