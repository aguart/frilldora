package frilldora

import (
	"bytes"
	"math"
	"slices"
	"strings"
	"testing"
	"unicode"
	"unicode/utf8"

	"github.com/clipperhouse/uax29/v2/graphemes"
	"github.com/stretchr/testify/require"
)

// TestSelectorCoding checks the hand-written UTF-8 coding of selectors in
// appendSelectors and readGroup against package utf8 for all 256 bytes.
func TestSelectorCoding(t *testing.T) {
	for i := range 256 {
		b := byte(i)
		want := utf8.AppendRune(nil, toVariationSelector(b))
		got := appendSelectors(nil, []byte{b})
		require.Equal(t, want, got, "byte %d", b)

		decoded, rest, err := readGroup(nil, append(got, payloadMarker+"x"...))
		require.NoError(t, err, "byte %d", b)
		require.Equal(t, []byte{b}, decoded)
		require.Equal(t, "x", string(rest))
	}
	for _, r := range []rune{0xFDFF, 0xFE10, 0xE00FF, 0xE01F0, 0xE01FF, 'a'} {
		_, _, err := readGroup(nil, append(utf8.AppendRune(nil, r), payloadMarker...))
		require.ErrorIs(t, err, ErrInvalidPayload, "U+%04X", r)
	}
	for _, b := range [][]byte{nil, {0xEF, 0xB8}, {0xF3, 0xA0, 0x84}, {0xEF, 0xB8, 0xC0}, {0xF3, 0xA0, 0x84, 0x00}} {
		_, _, err := readGroup(nil, append(b, payloadMarker...))
		require.ErrorIs(t, err, ErrInvalidPayload, "% x", b)
	}
}

// TestCleanKeepTable compares the tables behind Clean with the plain
// definition for every code point.
func TestCleanKeepTable(t *testing.T) {
	keep := keepTable()
	for r := rune(0); r <= unicode.MaxRune; r++ {
		want := r == '\t' || r == '\n' || r == '\r' ||
			(unicode.IsGraphic(r) && !unicode.Is(invisibleRanges, r))
		var got bool
		if r < utf8.RuneSelf {
			got = asciiKeep[r]
		} else {
			got = keepsRune(keep, r)
		}
		if got != want {
			t.Fatalf("U+%04X: Clean keeps it: %v, want %v", r, got, want)
		}
	}
}

func TestFrameBytes(t *testing.T) {
	require.Equal(t, payloadMarker, string([]byte{markerByte0, markerByte1}))
	require.Equal(t, payloadStartCode, string([]byte{codeByte0, codeByte1, startCodeByte2}))
	require.Equal(t, payloadEndCode, string([]byte{codeByte0, codeByte1, endCodeByte2}))
}

// TestPlainCharacters checks every character in plainTable: in each context
// below, uax29 must segment it exactly like the ASCII letter "a". The
// contexts cover each grapheme rule: CR, LF and controls, extending and
// spacing marks, prepended characters, Hangul jamo, regional indicators,
// emoji ZWJ sequences and Indic conjuncts.
func TestPlainCharacters(t *testing.T) {
	contexts := []string{
		"", "a", "\r", "\n", "\x01", "\U00000301", "\U0000200D", "\U00000903", "\U00000600",
		"\U00001100", "\U00001161", "\U000011A8", "\U0000AC00", "\U0000AC01",
		"\U0001F1E6", "\U0001F600", "\U00000915", "\U0000094D", "\U00000E33", "\U0000FF9E",
		"\U00000915\U0000094D", "\U0001F600\U0000200D", "\U0000200D\U0001F600",
		"\U0000094D\U00000915", "\U0001F1E6\U0001F1E7",
	}
	plain := plainTable()
	count := 0
	for r := rune(utf8.RuneSelf); r < 0x10000; r++ {
		if !plain.contains(r) {
			continue
		}
		count++
		for _, context := range contexts {
			checkSegmentsLikeA(t, context, string(r), "")
			checkSegmentsLikeA(t, "", string(r), context)
		}
	}
	require.Greater(t, count, 25000) // guards against an empty table
}

func checkSegmentsLikeA(t *testing.T, prefix, c, suffix string) {
	t.Helper()
	got := clusterEnds([]byte(prefix + c + suffix))
	want := clusterEnds([]byte(prefix + "a" + suffix))
	for i, end := range got {
		if end > len(prefix) {
			got[i] = end - len(c) + 1
		}
	}
	if !slices.Equal(got, want) {
		t.Fatalf("U+%04X segments unlike \"a\" in %+q: %v, want %v", []rune(c)[0], prefix+c+suffix, got, want)
	}
}

