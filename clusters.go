package frilldora

import (
	"bytes"
	"encoding/binary"
	"math"
	"slices"
	"sync"
	"unicode"
	"unicode/utf8"

	"github.com/clipperhouse/uax29/v2/graphemes"
)

// clusterCursor walks the grapheme cluster boundaries of text and finds the
// same boundaries as graphemes.FromBytes, but faster on ordinary text.
//
// A plain character is ASCII other than CR, or a character in plainTable.
// A plain character followed by another plain character, by any ASCII or by
// the end of the text is a cluster on its own, so the cursor moves over such
// runs without uax29: runs of ASCII in bulk, other plain characters one by
// one. Everything else goes through uax29 one cluster at a time; its split
// function looks only forward, so it can start at any boundary, and so can
// the cursor: moving pos to a checkpoint is safe.
type clusterCursor struct {
	text  []byte
	pos   int
	count int // clusters before pos
	plain *runeSet

	// With every > 0, skip records a checkpoint after a cluster it walks on
	// its own once every clusters have passed since the last checkpoint.
	// Runs of ASCII move in bulk and get none: walking them again is cheap.
	every    int
	lastMark int
	marks    []checkpoint
}

// checkpoint is a cluster boundary: the number of clusters before it and
// its byte offset.
type checkpoint struct{ clusters, pos int32 }

func newClusterCursor(text []byte) *clusterCursor {
	return &clusterCursor{text: text, plain: plainTable()}
}

// mark records a checkpoint at pos, now that count clusters lie before it,
// if every clusters have passed since the last one.
func (c *clusterCursor) mark(count int) {
	if count-c.lastMark < c.every {
		return
	}
	if c.marks == nil {
		// A cluster takes at least a byte, so this never has to grow.
		c.marks = make([]checkpoint, 0, len(c.text)/c.every+1)
	}
	c.marks = append(c.marks, checkpoint{int32(count), int32(c.pos)})
	c.lastMark = count
}

// skip moves forward by up to n clusters and returns how many it passed.
func (c *clusterCursor) skip(n int) int {
	plain := c.plain
	base, done := c.count, 0
	for done < n && c.pos < len(c.text) {
		rest := c.text[c.pos:]
		want := n - done
		// One byte past the wanted clusters shows what follows the last of them.
		ascii := asciiPrefixLen(rest[:min(len(rest)-1, want)+1]) // rest is not empty; want+1 could overflow
		// The last ASCII byte may combine with a following non-ASCII mark,
		// unless it ends the text.
		bulk := ascii - 1
		if ascii == len(rest) {
			bulk = ascii
		}
		bulk = min(bulk, want)
		if bulk > 0 {
			// CR may pair with LF, so it takes the slow path.
			if i := bytes.IndexByte(rest[:bulk], '\r'); i >= 0 {
				bulk = i
			}
		}
		if bulk > 0 {
			c.pos += bulk
			done += bulk
			continue
		}

		if size := plainLen(plain, rest); size > 0 {
			moved := false
			for done < n {
				next := rest[size:]
				if len(next) == 0 || next[0] < utf8.RuneSelf {
					// Followed by ASCII or the end: back to the bulk ASCII path.
					c.pos += size
					done++
					if c.every > 0 {
						c.mark(base + done)
					}
					moved = true
					break
				}
				nextSize := plainLen(plain, next)
				if nextSize == 0 {
					break
				}
				c.pos += size
				done++
				if c.every > 0 {
					c.mark(base + done)
				}
				moved = true
				rest, size = next, nextSize
			}
			if moved {
				continue
			}
		}

		advance, _, _ := graphemes.SplitFunc(rest, true)
		c.pos += max(advance, 1) // uax29 always advances; the guard rules out a hang
		done++
		if c.every > 0 {
			c.mark(base + done)
		}
	}
	c.count = base + done
	return done
}

// jumpBefore moves the cursor to the last checkpoint at or before cluster
// target, if that checkpoint lies ahead of the cursor. Starting from
// *next, it advances *next past the checkpoints it has considered; targets
// must not decrease between calls.
func (c *clusterCursor) jumpBefore(marks []checkpoint, next *int, target int) {
	for *next < len(marks) && int(marks[*next].clusters) <= target {
		*next++
	}
	if *next > 0 {
		if m := marks[*next-1]; int(m.clusters) > c.count {
			c.pos, c.count = int(m.pos), int(m.clusters)
		}
	}
}

