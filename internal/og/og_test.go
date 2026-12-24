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
	cfg, err := png.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("png.DecodeConfig: %v", err)
	}
	if cfg.Width != og.Width || cfg.Height != og.Height {
		t.Errorf("got %dx%d, want %dx%d", cfg.Width, cfg.Height, og.Width, og.Height)
	}
}
