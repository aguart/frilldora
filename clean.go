package frilldora

import (
	"strings"
	"sync"
	"unicode"
	"unicode/utf8"
)

// Clean removes invisible characters from s, a Frilldora payload included:
// control and format characters, unassigned and private-use code points, and
// characters that usually render as blank or not at all. Tabs and line breaks
// (\t, \n, \r) stay, so the text keeps its layout. Zero-width joiners and
// variation selectors go too, which can change how joined emoji render.
// Invalid UTF-8 bytes become U+FFFD. When nothing has to go, Clean returns s
// itself without copying it.
func Clean(s string) string {
	keep := keepTable()
	var b strings.Builder
	changed := false
	kept := 0 // s[kept:i] is kept but not yet copied to b
	for i := 0; i < len(s); {
		for i < len(s) && s[i] < utf8.RuneSelf && asciiKeep[s[i]] {
			i++
		}
		if i == len(s) {
			break
		}
		n, replace := 1, false
		if c := s[i]; c >= utf8.RuneSelf {
			var r rune
			if c >= 0xC2 && c <= 0xDF && i+1 < len(s) && s[i+1]&0xC0 == 0x80 {
				// Two-byte characters (Latin, Greek, Cyrillic, Hebrew, Arabic and more) are common
				// enough to decode here.
				r, n = rune(c&0x1F)<<6|rune(s[i+1]&0x3F), 2
			} else {
				r, n = utf8.DecodeRuneInString(s[i:])
			}
			if r == utf8.RuneError && n == 1 {
				replace = true
			} else if r < keepLimit && keep.contains(r) || r >= keepLimit && keepsRune(keep, r) {
				i += n
				continue
			}
		}
		if !changed {
			b.Grow(len(s))
			changed = true
		}
		b.WriteString(s[kept:i])
		if replace {
			b.WriteRune(utf8.RuneError)
		}
		i += n
		kept = i
	}
	if !changed {
		return s
	}
	b.WriteString(s[kept:])
	return b.String()
}

// asciiKeep marks the ASCII characters that Clean keeps: printable ones,
// tabs and line breaks.
var asciiKeep = func() (t [utf8.RuneSelf]bool) {
	for c := ' '; c <= '~'; c++ {
		t[c] = true
	}
	t['\t'], t['\n'], t['\r'] = true, true, true
	return t
}()

// keepLimit bounds the precomputed table. It covers the Basic and the
// Supplementary Multilingual Planes, which hold almost all text and emoji.
const keepLimit = 0x20000

// runeSet is a bitmap of the code points below keepLimit.
type runeSet [keepLimit / 64]uint64

// keepTable marks the non-ASCII code points below keepLimit that Clean
// keeps: graphic characters outside invisibleRanges. It is built from the
// Unicode tables on first use, which takes well under a millisecond.
var keepTable = sync.OnceValue(func() *runeSet {
	t := new(runeSet)
	for _, table := range unicode.GraphicRanges {
		t.setRanges(table, true)
	}
	t.setRanges(invisibleRanges, false)
	return t
})

func (t *runeSet) setRanges(table *unicode.RangeTable, value bool) {
	set := func(r rune) {
		if value {
			t[r>>6] |= 1 << (r & 63)
		} else {
			t[r>>6] &^= 1 << (r & 63)
		}
	}
	for _, rg := range table.R16 {
		for r := rune(rg.Lo); r <= rune(rg.Hi); r += rune(rg.Stride) {
			set(r)
		}
	}
	for _, rg := range table.R32 {
		for r := rune(rg.Lo); r <= rune(rg.Hi) && r < keepLimit; r += rune(rg.Stride) {
			set(r)
		}
	}
}

// contains reports whether r is in the set; r must be below keepLimit.
func (t *runeSet) contains(r rune) bool {
	return t[r>>6]&(1<<(r&63)) != 0
}

// keepsRune reports whether Clean keeps the non-ASCII rune r, given keep = keepTable().
func keepsRune(keep *runeSet, r rune) bool {
	if r < keepLimit {
		return keep.contains(r)
	}
	// Plane 14 holds only tags and variation selectors, planes 15-16 only
	// private use: Clean drops them all. TestCleanKeepTable checks this.
	if r >= 0xE0000 {
		return false
	}
	return unicode.IsGraphic(r) && !unicode.Is(invisibleRanges, r)
}

// invisibleRanges lists characters that pass unicode.IsGraphic yet usually
// render as blank or not at all: non-ASCII spaces, zero-width characters and
// joiners, fillers, variation selectors and tag characters. It also covers
// the C0/C1 controls next to them, which Clean drops anyway.
var invisibleRanges = &unicode.RangeTable{
	R16: []unicode.Range16{
		{Lo: 11, Hi: 13, Stride: 1},
		{Lo: 127, Hi: 160, Stride: 33},
		{Lo: 173, Hi: 847, Stride: 674},
		{Lo: 1564, Hi: 4447, Stride: 2883},
		{Lo: 4448, Hi: 6068, Stride: 1620},
		{Lo: 6069, Hi: 6155, Stride: 86},
		{Lo: 6156, Hi: 6158, Stride: 1},
		{Lo: 7355, Hi: 7356, Stride: 1},
		{Lo: 8192, Hi: 8207, Stride: 1},
		{Lo: 8234, Hi: 8239, Stride: 1},
		{Lo: 8287, Hi: 8303, Stride: 1},
		{Lo: 10240, Hi: 12288, Stride: 2048},
		{Lo: 12644, Hi: 65024, Stride: 52380},
		{Lo: 65025, Hi: 65039, Stride: 1},
		{Lo: 65279, Hi: 65440, Stride: 161},
		{Lo: 65520, Hi: 65528, Stride: 1},
		{Lo: 65532, Hi: 65532, Stride: 1},
	},
	R32: []unicode.Range32{
		{Lo: 78844, Hi: 119155, Stride: 40311},
		{Lo: 119156, Hi: 119162, Stride: 1},
		{Lo: 917504, Hi: 917631, Stride: 1},
		{Lo: 917760, Hi: 917999, Stride: 1},
	},
	LatinOffset: 2,
}
