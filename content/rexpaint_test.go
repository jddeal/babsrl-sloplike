package content

import (
	"bytes"
	"compress/gzip"
	"encoding/binary"
	"testing"
)

func TestReadXP(t *testing.T) {
	var b bytes.Buffer
	z := gzip.NewWriter(&b)
	write := func(value any) {
		t.Helper()
		if err := binary.Write(z, binary.LittleEndian, value); err != nil {
			t.Fatal(err)
		}
	}
	cell := func(glyph uint32, pixels [6]byte) { write(glyph); write(pixels) }
	write([2]int32{-1, 2})
	write([2]int32{2, 2})
	red := [6]byte{255, 0, 0, 0, 0, 0}
	cell('A', red)
	cell('C', red)
	cell('B', red)
	cell('D', red)
	write([2]int32{2, 2})
	transparent := [6]byte{0, 0, 0, 255, 0, 255}
	cell(' ', transparent)
	cell(' ', transparent)
	cell(26, [6]byte{0, 255, 0, 0, 0, 255})
	cell(' ', transparent)
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	pic, err := ReadXP(b.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	if pic.Width != 2 || pic.Height != 2 || len(pic.Cells) != 4 ||
		pic.Cells[0].Glyph != 'A' || pic.Cells[1] != (Cell{'→', 0x00ff00, 0x0000ff}) ||
		pic.Cells[2].Glyph != 'C' || pic.Cells[3].Glyph != 'D' {
		t.Fatalf("wrong composited picture %#v", pic)
	}
	if _, err := ReadXP(b.Bytes()[:b.Len()-3]); err == nil {
		t.Fatal("accepted truncated REXPaint data")
	}
}
