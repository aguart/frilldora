package wasmapi

import (
	"errors"
	"fmt"
	"testing"

	"github.com/aguart/frilldora"
	"github.com/aguart/frilldora/compress/lzw"
	"github.com/stretchr/testify/require"
)

func TestRoundTrip(t *testing.T) {
	visible := []byte("Привет, мир! Hello 👩\U0000200D💻 world")
	invisible := []byte("секрет \x00\xff")
	for _, o := range []Options{
		{},
		{Compress: true},
		{Encrypt: true, Password: "pass"},
		{Compress: true, Encrypt: true, Password: "pass"},
	} {
		t.Run(fmt.Sprintf("%+v", o), func(t *testing.T) {
			hidden, err := Hide(visible, invisible, o)
			require.NoError(t, err)
			require.Equal(t, frilldora.Clean(string(visible)), frilldora.Clean(string(hidden)))

			revealed, err := Reveal(hidden, o)
			require.NoError(t, err)
			require.Equal(t, invisible, revealed)
		})
	}
}

func TestErrorCodes(t *testing.T) {
	encrypted, err := Hide([]byte("cover"), []byte("secret"), Options{Encrypt: true, Password: "right"})
	require.NoError(t, err)
	plain, err := Hide([]byte("cover"), []byte("not compressed"), Options{})
	require.NoError(t, err)

	for name, tc := range map[string]struct {
		err  error
		code string
	}{
		"no payload":       {second(Reveal([]byte("plain text"), Options{})), "NO_PAYLOAD"},
		"damaged":          {second(Reveal(plain[:len(plain)-4], Options{})), "INVALID_PAYLOAD"},
		"wrong password":   {second(Reveal(encrypted, Options{Encrypt: true, Password: "wrong"})), "DECRYPT_FAILED"},
		"not encrypted":    {second(Reveal(plain, Options{Encrypt: true, Password: "right"})), "DECRYPT_FAILED"},
		"not compressed":   {second(Reveal(plain, Options{Compress: true})), "DECOMPRESS_FAILED"},
		"empty password":   {second(Hide([]byte("cover"), nil, Options{Encrypt: true})), "BAD_ARGUMENT"},
		"too large":        {fmt.Errorf("wrapped: %w", lzw.ErrTooLarge), "TOO_LARGE"},
		"anything else":    {errors.New("boom"), "ERROR"},
		"reveal empty pwd": {second(Reveal(encrypted, Options{Encrypt: true})), "BAD_ARGUMENT"},
	} {
		t.Run(name, func(t *testing.T) {
			require.Error(t, tc.err)
			require.Equal(t, tc.code, Code(tc.err))
		})
	}
}

func second(_ []byte, err error) error { return err }
