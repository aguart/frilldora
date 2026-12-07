package frilldora_test

import (
	"fmt"

	"github.com/aguart/frilldora"
	"github.com/aguart/frilldora/compress/lzw"
	"github.com/aguart/frilldora/crypto/chacha20"
)

func ExampleHide() {
	withHidden, err := frilldora.Hide([]byte("visible text"), []byte("invisible text"))
	if err != nil {
		panic(err)
	}
	invisibleText, err := frilldora.Reveal(withHidden)
	if err != nil {
		panic(err)
	}
	fmt.Println(string(invisibleText))
	// Output: invisible text
}

// Compress before encrypting when hiding, then decrypt before decompressing
// when revealing.
func ExampleHide_withOptions() {
	password := []byte("password")
	withHidden, err := frilldora.Hide([]byte("visible text"), []byte("invisible text"),
		frilldora.WithCompress(lzw.Compress),
		frilldora.WithEncrypt(password, chacha20.Encrypt),
	)
	if err != nil {
		panic(err)
	}
	invisibleText, err := frilldora.Reveal(withHidden,
		frilldora.WithDecrypt(password, chacha20.Decrypt),
		frilldora.WithDecompress(lzw.Decompress),
	)
	if err != nil {
		panic(err)
	}
	fmt.Println(string(invisibleText))
	// Output: invisible text
}
