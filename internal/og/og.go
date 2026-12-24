// Package og generates 1200x630 Open Graph PNG social cards in pure Go
// using embedded Roboto Mono fonts, matching the original Astro satori design.
package og

import (
	"bytes"
	_ "embed"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"strings"
	"sync"
	"time"

	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"

	"blog.thein3rovert.dev/internal/config"
)

//go:embed fonts/roboto-mono-regular.ttf
var regularTTF []byte

//go:embed fonts/roboto-mono-700.ttf
var boldTTF []byte

const (
	Width  = 1200
	Height = 630
)

var (
	bgColor     = color.RGBA{R: 0x1d, G: 0x1f, B: 0x21, A: 0xff}
	mutedColor  = color.RGBA{R: 0xc9, G: 0xca, B: 0xcc, A: 0xff}
	whiteColor  = color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}
	accentColor = color.RGBA{R: 0x2b, G: 0xbc, B: 0x89, A: 0xff}

	parseOnce   sync.Once
	regularFont *opentype.Font
	boldFont    *opentype.Font
	parseErr    error
)

func loadFonts() (*opentype.Font, *opentype.Font, error) {
	parseOnce.Do(func() {
		regularFont, parseErr = opentype.Parse(regularTTF)
		if parseErr != nil {
			return
		}
		boldFont, parseErr = opentype.Parse(boldTTF)
	})
	return regularFont, boldFont, parseErr
}

// RenderPNG generates a 1200x630 PNG OG image for a post title and publish date.
func RenderPNG(title string, pubDate time.Time) ([]byte, error) {
	reg, bold, err := loadFonts()
	if err != nil {
		return nil, fmt.Errorf("parse og fonts: %w", err)
	}

	dateFace, err := opentype.NewFace(reg, &opentype.FaceOptions{Size: 24, DPI: 72, Hinting: font.HintingFull})
	if err != nil {
		return nil, err
	}
	defer dateFace.Close()

	titleFace, err := opentype.NewFace(bold, &opentype.FaceOptions{Size: 52, DPI: 72, Hinting: font.HintingFull})
	if err != nil {
		return nil, err
	}
	defer titleFace.Close()

	footerFace, err := opentype.NewFace(bold, &opentype.FaceOptions{Size: 22, DPI: 72, Hinting: font.HintingFull})
	if err != nil {
		return nil, err
	}
	defer footerFace.Close()

	img := image.NewRGBA(image.Rect(0, 0, Width, Height))
	draw.Draw(img, img.Bounds(), &image.Uniform{bgColor}, image.Point{}, draw.Src)

	// Top accent bar & footer divider matching the site's terminal aesthetic.
	draw.Draw(img, image.Rect(0, 0, Width, 6), &image.Uniform{accentColor}, image.Point{}, draw.Src)
	footerY := Height - 110
	draw.Draw(img, image.Rect(0, footerY, Width, footerY+2), &image.Uniform{accentColor}, image.Point{}, draw.Src)

	padX := 64
	maxTextW := Width - padX*2

	// Date line
	dateStr := pubDate.Format("Monday, January 2, 2006")
	lines := wrapText(titleFace, title, maxTextW, 4)

	// Vertically center date + title block above footer.
	lineH := 68
	blockH := 48 + len(lines)*lineH
	startY := (footerY - blockH) / 2
	if startY < 96 {
		startY = 96
	}

	drawString(img, dateFace, mutedColor, padX, startY, dateStr)

	titleY := startY + 72
	for _, line := range lines {
		drawString(img, titleFace, whiteColor, padX, titleY, line)
		titleY += lineH
	}

	// Footer: site title on left, author on right.
	footerTextY := footerY + 64
	drawString(img, footerFace, accentColor, padX, footerTextY, "> "+config.Site.Title)

	authorText := "by " + config.Site.Author
	authorW := font.MeasureString(footerFace, authorText).Ceil()
	drawString(img, footerFace, mutedColor, Width-padX-authorW, footerTextY, authorText)

	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func drawString(dst *image.RGBA, face font.Face, col color.Color, x, y int, text string) {
	d := &font.Drawer{
		Dst:  dst,
		Src:  image.NewUniform(col),
		Face: face,
		Dot:  fixed.P(x, y),
	}
	d.DrawString(text)
}

func wrapText(face font.Face, text string, maxWidth, maxLines int) []string {
	words := strings.Fields(text)
	if len(words) == 0 {
		return nil
	}
	var lines []string
	cur := words[0]
	for _, w := range words[1:] {
		candidate := cur + " " + w
		if font.MeasureString(face, candidate).Ceil() <= maxWidth {
			cur = candidate
		} else {
			lines = append(lines, cur)
			if len(lines) >= maxLines {
				lines[maxLines-1] = truncateLine(face, lines[maxLines-1], maxWidth)
				return lines
			}
			cur = w
		}
	}
	lines = append(lines, cur)
	if len(lines) > maxLines {
		lines = lines[:maxLines]
		lines[maxLines-1] = truncateLine(face, lines[maxLines-1], maxWidth)
	}
	return lines
}

func truncateLine(face font.Face, line string, maxWidth int) string {
	for len(line) > 3 && font.MeasureString(face, line+"...").Ceil() > maxWidth {
		line = line[:len(line)-1]
	}
	return strings.TrimSpace(line) + "..."
}
