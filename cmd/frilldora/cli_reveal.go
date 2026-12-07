package main

import (
	"fmt"
	"os"

	"github.com/aguart/frilldora"
	"github.com/aguart/frilldora/compress/lzw"
	"github.com/aguart/frilldora/crypto/chacha20"
)

func cliReveal(opts *cliOptions) error {
	input, err := os.ReadFile(opts.inputPath)
	if err != nil {
		return fmt.Errorf("failed to read input: %w", err)
	}
	var frillOpts []frilldora.Option
	if opts.useCrypto {
		pass, err := readPassword(false)
		if err != nil {
			return fmt.Errorf("failed to read password: %w", err)
		}
		defer clear(pass)
		frillOpts = append(frillOpts, frilldora.WithDecrypt(pass, chacha20.Decrypt))
	}
	if opts.useCompress {
		frillOpts = append(frillOpts, frilldora.WithDecompress(lzw.Decompress))
	}
	result, err := frilldora.Reveal(input, frillOpts...)
	if err != nil {
		return fmt.Errorf("failed to reveal: %w", err)
	}
	if err = writePrivateFile(opts.outputPath, result); err != nil {
		return fmt.Errorf("failed to write output: %w", err)
	}
	return nil
}
