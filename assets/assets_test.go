package assets

import (
	"bytes"
	"encoding/binary"
	"image/png"
	"testing"
)

func TestImagesAreUsable(t *testing.T) {
	cases := []struct {
		name string
		data []byte
		size int
	}{
		{"icon.png", Icon, 512},
		{"logo.png", Logo, 64},
		{"tray.png", Tray, 32},
	}
	for _, c := range cases {
		cfg, err := png.DecodeConfig(bytes.NewReader(c.data))
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		if cfg.Width != c.size || cfg.Height != c.size {
			t.Errorf("%s is %dx%d, want %d×%d", c.name, cfg.Width, cfg.Height, c.size, c.size)
		}
	}
	// The icon has to carry every size the shell asks for: one bitmap per
	// size is what keeps the wordmark out of the 16px entry.
	if got := binary.LittleEndian.Uint16(ICO[4:]); got != 7 {
		t.Errorf("icon.ico holds %d images, want 7", got)
	}
	if binary.LittleEndian.Uint16(ICO[2:]) != 1 {
		t.Error("icon.ico is not an icon file")
	}
	for i := 0; i < 7; i++ {
		e := ICO[6+16*i:]
		want := []int{16, 24, 32, 48, 64, 128, 256}[i]
		got := int(e[0])
		if got == 0 {
			got = 256
		}
		if got != want {
			t.Errorf("icon.ico entry %d is %dpx, want %dpx", i, got, want)
		}
	}
}
