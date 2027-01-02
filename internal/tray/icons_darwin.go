//go:build darwin

package tray

import (
	"bytes"
	"embed"
	"image"
	"image/color"
	"image/png"
	"strings"
	"sync"
)

//go:embed icons/*-32.png
var menuIcons embed.FS

var templateIcons = sync.OnceValue(func() map[string][]byte {
	icons := make(map[string][]byte)
	entries, err := menuIcons.ReadDir("icons")
	if err != nil {
		return icons
	}
	for _, entry := range entries {
		raw, err := menuIcons.ReadFile("icons/" + entry.Name())
		if err == nil {
			icons[strings.TrimSuffix(entry.Name(), "-32.png")] = templateIcon(raw)
		}
	}
	return icons
})

func iconFor(name string) []byte {
	icons := templateIcons()
	if icon := icons[name]; len(icon) > 0 {
		return icon
	}
	return icons["grove-attention"]
}

func templateIcon(data []byte) []byte {
	source, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		return nil
	}
	bounds := source.Bounds()
	mask := image.NewNRGBA(bounds)
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			c := color.NRGBAModel.Convert(source.At(x, y)).(color.NRGBA)
			light := min(c.R, c.G, c.B)
			if light <= 190 {
				continue
			}
			alpha := uint8((uint32(light-190) * uint32(c.A)) / 65)
			mask.SetNRGBA(x, y, color.NRGBA{A: alpha})
		}
	}
	var output bytes.Buffer
	if err := png.Encode(&output, mask); err != nil {
		return nil
	}
	return output.Bytes()
}

func TemplateIcon(name string) []byte { return iconFor(name) }
