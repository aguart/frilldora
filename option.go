package frilldora

// Option transforms the hidden bytes. Hide and Reveal call options in the supplied order.
type Option func(in []byte) ([]byte, error)

// CipherFunc encrypts or decrypts data with a password, such as chacha20.Encrypt.
type CipherFunc func(data, pass []byte) ([]byte, error)

// CompressFunc compresses or decompresses data, such as lzw.Compress.
type CompressFunc func(data []byte) ([]byte, error)

// WithEncrypt encrypts the hidden bytes with pass.
func WithEncrypt(pass []byte, enc CipherFunc) Option {
	return func(in []byte) ([]byte, error) { return enc(in, pass) }
}

// WithDecrypt decrypts the hidden bytes with pass.
func WithDecrypt(pass []byte, dec CipherFunc) Option {
	return func(in []byte) ([]byte, error) { return dec(in, pass) }
}

// WithCompress compresses the hidden bytes.
func WithCompress(comp CompressFunc) Option {
	return Option(comp)
}

// WithDecompress decompresses the hidden bytes.
func WithDecompress(dec CompressFunc) Option {
	return Option(dec)
}