// checkpointEvery picks how many clusters apart the counting pass in Hide
// records checkpoints, or 0 for none. A group of the payload spans about
// visibleLen/payloadLen bytes of text; checkpoints at a sixteenth of that
// let the placing pass skip most of each span. When spans are short, the
// placing pass is short anyway, and int32 offsets bound the text length.
func checkpointEvery(visibleLen, payloadLen int) int {
	span := visibleLen / max(1, payloadLen)
	if span < 32 || visibleLen > math.MaxInt32 {
		return 0
	}
	return max(16, span/16)
}

// plainLen returns the length in bytes of the plain character at the start
// of the non-empty b, or 0 when that character is not plain. Plain non-ASCII
// characters lie in the BMP, so it decodes only valid two- and three-byte
// UTF-8 itself; overlong forms are rejected, and surrogates are never in
// the table.
func plainLen(plain *runeSet, b []byte) int {
	switch c := b[0]; {
	case c < utf8.RuneSelf:
		if c == '\r' {
			return 0
		}
		return 1
	case c >= 0xC2 && c <= 0xDF:
		if len(b) >= 2 && b[1]&0xC0 == 0x80 && plain.contains(rune(c&0x1F)<<6|rune(b[1]&0x3F)) {
			return 2
		}
	case c >= 0xE0 && c <= 0xEF:
		if len(b) >= 3 && b[1]&0xC0 == 0x80 && b[2]&0xC0 == 0x80 && (c != 0xE0 || b[1] >= 0xA0) &&
			plain.contains(rune(c&0x0F)<<12|rune(b[1]&0x3F)<<6|rune(b[2]&0x3F)) {
			return 3
		}
	}
	return 0
}

// asciiPrefixLen returns the length of the ASCII prefix of b, checking eight
// bytes at a time.
func asciiPrefixLen(b []byte) int {
	i := 0
	for ; i+8 <= len(b); i += 8 {
		if binary.LittleEndian.Uint64(b[i:])&0x8080808080808080 != 0 {
			break
		}
	}
	for i < len(b) && b[i] < utf8.RuneSelf {
		i++
	}
	return i
}

// plainBlocks lists BMP blocks whose letters, digits, punctuation and spaces
// segment like an ASCII letter: they never combine with their neighbours.
// Blocks with conjoining Hangul jamo, Indic conjuncts, Thai and Lao vowels
// that join the preceding letter, or halfwidth sound marks stay out.
var plainBlocks = [][2]rune{
	{0x00A0, 0x02FF}, // Latin-1 Supplement, Latin Extended-A and -B, IPA, modifier letters
	{0x0370, 0x058F}, // Greek, Cyrillic, Cyrillic Supplement, Armenian
	{0x0590, 0x06FF}, // Hebrew, Arabic
	{0x1E00, 0x1FFF}, // Latin Extended Additional, Greek Extended
	{0x2000, 0x206F}, // General Punctuation
	{0x3000, 0x30FF}, // CJK Symbols and Punctuation, Hiragana, Katakana
	{0x3400, 0x4DBF}, // CJK Unified Ideographs Extension A
	{0x4E00, 0x9FFF}, // CJK Unified Ideographs
	{0xFF01, 0xFF9D}, // Fullwidth forms, halfwidth Katakana
}

// notPlain lists punctuation in plainBlocks that is an emoji pictograph and
// can start an emoji ZWJ sequence.
var notPlain = []rune{0x203C, 0x2049, 0x3030, 0x303D}

// plainTable marks the plain non-ASCII characters: letters, digits,
// punctuation and spaces in plainBlocks, except notPlain. Marks, symbols
// and format characters are never plain. TestPlainCharacters checks every
// plain character against uax29. The table is built on first use.
var plainTable = sync.OnceValue(func() *runeSet {
	categories := new(runeSet)
	for _, table := range []*unicode.RangeTable{unicode.L, unicode.N, unicode.P, unicode.Zs} {
		categories.setRanges(table, true)
	}
	t := new(runeSet)
	for _, block := range plainBlocks {
		for r := block[0]; r <= block[1]; r++ {
			if categories.contains(r) && !slices.Contains(notPlain, r) {
				t[r>>6] |= 1 << (r & 63)
			}
		}
	}
	return t
})
