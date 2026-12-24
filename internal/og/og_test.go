package og_test

import (
	"bytes"
	"image/png"
	"testing"
	"time"

	"blog.thein3rovert.dev/internal/og"
)

func TestRenderPNG(t *testing.T) {
	data, err := og.RenderPNG("Moving My DNS from GoDaddy to Cloudflare: The Full Story", time.Date(2026, 10, 25, 0, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatalf("RenderPNG: %v", err)
	}
	img, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("png.Decode: %v", err)
	}
	b := img.Bounds()
	if b.Dx() != og.Width || b.Dy() != og.Height {
		t.Errorf("got %dx%d, want %dx%d", b.Dx(), b.Dy(), og.Width, og.Height)
	}
	// Verify top accent bar uses Ardoise ochre (#dbb57c) and body uses darker slate (#262c35).
	r, g, bl, _ := img.At(10, 2).RGBA()
	if uint8(r>>8) != 0xdb || uint8(g>>8) != 0xb5 || uint8(bl>>8) != 0x7c {
		t.Errorf("top accent pixel = #%02x%02x%02x, want #dbb57c", uint8(r>>8), uint8(g>>8), uint8(bl>>8))
	}
	r, g, bl, _ = img.At(10, 40).RGBA()
	if uint8(r>>8) != 0x26 || uint8(g>>8) != 0x2c || uint8(bl>>8) != 0x35 {
		t.Errorf("background pixel = #%02x%02x%02x, want #262c35", uint8(r>>8), uint8(g>>8), uint8(bl>>8))
	}
}
