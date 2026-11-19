package main

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/color"
	"image/png"
	"os"
	"strings"
	"testing"
)

func TestImageMethods(t *testing.T) {
	var img Image

	m, ok := any(img).(image.Image)
	if !ok {
		m, ok = any(&img).(image.Image)
	}

	if !ok {
		t.Fatal("Image does not implement image.Image: add the methods ColorModel, Bounds and At")
	}

	if m.ColorModel() != color.RGBAModel {
		t.Error("ColorModel() does not return color.RGBAModel")
	}
}

func TestMainShowsImage(t *testing.T) {
	out, panicked := runMain(t)
	if panicked != nil {
		t.Fatalf("main panicked: %v", panicked)
	}

	var encoded string

	for line := range strings.Lines(out) {
		if data, ok := strings.CutPrefix(line, "IMAGE:"); ok {
			encoded = strings.TrimSpace(data)
		}
	}

	if encoded == "" {
		t.Fatal("main showed no picture: call pic.ShowImage with your Image")
	}

	data, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		t.Fatalf("decoding the picture main showed: %v", err)
	}

	m, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("decoding the picture main showed: %v", err)
	}

	b := m.Bounds()
	if b.Empty() {
		t.Fatalf("the picture main showed is %dx%d pixels: make Bounds return a rectangle like image.Rect(0, 0, w, h)", b.Dx(), b.Dy())
	}

	first := m.At(b.Min.X, b.Min.Y)
	r0, g0, b0, a0 := first.RGBA()

	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if r, g, bl, a := m.At(x, y).RGBA(); r != r0 || g != g0 || bl != b0 || a != a0 {
				return
			}
		}
	}

	t.Errorf("every pixel of the %dx%d picture main showed is %v: compute the color in At from x and y, as Pic did", b.Dx(), b.Dy(), first)
}

// runMain runs main with standard output going to a file and returns what
// main printed, or the value it panicked with.
func runMain(t *testing.T) (out string, panicked any) {
	t.Helper()

	f, err := os.CreateTemp(t.TempDir(), "stdout")
	if err != nil {
		t.Fatal(err)
	}

	stdout := os.Stdout
	os.Stdout = f

	func() {
		defer func() {
			os.Stdout = stdout
			panicked = recover()
		}()

		main()
	}()

	if err := f.Close(); err != nil {
		t.Fatal(err)
	}

	data, err := os.ReadFile(f.Name())
	if err != nil {
		t.Fatal(err)
	}

	return string(data), panicked
}
