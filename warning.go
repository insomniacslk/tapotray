package main

import (
	"bytes"
	"fyne.io/systray"
	"image"
	"image/color"
	"image/png"
)

// warningIcon is the icon shown on the menu row of a device that could not be
// talked to: a yellow triangle with an exclamation mark.
var warningIcon = makeWarningIcon(22)

func makeWarningIcon(size int) []byte {
	img := image.NewRGBA(image.Rect(0, 0, size, size))
	var (
		yellow = color.RGBA{R: 0xf5, G: 0xc2, B: 0x11, A: 0xff}
		dark   = color.RGBA{R: 0x30, G: 0x30, B: 0x30, A: 0xff}
		s      = float64(size)
	)
	for y := range size {
		for x := range size {
			// the triangle widens linearly from the top apex to the bottom
			fy := (float64(y) + 0.5) / s
			half := fy * 0.5 * 0.95
			fx := (float64(x) + 0.5) / s
			if fy < 0.06 || fy > 0.94 || fx < 0.5-half || fx > 0.5+half {
				continue
			}
			c := yellow
			// the exclamation mark: a bar and a dot
			if fx > 0.46 && fx < 0.54 && ((fy > 0.38 && fy < 0.68) || (fy > 0.74 && fy < 0.84)) {
				c = dark
			}
			img.Set(x, y, c)
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil
	}
	return buf.Bytes()
}

// paintWarning shows or hides the warning icon on the device's menu item,
// according to its warn flag, only touching the item when that changes. Must
// be called with the slot lock held, which withItem does.
func (d *DeviceItem) paintWarning(item *systray.MenuItem) {
	if d.slot.warn == d.warn {
		return
	}
	d.slot.warn = d.warn
	if d.warn {
		item.SetIcon(warningIcon)
	} else {
		item.SetIcon([]byte{})
	}
}
