package lzw

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCompressDecompress(t *testing.T) {
	cases := []struct {
		descr string
		data  []byte
	}{
		{
			"ok",
			[]byte(`qwweerrttyyuuiiooppp,qqwweerrttyyuuiiooppp,qqwweerrttyyuuiiooppp,qqwweerrttyyuuiiooppp,
qqwweerrttyyuuiiooppp,qqwweerrttyyuuiiooppp,qqwweerrttyyuuiiooppp,qqwweerrttyyuuiiooppp,qqwweerrttyyuuiiooppp,qqwweerrttyyuuiiooppp,
qqwweerrttyyuuiiooppp,qqwweerrttyyuuiiooppp`),
		},
		{
			"empty data",
			[]byte(""),
		},
		{
			"with long characters",
			[]byte("vi世si界ble"),
		},
	}

	for _, tc := range cases {
		t.Run(tc.descr, func(t *testing.T) {
			comp, err := Compress(tc.data)
			require.NoError(t, err)
			decomp, err := Decompress(comp)
			require.NoError(t, err)
			require.Equal(t, tc.data, decomp)
		})
	}
}

func TestDecompressLimit(t *testing.T) {
	data := bytes.Repeat([]byte("a"), 1024)
	comp, err := Compress(data)
	require.NoError(t, err)

	got, err := decompress(comp, int64(len(data)))
	require.NoError(t, err)
	require.Equal(t, data, got)

	got, err = decompress(comp, int64(len(data)-1))
	require.ErrorIs(t, err, ErrTooLarge)
	require.Nil(t, got)
}
