package main

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestReadPasswordFromEnv(t *testing.T) {
	t.Setenv(passwordEnv, "secret")
	pass, err := readPassword(true)
	require.NoError(t, err)
	require.Equal(t, []byte("secret"), pass)

	t.Setenv(passwordEnv, "")
	pass, err = readPassword(false)
	require.Error(t, err)
	require.Nil(t, pass)
}
