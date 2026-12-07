## v1.1.0
### date 2026-12-07
- BREAKING: new hidden-text format, not compatible with v1.0.0. The payload is framed with a version, length and CRC-32 checksum, spread across grapheme boundaries of the visible text, and markers in the visible text are escaped
- BREAKING: `Reveal` returns `ErrNoPayload` when the text has no payload and `ErrInvalidPayload` when the payload is damaged
- BREAKING: `Hide` keeps the visible text unchanged (it no longer calls `Clean`); empty invisible text is encoded too
- BREAKING: `Clean` keeps tabs and line breaks (`\t`, `\n`, `\r`); `InvisibleRanges` is no longer exported
- BREAKING: ChaCha20 codec uses XChaCha20-Poly1305 with an Argon2id key and a random salt per message; messages from v1.0.0 cannot be decrypted
- LZW `Decompress` stops at 64 MiB and returns `ErrTooLarge`; `Compress` reports errors from closing the writer
- Faster `Hide`, `Reveal` and `Clean` with the same output: `Hide` up to 10× on ASCII text and about 2× on mixed text with Cyrillic and emoji, `Reveal` 2–3× with two allocations per call, `Clean` 3–7× and without copying when there is nothing to remove; benchmarks are in `bench_test.go`
- BREAKING: removed the unimplemented `crypto/aes` and `compress/huffman` packages
- BREAKING: option function types are now `CipherFunc` (was `EncryptFunc`/`DecryptFunc`) and `CompressFunc` (also replaces `DecompressFunc`)
- BREAKING: CLI flag `--crypto-key` replaced by `--encrypt`/`-e` (hide) and `--decrypt`/`-d` (reveal); the password comes from `FRILLDORA_PASSWORD` or a no-echo terminal prompt, asked twice when hiding
- BREAKING: CLI flag `--secret`/`-s` of `hide` renamed to `--invisible`/`-i`, after the parameter of `Hide`
- CLI writes output files with mode `0600` through a temporary file synced to disk before the rename; fixed the file path in the error for an unreadable invisible text file
- WebAssembly build for web pages: `make wasm` builds `web/frilldora.wasm`, which exposes `hide`, `reveal`, `revealBytes` and `clean` to JavaScript as Promises, with error codes
- Examples moved from `example/` to testable `example_test.go`; added `FuzzReveal`
- Go 1.26 is required; dependencies updated (`github.com/pkg/errors` dropped, `golang.org/x/term` added)
- CI takes the Go version from `go.mod`, runs `go vet` and tests with `-race`; release binaries are built with `-trimpath`

## v1.0.0
### date 2025-05-23
- Init library
- CLI tool
- Release action
- Release builds in assets