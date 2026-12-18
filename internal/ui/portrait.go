package ui

import (
	"strings"
	"unicode/utf8"

	"golang.org/x/image/font"

	"stalkerl/internal/game"
)

func (r *Renderer) drawPortrait(info game.Appearance, offset int) {
	const cellW, cellH = 10, 16
	center := offset + (bagX+mid)/2
	if pic := info.Picture; pic != nil {
		left := center - pic.Width*cellW/2
		top := 184 - pic.Height*cellH/2
		for i, cell := range pic.Cells {
			if cell.Glyph == 0 {
				continue
			}
			x, y := left+i%pic.Width*cellW, top+i/pic.Width*cellH
			r.fill(x, y, cellW, cellH, ink(cell.Background))
			r.text(x, y+cellH/2, 16, ink(cell.Foreground), string(cell.Glyph))
		}
		return
	}
	if info.Art == "" {
		return
	}
	lines := strings.Split(info.Art, "\n")
	width := 0
	for _, line := range lines {
		width = max(width, utf8.RuneCountInString(line))
	}
	left := center - width*cellW/2
	for i, line := range lines {
		y := 184 + (2*i-len(lines)+1)*cellH/2
		if len(info.Palette) == 0 {
			r.text(left, y, 16, ink(info.Color), line)
			continue
		}
		x := left
		for _, glyph := range line {
			color := info.Color
			if accent, ok := info.Palette[glyph]; ok {
				color = accent
			}
			r.text(x, y, 16, ink(color), string(glyph))
			x += cellW
		}
	}
}

func (r *Renderer) drawDescription(x, y int, description string) int {
	const width = bagValue - bagLeft
	const maxLines = 3
	fits := func(line string) bool { return font.MeasureString(r.faces[16], line).Ceil() <= width }
	var lines []string
	for _, paragraph := range strings.Split(description, "\n") {
		line := ""
		for _, word := range strings.Fields(paragraph) {
			next := strings.TrimSpace(line + " " + word)
			if line != "" && !fits(next) {
				lines = append(lines, line)
				next = word
			}
			line = next
		}
		lines = append(lines, line)
	}
	if len(lines) > maxLines {
		lines = lines[:maxLines]
		lines[maxLines-1] += "…"
	}
	for _, line := range lines {
		if !fits(line) {
			glyphs := []rune(strings.TrimSuffix(line, "…"))
			for len(glyphs) > 0 && !fits(string(glyphs)+"…") {
				glyphs = glyphs[:len(glyphs)-1]
			}
			line = string(glyphs) + "…"
		}
		r.text(x, y, 16, dim, line)
		y += 22
	}
	return len(lines)
}
