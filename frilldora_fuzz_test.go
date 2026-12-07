package frilldora

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
)

func FuzzWork(f *testing.F) {
	testcases := []struct {
		visible   []byte
		invisible []byte
	}{
		{[]byte(""), []byte("")},
		{[]byte("a"), []byte("b")},
		{[]byte("visible"), []byte("invisible")},
		{[]byte("visible\x00"), []byte("invisible")},
		{[]byte(payloadStart + "❤️" + payloadEnd), []byte("hidden")},
	}
	for _, tc := range testcases {
		f.Add(tc.visible, tc.invisible)
	}
	f.Fuzz(func(t *testing.T, visible []byte, invisible []byte) {
		withHidden, err := Hide(visible, invisible)
		require.NoError(t, err)
		unmatched := visible
		for _, b := range withHidden {
			if len(unmatched) == 0 {
				break
			}
			if b == unmatched[0] {
				unmatched = unmatched[1:]
			}
		}
		require.Empty(t, unmatched)
		// Clean must strip the payload and nothing else.
		require.Equal(t, Clean(string(visible)), Clean(string(withHidden)))
		hidden, err := Reveal(withHidden)
		require.NoError(t, err)
		require.Equal(t, invisible, hidden)
	})
}

// FuzzReveal feeds arbitrary bytes to Reveal: it must never panic and must
// fail only with ErrNoPayload or ErrInvalidPayload.
func FuzzReveal(f *testing.F) {
	encoded, err := Hide([]byte("visible"), []byte("hidden"))
	require.NoError(f, err)
	for _, seed := range [][]byte{
		nil,
		[]byte("plain text"),
		[]byte(payloadStart),
		[]byte(payloadStart + payloadEnd),
		[]byte(payloadMarker + payloadMarker + payloadEnd),
		encoded,
	} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, input []byte) {
		decoded, err := Reveal(input)
		if err != nil {
			require.Nil(t, decoded)
			require.True(t, errors.Is(err, ErrNoPayload) || errors.Is(err, ErrInvalidPayload),
				"unexpected error: %v", err)
			return
		}
		// Whatever Reveal accepts must survive another round trip unchanged.
		again, err := Hide(nil, decoded)
		require.NoError(t, err)
		decodedAgain, err := Reveal(again)
		require.NoError(t, err)
		require.Equal(t, decoded, decodedAgain)
	})
}
