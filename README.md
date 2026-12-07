# Frilldora
#### Enables to use cloaking.  
<p align="center">
  <img src="https://github.com/aguart/frilldora/blob/main/4088.png" title="frilldora card">
</p> 
  
### Prologue
In a very old game, Ragnarok Online, there was a small chance to loot a Frilldora Card. This card allowed the player to become invisible.  
This service does the same thing. But don’t take it too seriously—it's more of a joke library. It allows you to use Unicode "gray areas" to hide invisible text behind visible characters.

### Description
- You can hide invisible text behind visible text
- You can reveal invisible text
- You can encrypt your invisible text (and decrypt)
- You can compress your invisible text (and decompress)
- You can encrypt and compress together

Options run in the order supplied. Compress before encrypting, then decrypt before decompressing.

`Hide` spreads the hidden data evenly across the visible text, inserting fragments at grapheme boundaries so sequences such as joined emoji stay intact. Empty invisible text uses the same format and option pipeline as any other. `Reveal` reassembles the fragments and checks the version, payload length, and CRC-32 checksum. It returns `ErrNoPayload` when it finds no frame and `ErrInvalidPayload` when a frame fails validation. Editors and services that strip invisible Unicode characters can remove the hidden data.

`Clean` does that on purpose: it strips invisible characters, a hidden payload included, and keeps tabs and line breaks. It also removes zero-width joiners and variation selectors, so joined emoji can render differently afterwards.

The ChaCha20 codec uses XChaCha20-Poly1305 and derives a key with Argon2id and a fresh random salt for each message.

The LZW codec stops decompressing at `lzw.MaxDecompressedSize` (64 MiB) and returns `lzw.ErrTooLarge`, so a small hidden payload cannot expand into a huge allocation.

The hidden-text format and the ChaCha20 message format are not compatible with v1.0.0: `Reveal` does not read texts hidden by v1.0.0, and `chacha20.Decrypt` does not open messages encrypted by it.

### For what
- Play the spy game
- Make watermarks for texts
- NOT for serious stuff

### Install CLI tool
```
go install github.com/aguart/frilldora/cmd/frilldora@latest
```

The CLI writes output through a private temporary file before replacing the destination. On Unix, new and replaced output files use mode `0600` before applying the umask.

### Commands
```
USAGE:
   Frilldora [global options] [command [command options]]

COMMANDS:
   hide     hide invisible text
   reveal   reveal invisible text
   help, h  Shows a list of commands or help for one command
-----
USAGE:
   Frilldora hide [options]

OPTIONS:
   --visible string, -v string    path to file with visible text
   --invisible string, -i string  path to file with invisible text
   --output string, -o string     path to output file
   --compress, -c                 compress invisible text
   --encrypt, -e                  encrypt invisible text; the password comes from FRILLDORA_PASSWORD or a terminal prompt
   --help, -h                     show help
------
USAGE:
   Frilldora reveal [options]

OPTIONS:
   --input string, -i string   path to input file
   --output string, -o string  path to output file
   --decompress, --dc          decompress invisible text
   --decrypt, -d               decrypt invisible text; the password comes from FRILLDORA_PASSWORD or a terminal prompt
   --help, -h                  show help
```

With `--encrypt` or `--decrypt` the CLI reads the password from the `FRILLDORA_PASSWORD` environment variable when it is set, and otherwise asks for it on the terminal without echo; `hide` asks twice to catch typos. The password is never passed as a command-line argument, so it does not show up in the process list or the shell history.

### WebAssembly
`make wasm` builds `web/frilldora.wasm` and copies `wasm_exec.js` from the same Go installation into `web/`; the two must come from the same Go version. The module is about 3 MB, so serve it compressed.

Load it in a page:
```html
<script src="wasm_exec.js"></script>
<script>
  const go = new Go();
  WebAssembly.instantiateStreaming(fetch("frilldora.wasm"), go.importObject).then(({ instance }) => {
    go.run(instance); // sets globalThis.frilldora right away
  });
</script>
```

`frilldora` offers the whole library. Every function returns a Promise:
```js
await frilldora.hide(visible, invisible, options)   // string; invisible is a string or a Uint8Array
await frilldora.reveal(text, options)               // string: the invisible data
await frilldora.revealBytes(text, options)          // Uint8Array, for binary invisible data
await frilldora.clean(text)                         // string without invisible characters
```

`options` is `{ compress: true, password: "..." }`, both optional. Pass the same options to `hide` and `reveal`: the module compresses before encrypting and decrypts before decompressing. Revealing encrypted invisible data without its password returns the encrypted bytes rather than an error.

A failed call rejects with an `Error` whose `code` is `NO_PAYLOAD`, `INVALID_PAYLOAD`, `DECRYPT_FAILED` (wrong password or damaged data), `DECOMPRESS_FAILED`, `TOO_LARGE`, `BAD_ARGUMENT` or `ERROR`.

The work runs on the calling thread. With a password, Argon2id takes tens of milliseconds on a fast machine and more on a slow phone; a page that must never stutter can load the module in a Web Worker.
### Example
Runnable versions live in [`example_test.go`](example_test.go); `go test` checks their output.
```go
func main() {
	visible := []byte("visible text")
	invisible := []byte("invisible text")

	withHidden, err := frilldora.Hide(visible, invisible)
	if err != nil {
		panic(err)
	}
	invisibleText, err := frilldora.Reveal(withHidden)
	if err != nil {
		panic(err)
	}
	fmt.Println(string(invisibleText))
	//output:
	// invisible text

	// Use additional options: crypto and compress
	//
	password := []byte("password")
	withHidden, err = frilldora.Hide(visible, invisible,
		frilldora.WithCompress(lzw.Compress),
		frilldora.WithEncrypt(password, chacha20.Encrypt),
	)
	if err != nil {
		panic(err)
	}
	invisibleText, err = frilldora.Reveal(withHidden,
		frilldora.WithDecrypt(password, chacha20.Decrypt),
		frilldora.WithDecompress(lzw.Decompress),
	)
	if err != nil {
		panic(err)
	}

	fmt.Println(string(invisibleText))
	//output:
	// invisible text
}
```
