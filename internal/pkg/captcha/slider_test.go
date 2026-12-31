package captcha

import (
	"bytes"
	"encoding/base64"
	"image/png"
	"strings"
	"testing"
)

func TestGenerateSliderImages(t *testing.T) {
	res, err := GenerateSliderImages()
	if err != nil {
		t.Fatalf("GenerateSliderImages failed: %v", err)
	}
	if res.Width != SliderWidth || res.Height != SliderHeight || res.PuzzleSize != PuzzleSize {
		t.Fatalf("unexpected dimensions: %+v", res)
	}
	if res.X < SliderMinX || res.X > SliderMaxX {
		t.Fatalf("x out of range: %d", res.X)
	}
	if res.Y < SliderMinY || res.Y > SliderMaxY {
		t.Fatalf("y out of range: %d", res.Y)
	}

	const prefix = "data:image/png;base64,"
	if !strings.HasPrefix(res.BackgroundImage, prefix) || !strings.HasPrefix(res.PuzzleImage, prefix) {
		t.Fatalf("expected data URI png prefix")
	}

	bgBytes, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(res.BackgroundImage, prefix))
	if err != nil {
		t.Fatalf("decode background base64: %v", err)
	}
	bgImg, err := png.Decode(bytes.NewReader(bgBytes))
	if err != nil {
		t.Fatalf("decode background png: %v", err)
	}
	if bgImg.Bounds().Dx() != SliderWidth || bgImg.Bounds().Dy() != SliderHeight {
		t.Fatalf("unexpected background png size: %v", bgImg.Bounds())
	}

	pzBytes, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(res.PuzzleImage, prefix))
	if err != nil {
		t.Fatalf("decode puzzle base64: %v", err)
	}
	pzImg, err := png.Decode(bytes.NewReader(pzBytes))
	if err != nil {
		t.Fatalf("decode puzzle png: %v", err)
	}
	if pzImg.Bounds().Dx() != PuzzleSize || pzImg.Bounds().Dy() != PuzzleSize {
		t.Fatalf("unexpected puzzle png size: %v", pzImg.Bounds())
	}
}
