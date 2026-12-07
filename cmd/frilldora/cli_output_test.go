package main

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestWritePrivateFile(t *testing.T) {
	for _, name := range []string{"new file", "existing file"} {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "output")
			if name == "existing file" {
				require.NoError(t, os.WriteFile(path, []byte("previous contents"), 0o644))
				require.NoError(t, os.Chmod(path, 0o644))
			}
			require.NoError(t, writePrivateFile(path, []byte("secret")))

			got, err := os.ReadFile(path)
			require.NoError(t, err)
			require.Equal(t, "secret", string(got))
			if runtime.GOOS != "windows" {
				info, err := os.Stat(path)
				require.NoError(t, err)
				require.Zero(t, info.Mode().Perm()&0o177)
			}
		})
	}
}
