package lzw

import (
	"bytes"
	"compress/lzw"
	"errors"
	"io"
)

const litw = 8

// MaxDecompressedSize limits Decompress output, so a small hidden payload
// cannot expand into an arbitrarily large allocation.
const MaxDecompressedSize = 64 << 20 // 64 MiB

// ErrTooLarge means the decompressed data exceeds MaxDecompressedSize.
var ErrTooLarge = errors.New("lzw: decompressed data exceeds size limit")

func Compress(src []byte) ([]byte, error) {
	var buf bytes.Buffer
	wr := lzw.NewWriter(&buf, lzw.LSB, litw)
	if _, err := wr.Write(src); err != nil {
		return nil, err
	}
	// Close writes the final codes, so its error matters.
	if err := wr.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// Decompress inflates src and returns ErrTooLarge when the result would
// exceed MaxDecompressedSize.
func Decompress(src []byte) ([]byte, error) {
	return decompress(src, MaxDecompressedSize)
}

func decompress(src []byte, limit int64) ([]byte, error) {
	rr := lzw.NewReader(bytes.NewReader(src), lzw.LSB, litw)
	defer rr.Close()

	var buf bytes.Buffer
	// Reading one byte past the limit tells "exactly limit" from "too large".
	n, err := io.Copy(&buf, io.LimitReader(rr, limit+1))
	if err != nil {
		return nil, err
	}
	if n > limit {
		return nil, ErrTooLarge
	}
	return buf.Bytes(), nil
}
