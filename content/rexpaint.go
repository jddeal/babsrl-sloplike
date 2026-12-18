package content

import (
	"bytes"
	"compress/gzip"
	"encoding/binary"
	"fmt"
	"io"

	"golang.org/x/text/encoding/charmap"
)

type Cell struct {
	Glyph                  rune
	Foreground, Background uint32
}

type Picture struct {
	Width, Height int
	// Layers have already been composited. A zero glyph marks an empty cell.
	Cells []Cell
}

// ReadXP decodes standard CP437 REXPaint artwork into row-major cells.
func ReadXP(data []byte) (*Picture, error) {
	z, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	defer z.Close()
	read := func(buf []byte) error {
		_, err := io.ReadFull(z, buf)
		return err
	}
	var header [8]byte
	if err := read(header[:]); err != nil {
		return nil, err
	}
	version := int32(binary.LittleEndian.Uint32(header[:4]))
	count := int(binary.LittleEndian.Uint32(header[4:]))
	if version != -1 || count < 1 || count > 9 {
		return nil, fmt.Errorf("unsupported REXPaint version or layer count")
	}
	var pic Picture
	var raw [10]byte
	for layer := 0; layer < count; layer++ {
		if err := read(header[:]); err != nil {
			return nil, err
		}
		w, h := int(binary.LittleEndian.Uint32(header[:4])), int(binary.LittleEndian.Uint32(header[4:]))
		if w < 1 || w > 256 || h < 1 || h > 256 {
			return nil, fmt.Errorf("invalid REXPaint dimensions %dx%d", w, h)
		}
		if layer == 0 {
			pic = Picture{Width: w, Height: h, Cells: make([]Cell, w*h)}
		}
		if w != pic.Width || h != pic.Height {
			return nil, fmt.Errorf("REXPaint layers differ in size")
		}
		for x := 0; x < w; x++ {
			for y := 0; y < h; y++ {
				if err := read(raw[:]); err != nil {
					return nil, err
				}
				background := rgb(raw[7:])
				if background == 0xff00ff {
					continue
				}
				index := binary.LittleEndian.Uint32(raw[:4])
				if index > 255 {
					return nil, fmt.Errorf("glyph %d requires a custom REXPaint font", index)
				}
				pic.Cells[y*w+x] = Cell{decodeCP437(byte(index)), rgb(raw[4:7]), background}
			}
		}
	}
	if n, err := z.Read(raw[:1]); n != 0 || err != io.EOF {
		return nil, fmt.Errorf("invalid data after REXPaint layers")
	}
	return &pic, nil
}

func rgb(b []byte) uint32 { return uint32(b[0])<<16 | uint32(b[1])<<8 | uint32(b[2]) }

func decodeCP437(index byte) rune {
	if index < 32 {
		return []rune(" ☺☻♥♦♣♠•◘○◙♂♀♪♫☼►◄↕‼¶§▬↨↑↓→←∟↔▲▼")[index]
	}
	if index == 127 {
		return '⌂'
	}
	return charmap.CodePage437.DecodeByte(index)
}