func clusterEnds(text []byte) []int {
	var ends []int
	for it := graphemes.FromBytes(text); it.Next(); {
		ends = append(ends, it.End())
	}
	return ends
}

func checkClusterCursor(t *testing.T, text []byte, step int) {
	t.Helper()
	want := clusterEnds(text)
	require.Equal(t, len(want), newClusterCursor(text).skip(len(text)+1))

	c := newClusterCursor(text)
	passed := 0
	for {
		moved := c.skip(step)
		if moved == 0 {
			break
		}
		passed += moved
		require.Equal(t, want[passed-1], c.pos, "after %d clusters, step %d", passed, step)
	}
	require.Equal(t, len(want), passed)
}

var clusterSamples = []string{
	"",
	"a",
	"plain ASCII text, nothing else.",
	"a\r\nb\r\r\n\n\r",
	"\r",
	"abc\r",
	"e\U00000301 and a\U00000301\U00000302",
	"x\U0000200D\U0000200Dy",
	"\r\U00000301",
	"👩\U0000200D💻 👨\U0000200D👩\U0000200D👧",
	"🇦🇧🇨 flags",
	"क्षत्रिय",
	"Привет, мир!",
	"\xff\xfeab\xc3",
	"\U0000034F\U00002063\U0000FE00",
	"Ёлка и\U00000306 ёжик, Ё\U00000301!",
	"日本語のテキスト、です。ｶﾞ",
	"שָׁלוֹם مرحبا ‼\U0000200D❤",
	"ก\U00000E33 ว่า",
	"x\U00000600y",
	"\xe0\x90\x90\xd0\x90\xc1\x81\xd0\xe4\xb8\xe4\xb8\xad\xed\xa0\x80a",
	strings.Repeat("abcdefgh", 9) + "e\U00000301" + strings.Repeat("z", 17),
}

func TestClusterCursor(t *testing.T) {
	for _, s := range clusterSamples {
		for step := 1; step <= 9; step++ {
			checkClusterCursor(t, []byte(s), step)
		}
	}
}

// checkHideCheckpoints requires that checkpoints change nothing in the output.
func checkHideCheckpoints(t *testing.T, visible, payload []byte, every int) {
	t.Helper()
	want := hideFramed(visible, payload, 0)
	got := hideFramed(visible, payload, every)
	if !bytes.Equal(want, got) {
		t.Fatalf("every %d, %d payload bytes, visible %+q: output differs from the one without checkpoints",
			every, len(payload), visible)
	}
}

func TestHideCheckpoints(t *testing.T) {
	texts := append([]string{
		string(benchRussian(4 << 10)), string(benchMixed(4 << 10)), string(benchASCII(4 << 10)),
	}, clusterSamples...)
	for _, text := range texts {
		for _, size := range []int{0, 1, 3, 17, 100, 1000} {
			for _, every := range []int{1, 2, 3, 7, 16, 64} {
				checkHideCheckpoints(t, []byte(text), benchSecret(size), every)
			}
		}
	}

	// Checkpoints come from clusters walked one by one, never from ASCII runs.
	russian := newClusterCursor(benchRussian(4 << 10))
	russian.every = 16
	russian.skip(math.MaxInt)
	require.NotEmpty(t, russian.marks)
	ascii := newClusterCursor(benchASCII(4 << 10))
	ascii.every = 16
	ascii.skip(math.MaxInt)
	require.Empty(t, ascii.marks)

	require.Zero(t, checkpointEvery(64<<10, 16<<10))
	require.Equal(t, 16, checkpointEvery(64<<10, 1<<10))
	require.Equal(t, 1<<10, checkpointEvery(1<<20, 64))
}

func FuzzHideCheckpoints(f *testing.F) {
	for _, s := range clusterSamples {
		f.Add([]byte(s), uint16(5), uint8(3))
	}
	f.Fuzz(func(t *testing.T, visible []byte, payloadLen uint16, every uint8) {
		checkHideCheckpoints(t, visible, benchSecret(int(payloadLen%2048)), int(every%32)+1)
	})
}

func FuzzClusterCursor(f *testing.F) {
	for _, s := range clusterSamples {
		f.Add([]byte(s), uint8(1))
	}
	f.Fuzz(func(t *testing.T, text []byte, step uint8) {
		checkClusterCursor(t, text, int(step%16)+1)
	})
}
