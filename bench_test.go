package frilldora

import (
	"strings"
	"testing"
)

// benchCases cover a short message, larger texts in ASCII and in mixed
// scripts with emoji and combining marks, a secret longer than its cover
// text, and a large text with an equally large secret.
var benchCases = []struct {
	name            string
	visible, secret []byte
}{
	{"ascii-1KiB/secret-64B", benchASCII(1 << 10), benchSecret(64)},
	{"ascii-64KiB/secret-1KiB", benchASCII(64 << 10), benchSecret(1 << 10)},
	{"mixed-64KiB/secret-1KiB", benchMixed(64 << 10), benchSecret(1 << 10)},
	{"russian-64KiB/secret-1KiB", benchRussian(64 << 10), benchSecret(1 << 10)},
	{"ascii-1KiB/secret-16KiB", benchASCII(1 << 10), benchSecret(16 << 10)},
	{"ascii-1MiB/secret-1MiB", benchASCII(1 << 20), benchSecret(1 << 20)},
}

func benchText(unit string, size int) []byte {
	return []byte(strings.Repeat(unit, max(1, size/len(unit))))
}

func benchASCII(size int) []byte {
	return benchText("The quick brown fox jumps over the lazy dog. ", size)
}

func benchMixed(size int) []byte {
	return benchText("Привет, мир! 👩\U0000200D💻 cafe\U00000301 世界. ", size)
}

func benchRussian(size int) []byte {
	return benchText("Съешь же ещё этих мягких французских булок, да выпей чаю. ", size)
}

// benchSecret spreads its bytes over both variation selector blocks.
func benchSecret(size int) []byte {
	b := make([]byte, size)
	for i := range b {
		b[i] = byte(i*31 + 7)
	}
	return b
}

func BenchmarkHide(b *testing.B) {
	for _, bc := range benchCases {
		b.Run(bc.name, func(b *testing.B) {
			b.SetBytes(int64(len(bc.visible) + len(bc.secret)))
			b.ReportAllocs()
			for b.Loop() {
				if _, err := Hide(bc.visible, bc.secret); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

func BenchmarkReveal(b *testing.B) {
	for _, bc := range benchCases {
		encoded, err := Hide(bc.visible, bc.secret)
		if err != nil {
			b.Fatal(err)
		}
		b.Run(bc.name, func(b *testing.B) {
			b.SetBytes(int64(len(encoded)))
			b.ReportAllocs()
			for b.Loop() {
				if _, err := Reveal(encoded); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

func BenchmarkClean(b *testing.B) {
	for _, bc := range benchCases {
		encoded, err := Hide(bc.visible, bc.secret)
		if err != nil {
			b.Fatal(err)
		}
		s := string(encoded)
		b.Run(bc.name, func(b *testing.B) {
			b.SetBytes(int64(len(s)))
			b.ReportAllocs()
			for b.Loop() {
				_ = Clean(s)
			}
		})
	}
}
