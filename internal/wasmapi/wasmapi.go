// Package wasmapi holds the logic behind the JavaScript API of the
// WebAssembly build in cmd/frilldora-wasm. It does not use syscall/js, so
// it builds and is tested on every platform.
package wasmapi

import (
	"errors"
	"fmt"

	"github.com/aguart/frilldora"
	"github.com/aguart/frilldora/compress/lzw"
	"github.com/aguart/frilldora/crypto/chacha20"
)

// Options select the transforms, as the CLI flags do. Hide compresses and
// then encrypts; Reveal decrypts and then decompresses, so both take the
// same Options.
type Options struct {
	Compress bool
	// Encrypt turns on XChaCha20-Poly1305 with an Argon2id key from Password.
	Encrypt  bool
	Password string
}

var (
	// ErrBadArgument means a caller passed an argument of the wrong type or value.
	ErrBadArgument = errors.New("bad argument")
	// ErrDecrypt means decryption failed: the password is wrong or the data is damaged.
	ErrDecrypt = errors.New("cannot decrypt: wrong password or damaged data")
	// ErrDecompress means the revealed data is not valid LZW data.
	ErrDecompress = errors.New("cannot decompress")
)

// Hide hides invisible in visible with the transforms that o selects.
func Hide(visible, invisible []byte, o Options) ([]byte, error) {
	if err := o.check(); err != nil {
		return nil, err
	}
	var opts []frilldora.Option
	if o.Compress {
		opts = append(opts, frilldora.WithCompress(lzw.Compress))
	}
	if o.Encrypt {
		opts = append(opts, frilldora.WithEncrypt([]byte(o.Password), chacha20.Encrypt))
	}
	return frilldora.Hide(visible, invisible, opts...)
}

// Reveal returns the invisible data hidden in text, undoing the transforms that o selects.
func Reveal(text []byte, o Options) ([]byte, error) {
	if err := o.check(); err != nil {
		return nil, err
	}
	var opts []frilldora.Option
	if o.Encrypt {
		opts = append(opts, frilldora.WithDecrypt([]byte(o.Password), decrypt))
	}
	if o.Compress {
		opts = append(opts, frilldora.WithDecompress(decompress))
	}
	return frilldora.Reveal(text, opts...)
}

func (o Options) check() error {
	if o.Encrypt && o.Password == "" {
		return fmt.Errorf("%w: empty password", ErrBadArgument)
	}
	return nil
}

func decrypt(data, pass []byte) ([]byte, error) {
	plain, err := chacha20.Decrypt(data, pass)
	if err != nil {
		return nil, fmt.Errorf("%w (%v)", ErrDecrypt, err)
	}
	return plain, nil
}

func decompress(data []byte) ([]byte, error) {
	plain, err := lzw.Decompress(data)
	if err != nil && !errors.Is(err, lzw.ErrTooLarge) {
		return nil, fmt.Errorf("%w: %w", ErrDecompress, err)
	}
	return plain, err
}

// Code names the kind of err for JavaScript callers, which get it as the
// code property of the Error.
func Code(err error) string {
	switch {
	case errors.Is(err, ErrBadArgument):
		return "BAD_ARGUMENT"
	case errors.Is(err, frilldora.ErrNoPayload):
		return "NO_PAYLOAD"
	case errors.Is(err, frilldora.ErrInvalidPayload):
		return "INVALID_PAYLOAD"
	case errors.Is(err, ErrDecrypt):
		return "DECRYPT_FAILED"
	case errors.Is(err, lzw.ErrTooLarge):
		return "TOO_LARGE"
	case errors.Is(err, ErrDecompress):
		return "DECOMPRESS_FAILED"
	default:
		return "ERROR"
	}
}
