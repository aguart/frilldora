package frilldora

import (
	"bytes"
	"slices"
	"testing"
	"unicode/utf8"

	"github.com/aguart/frilldora/compress/lzw"
	"github.com/aguart/frilldora/crypto/chacha20"
	"github.com/stretchr/testify/require"
)

func TestWork(t *testing.T) {
	cases := []struct {
		desc      string
		visible   []byte
		invisible []byte
		encOpt    Option
		decOpt    Option
		compOpt   Option
		decompOpt Option
	}{
		{
			desc:      "ok",
			visible:   []byte("visible"),
			invisible: []byte("invisible"),
			encOpt:    func(in []byte) ([]byte, error) { return in, nil },
			decOpt:    func(in []byte) ([]byte, error) { return in, nil },
			compOpt:   func(in []byte) ([]byte, error) { return in, nil },
			decompOpt: func(in []byte) ([]byte, error) { return in, nil },
		},
		{
			desc:      "ok empty invisible",
			visible:   []byte("visible 02"),
			invisible: []byte(""),
			encOpt:    func(in []byte) ([]byte, error) { return in, nil },
			decOpt:    func(in []byte) ([]byte, error) { return in, nil },
			compOpt:   func(in []byte) ([]byte, error) { return in, nil },
			decompOpt: func(in []byte) ([]byte, error) { return in, nil },
		},
		{
			desc:      "ok empty visible",
			visible:   []byte(""),
			invisible: []byte("0"),
			encOpt:    func(in []byte) ([]byte, error) { return in, nil },
			decOpt:    func(in []byte) ([]byte, error) { return in, nil },
			compOpt:   func(in []byte) ([]byte, error) { return in, nil },
			decompOpt: func(in []byte) ([]byte, error) { return in, nil },
		},
		{
			desc:      "ok from fuzz 01",
			visible:   []byte{0xEF, 0xB8, 0x86},
			invisible: []byte{0x30},
			encOpt:    func(in []byte) ([]byte, error) { return in, nil },
			decOpt:    func(in []byte) ([]byte, error) { return in, nil },
			compOpt:   func(in []byte) ([]byte, error) { return in, nil },
			decompOpt: func(in []byte) ([]byte, error) { return in, nil },
		},
		{
			desc:      "ok from fuzz 02",
			visible:   []byte{0xEF, 0xB8, 0x8F},
			invisible: []byte{},
			encOpt:    func(in []byte) ([]byte, error) { return in, nil },
			decOpt:    func(in []byte) ([]byte, error) { return in, nil },
			compOpt:   func(in []byte) ([]byte, error) { return in, nil },
			decompOpt: func(in []byte) ([]byte, error) { return in, nil },
		},
		{
			desc:      "ok invisible much longer",
			visible:   []byte("visible"),
			invisible: []byte("invisible.invisible.invisible.invisible.invisible.invisible"),
			encOpt:    func(in []byte) ([]byte, error) { return in, nil },
			decOpt:    func(in []byte) ([]byte, error) { return in, nil },
			compOpt:   func(in []byte) ([]byte, error) { return in, nil },
			decompOpt: func(in []byte) ([]byte, error) { return in, nil },
		},
		{
			desc:      "ok long unicode visible chars",
			visible:   []byte("vi世si界ble"),
			invisible: []byte("invisible.invisible.invisible.invisible.invisible.invisible"),
			encOpt:    func(in []byte) ([]byte, error) { return in, nil },
			decOpt:    func(in []byte) ([]byte, error) { return in, nil },
			compOpt:   func(in []byte) ([]byte, error) { return in, nil },
			decompOpt: func(in []byte) ([]byte, error) { return in, nil },
		},
		{
			desc:      "ok long unicode invisible chars",
			visible:   []byte("vi世si界ble"),
			invisible: []byte("invi世si界ble.invi世si界ble"),
			encOpt:    func(in []byte) ([]byte, error) { return in, nil },
			decOpt:    func(in []byte) ([]byte, error) { return in, nil },
			compOpt:   func(in []byte) ([]byte, error) { return in, nil },
			decompOpt: func(in []byte) ([]byte, error) { return in, nil },
		},
		{
			desc:      "ok with crypt",
			visible:   []byte("visible"),
			invisible: []byte("invisible"),
			encOpt:    WithEncrypt([]byte("pass"), chacha20.Encrypt),
			decOpt:    WithDecrypt([]byte("pass"), chacha20.Decrypt),
			compOpt:   func(in []byte) ([]byte, error) { return in, nil },
			decompOpt: func(in []byte) ([]byte, error) { return in, nil },
		},
		{
			desc:      "ok with compress",
			visible:   []byte("visible"),
			invisible: []byte("invisible"),
			encOpt:    func(in []byte) ([]byte, error) { return in, nil },
			decOpt:    func(in []byte) ([]byte, error) { return in, nil },
			compOpt:   WithCompress(lzw.Compress),
			decompOpt: WithDecompress(lzw.Decompress),
		},
		{
			desc:      "ok with crypt and compress",
			visible:   []byte("visible"),
			invisible: []byte("invisible"),
			encOpt:    WithEncrypt([]byte("pass"), chacha20.Encrypt),
			decOpt:    WithDecrypt([]byte("pass"), chacha20.Decrypt),
			compOpt:   WithCompress(lzw.Compress),
			decompOpt: WithDecompress(lzw.Decompress),
		},
		{
			desc:      "ok with long unicode chars, with crypt and compress",
			visible:   []byte("vi世si界ble"),
			invisible: []byte("invi世si界ble.invi世si界ble"),
			encOpt:    WithEncrypt([]byte("pass"), chacha20.Encrypt),
			decOpt:    WithDecrypt([]byte("pass"), chacha20.Decrypt),
			compOpt:   WithCompress(lzw.Compress),
			decompOpt: WithDecompress(lzw.Decompress),
		},
	}
	for _, tc := range cases {
		t.Run(tc.desc, func(t *testing.T) {
			withHidden, err := Hide(tc.visible, tc.invisible, tc.compOpt, tc.encOpt)
			require.NoError(t, err)
			//t.Log(string(withHidden))
			//t.Log(len(withHidden))
			hiddenText, err := Reveal(withHidden, tc.decOpt, tc.decompOpt)
			require.NoError(t, err)
			//t.Log(len(hiddenText))
			require.Equal(t, tc.invisible, hiddenText)
		})
	}
}

