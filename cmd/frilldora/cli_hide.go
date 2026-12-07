package main

import (
	"fmt"
	"os"

	"github.com/aguart/frilldora"
	"github.com/aguart/frilldora/compress/lzw"
	"github.com/aguart/frilldora/crypto/chacha20"
)

func cliHide(opts *cliOptions) error {
	visible, err := os.ReadFile(opts.pathToVisible)
	if err != nil {
		return fmt.Errorf("failed to read visible text: %w", err)
	}
	invisible, err := os.ReadFile(opts.pathToInvisible)
	if err != nil {
		return fmt.Errorf("failed to read invisible text: %w", err)
	}
	var frillOpts []frilldora.Option
	if opts.useCompress {
		frillOpts = append(frillOpts, frilldora.WithCompress(lzw.Compress))
	}
	if opts.useCrypto {
		pass, err := readPassword(true)
		if err != nil {
			return fmt.Errorf("failed to read password: %w", err)
		}
		defer clear(pass)
		frillOpts = append(frillOpts, frilldora.WithEncrypt(pass, chacha20.Encrypt))
	}
	result, err := frilldora.Hide(visible, invisible, frillOpts...)
	if err != nil {
		return fmt.Errorf("failed to hide: %w", err)
	}
	if err = writePrivateFile(opts.outputPath, result); err != nil {
		return fmt.Errorf("failed to write output: %w", err)
	}
	return nil
}
