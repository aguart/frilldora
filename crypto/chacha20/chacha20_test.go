package chacha20

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestEncryptDecrypt(t *testing.T) {
	cases := []struct {
		description string
		pass        []byte
		data        []byte
		expected    []byte
	}{
		{
			"ok",
			[]byte("pass"),
			[]byte("data"),
			[]byte("data"),
		},
		{
			"empty pass",
			[]byte(""),
			[]byte("data2"),
			[]byte("data2"),
		},
		{
			"empty data",
			[]byte("pass"),
			[]byte(""),
			[]byte(""),
		},
		{
			"nil data",
			[]byte("pass"),
			nil,
			[]byte(""),
		},
		{
			"nil pass",
			nil,
			[]byte("data"),
			[]byte("data"),
		},
	}

	for _, tc := range cases {
		t.Run(tc.description, func(t *testing.T) {
			encrypted, err := Encrypt(tc.data, tc.pass)
			require.NoError(t, err)
			decrypted, err := Decrypt(encrypted, tc.pass)
			require.NoError(t, err)
			require.Equal(t, tc.expected, decrypted)
		})
	}

}

func TestDecryptRejectsInvalidMessages(t *testing.T) {
	pass := []byte("test password")
	message := []byte("test payload")
	first, err := Encrypt(message, pass)
	require.NoError(t, err)
	second, err := Encrypt(message, pass)
	require.NoError(t, err)
	require.NotEqual(t, first[1:1+saltSize], second[1:1+saltSize])

	badVersion := append([]byte(nil), first...)
	badVersion[0]++
	badSalt := append([]byte(nil), first...)
	badSalt[1] ^= 1
	badCiphertext := append([]byte(nil), first...)
	badCiphertext[headerSize] ^= 1

	for name, ciphertext := range map[string][]byte{
		"too short":         first[:headerSize],
		"unknown version":   badVersion,
		"modified salt":     badSalt,
		"modified contents": badCiphertext,
	} {
		t.Run(name, func(t *testing.T) {
			plaintext, err := Decrypt(ciphertext, pass)
			require.Error(t, err)
			require.Nil(t, plaintext)
		})
	}

	plaintext, err := Decrypt(first, []byte("wrong password"))
	require.Error(t, err)
	require.Nil(t, plaintext)
}