func TestHidePreservesVisible(t *testing.T) {
	segments := []string{"\r\n", "👩\u200d💻", "❤️", "e\u0301", "\t"}
	visible := []byte("\r\n👩\u200d💻❤️e\u0301\t")
	hidden := []byte{0x00, 0x0f, 0x10, 0xff, 0x61}

	encoded, err := Hide(visible, hidden)
	require.NoError(t, err)
	require.Equal(t, []int{1, 1, 1, 1, 1}, hiddenGroupSizes(t, encoded, segments, ""))

	decoded, err := Reveal(encoded)
	require.NoError(t, err)
	require.Equal(t, hidden, decoded)

	_, err = Reveal(visible)
	require.ErrorIs(t, err, ErrNoPayload)
}

func TestHideSpreadsPayloadAcrossVisible(t *testing.T) {
	encoded, err := Hide([]byte("abcdefghij"), []byte("XYZ"))
	require.NoError(t, err)
	require.Equal(t, []int{1, 1, 1}, hiddenGroupSizes(t, encoded, []string{"ab", "cde", "fghi"}, "j"))
	decoded, err := Reveal(encoded)
	require.NoError(t, err)
	require.Equal(t, "XYZ", string(decoded))

	middleGroup := appendSelectors([]byte(payloadMarker), []byte("Y"))
	middleGroup = append(middleGroup, payloadMarker...)
	withoutMiddle := bytes.Replace(encoded, middleGroup, nil, 1)
	_, err = Reveal(withoutMiddle)
	require.ErrorIs(t, err, ErrInvalidPayload)

	encoded, err = Hide([]byte("ab"), []byte("12345"))
	require.NoError(t, err)
	require.Equal(t, []int{3, 2}, hiddenGroupSizes(t, encoded, []string{"a", "b"}, ""))
}

