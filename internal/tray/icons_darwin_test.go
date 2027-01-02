//go:build darwin

package tray

import (
	"bytes"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestMenuBarTemplateIconsHaveDistinctMasks(t *testing.T) {
	masks := make(map[string]string)
	for _, name := range menuIconNames {
		icon, err := png.Decode(bytes.NewReader(iconFor(name)))
		if err != nil {
			t.Fatal(err)
		}
		var alpha []byte
		bounds := icon.Bounds()
		for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
			for x := bounds.Min.X; x < bounds.Max.X; x++ {
				_, _, _, a := icon.At(x, y).RGBA()
				alpha = append(alpha, byte(a>>8))
			}
		}
		if bytes.Count(alpha, []byte{0}) == len(alpha) {
			t.Fatalf("%s has empty mask", name)
		}
		for previous, mask := range masks {
			if mask == string(alpha) {
				t.Fatalf("%s and %s have the same template mask", previous, name)
			}
		}
		masks[name] = string(alpha)
	}
}

var menuIconNames = []string{"grove-idle", "grove-syncing", "grove-paused", "grove-uploading", "grove-downloading", "grove-attention", "grove-stopped"}

func TestMacMenuRendering(t *testing.T) {
	if os.Getenv("GROVE_TEST_MAC_RENDER") != "1" {
		t.Skip("requires AppKit and a graphical session")
	}
	dir := t.TempDir()
	args := []string{"swift", "testdata/render_menu.swift"}
	for _, name := range menuIconNames {
		path := filepath.Join(dir, name+".png")
		if err := os.WriteFile(path, TemplateIcon(name), 0600); err != nil {
			t.Fatal(err)
		}
		args = append(args, path)
	}
	output, err := exec.CommandContext(t.Context(), "/usr/bin/xcrun", args...).CombinedOutput()
	if err != nil {
		t.Fatalf("AppKit: %v %s", err, output)
	}
	t.Log(string(output))
}
