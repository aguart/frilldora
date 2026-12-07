package main

import (
	"os"
	"path/filepath"
)

func writePrivateFile(path string, data []byte) error {
	// CreateTemp creates the file with mode 0600 before applying the umask.
	file, err := os.CreateTemp(filepath.Dir(path), ".frilldora-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())

	_, writeErr := file.Write(data)
	if writeErr == nil {
		// Flush to disk before the rename, so a crash cannot leave an empty file in place.
		writeErr = file.Sync()
	}
	closeErr := file.Close()
	if writeErr != nil {
		return writeErr
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(file.Name(), path)
}