func hiddenGroupSizes(t *testing.T, input []byte, visibleSegments []string, tail string) []int {
	t.Helper()
	sizes := make([]int, 0, len(visibleSegments))
	for i, segment := range visibleSegments {
		rest, found := bytes.CutPrefix(input, []byte(segment+payloadMarker))
		require.True(t, found, "missing visible segment %q before group %d", segment, i)
		if i == 0 {
			rest, found = bytes.CutPrefix(rest, []byte(payloadStartCode))
			require.True(t, found)
		}
		chunk, rest, found := bytes.Cut(rest, []byte(payloadMarker))
		require.True(t, found)
		size := utf8.RuneCount(chunk)
		if i == 0 {
			size -= payloadHeaderSize
		}
		sizes = append(sizes, size)
		input = rest
	}
	require.Equal(t, payloadEnd+tail, string(input))
	return sizes
}

func TestHideQuotesMarkersInVisibleText(t *testing.T) {
	visible := []byte("a" + payloadStart + "b" + payloadEnd + payloadMarker + "❤️")
	hidden := []byte("hidden")
	encoded, err := Hide(visible, hidden)
	require.NoError(t, err)
	decoded, err := Reveal(encoded)
	require.NoError(t, err)
	require.Equal(t, hidden, decoded)
}

func TestHideEmptyWithOptions(t *testing.T) {
	pass := []byte("test password")
	encoded, err := Hide([]byte("visible"), nil,
		WithCompress(lzw.Compress), WithEncrypt(pass, chacha20.Encrypt))
	require.NoError(t, err)

	decoded, err := Reveal(encoded,
		WithDecrypt(pass, chacha20.Decrypt), WithDecompress(lzw.Decompress))
	require.NoError(t, err)
	require.Empty(t, decoded)
}

func TestHideWhenOptionReturnsEmpty(t *testing.T) {
	encoded, err := Hide([]byte("visible"), []byte("discarded"), func([]byte) ([]byte, error) {
		return nil, nil
	})
	require.NoError(t, err)

	decoded, err := Reveal(encoded)
	require.NoError(t, err)
	require.Empty(t, decoded)
}

func TestRevealRejectsDamagedPayload(t *testing.T) {
	encoded, err := Hide(nil, []byte("data"))
	require.NoError(t, err)
	end := len(encoded) - len(payloadEnd) - len(payloadMarker)
	_, width := utf8.DecodeLastRune(encoded[:end])
	lastByte := end - width
	versionEnd := len(payloadStart) + utf8.RuneLen(toVariationSelector(payloadVersion))
	changedByte := utf8.AppendRune(nil, toVariationSelector('b'))
	unknownVersion := utf8.AppendRune(nil, toVariationSelector(payloadVersion+1))

	for name, input := range map[string][]byte{
		"missing terminator": encoded[:len(encoded)-len(payloadEnd)],
		"missing byte":       slices.Concat(encoded[:lastByte], encoded[end:]),
		"changed byte":       slices.Concat(encoded[:lastByte], changedByte, encoded[end:]),
		"nonselector":        slices.Concat(encoded[:lastByte], []byte("b"), encoded[end:]),
		"unknown version":    slices.Concat(encoded[:len(payloadStart)], unknownVersion, encoded[versionEnd:]),
	} {
		t.Run(name, func(t *testing.T) {
			decoded, err := Reveal(input)
			require.ErrorIs(t, err, ErrInvalidPayload)
			require.Nil(t, decoded)
		})
	}
}

func TestClean(t *testing.T) {
	for name, tc := range map[string]struct{ in, want string }{
		"keeps layout":       {"line 1\r\n\tline 2\n", "line 1\r\n\tline 2\n"},
		"drops zero-width":   {"a\U0000200Bb\U000000ADc\U00002063d\U0000FEFF", "abcd"},
		"drops controls":     {"a\x00b\x07c\x0bd\x7f", "abcd"},
		"drops nbsp":         {"a\U000000A0b\U00003000c", "abc"},
		"drops selectors":    {"\U00002764\U0000FE0F\U000E0100", "\U00002764"},
		"keeps visible text": {"vi世si界ble, e\U00000301!", "vi世si界ble, e\U00000301!"},
		"replaces bad UTF-8": {"a\xffb", "a\U0000FFFDb"},
		"keeps ogham space":  {"a\U00001680b", "a\U00001680b"},
		"empty stays empty":  {"", ""},
	} {
		t.Run(name, func(t *testing.T) {
			require.Equal(t, tc.want, Clean(tc.in))
		})
	}

	visible := "Hello,\r\n\tworld!"
	encoded, err := Hide([]byte(visible), []byte("secret"))
	require.NoError(t, err)
	require.Equal(t, visible, Clean(string(encoded)))
}
