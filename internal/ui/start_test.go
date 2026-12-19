package ui

import (
	"bytes"
	"testing"

	"stalkerl/internal/game"
)

func TestStartMenuAndNightVision(t *testing.T) {
	r := New()
	r.DrawStart(0, false, 0, game.Daylight)
	modeMenu := bytes.Clone(r.Pix)
	r.DrawStart(0, false, 0, game.Night)
	if bytes.Equal(modeMenu, r.Pix) {
		t.Fatal("starting lighting did not appear in the menu")
	}
	r.DrawStart(1, true, 2, game.Daylight)
	if bytes.Equal(modeMenu, r.Pix) {
		t.Fatal("faction and mode menus rendered identically")
	}
	sample := []byte{255, 0, 0, 255, 0, 0, 255, 255, 255, 255, 255, 255, 0, 0, 0, 255}
	TintNightVision(sample)
	if sample[1] <= sample[5] || sample[9] != 255 || sample[13] != 0 {
		t.Fatalf("night vision did not preserve luminance ordering: %v", sample)
	}
	for i := 0; i < len(sample); i += 4 {
		if sample[i] > sample[i+1] || sample[i+2] > sample[i+1] || sample[i+3] != 255 {
			t.Fatalf("pixel outside the night vision palette: %v", sample[i:i+4])
		}
	}
}
