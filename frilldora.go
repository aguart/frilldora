package frilldora

import (
	"bytes"
	"encoding/binary"
	"errors"
	"hash/crc32"
	"slices"
	"unicode/utf8"
)

const (
	// Variation selectors block https://unicode.org/charts/nameslist/n_FE00.html
	// VS1--VS16 carry bytes 0-15.
	variationSelectorStart = 0xFE00

	// Variation selectors supplement https://unicode.org/charts/nameslist/n_E0100.html
	// VS17--VS256 carry bytes 16-255.
	variationSelectorSupplementStart = 0xE0100

	// A combining grapheme joiner separates data selectors from the visible
	// character. A doubled joiner quotes a joiner in the original text.
	payloadMarker     = "\U0000034F"
	payloadStartCode  = "\U00002063"
	payloadEndCode    = "\U00002064"
	payloadStart      = payloadMarker + payloadStartCode
	payloadEnd        = payloadMarker + payloadEndCode
	payloadVersion    = 1
	payloadHeaderSize = 1 + 8 + 4
)

var markerBytes = []byte(payloadMarker)

var (
	// ErrNoPayload means the text does not contain a Frilldora payload.
	ErrNoPayload = errors.New("no Frilldora payload found")
	// ErrInvalidPayload means the payload is malformed, damaged, or has an unsupported version.
	ErrInvalidPayload = errors.New("invalid Frilldora payload")
)

// Hide applies opts to invisible in order and spreads the framed payload
// across grapheme boundaries in visible. An empty payload is encoded too.
func Hide(visible, invisible []byte, opts ...Option) ([]byte, error) {
	payload, err := applyOptions(invisible, opts)
	if err != nil {
		return nil, err
	}
	return hideFramed(visible, payload, checkpointEvery(len(visible), len(payload))), nil
}

// hideFramed frames payload and spreads it across visible. It walks the
// clusters of visible twice: once to count them, then to place the groups.
// With every > 0 the first walk records checkpoints every that many
// clusters, and the second one jumps between them; the result does not
// depend on every.
func hideFramed(visible, payload []byte, every int) []byte {
	// The frame header stores the version, payload length, and CRC-32.
	var header [payloadHeaderSize]byte
	header[0] = payloadVersion
	binary.BigEndian.PutUint64(header[1:9], uint64(len(payload)))
	binary.BigEndian.PutUint32(header[9:], crc32.ChecksumIEEE(payload))

	counter := newClusterCursor(visible)
	counter.every = every
	clusterCount := counter.skip(len(visible))
	marks, nextMark := counter.marks, 0
	groups := max(1, min(clusterCount, len(payload)))

	// Visible text needs quoting only when it contains the marker itself.
	size := len(visible) + 2*groups*len(payloadMarker) + len(payloadStartCode) + len(payloadEnd) +
		utf8.UTFMax*(len(header)+len(payload))
	quote := bytes.Contains(visible, markerBytes)
	if quote {
		size += bytes.Count(visible, markerBytes) * len(payloadMarker)
	}
	result := make([]byte, 0, size)

	clusters := newClusterCursor(visible)
	visibleOffset, payloadOffset := 0, 0
	regionStart := 0
	clustersPerGroup, extraClusters := clusterCount/groups, clusterCount%groups
	bytesPerGroup, extraBytes := len(payload)/groups, len(payload)%groups
	clusterRemainder, byteRemainder := groups/2, groups/2
	for group := range groups {
		regionSize := clustersPerGroup
		clusterRemainder += extraClusters
		if clusterRemainder >= groups {
			regionSize++
			clusterRemainder -= groups
		}
		midpoint := regionStart + (regionSize+1)/2
		regionStart += regionSize
		clusters.jumpBefore(marks, &nextMark, midpoint)
		clusters.skip(midpoint - clusters.count)
		result = appendVisible(result, visible[visibleOffset:clusters.pos], quote)
		visibleOffset = clusters.pos

		if group == 0 {
			result = append(result, payloadStart...)
			result = appendSelectors(result, header[:])
		} else {
			result = append(result, payloadMarker...)
		}
		size := bytesPerGroup
		byteRemainder += extraBytes
		if byteRemainder >= groups {
			size++
			byteRemainder -= groups
		}
		result = appendSelectors(result, payload[payloadOffset:payloadOffset+size])
		result = append(result, payloadMarker...)
		payloadOffset += size
	}
	result = append(result, payloadEnd...)
	return appendVisible(result, visible[visibleOffset:], quote)
}

// appendVisible appends src to dst, doubling every marker in it when quote is set.
func appendVisible(dst, src []byte, quote bool) []byte {
	if !quote {
		return append(dst, src...)
	}
	for {
		before, after, found := bytes.Cut(src, markerBytes)
		dst = append(dst, before...)
		if !found {
			return dst
		}
		dst = append(dst, payloadMarker+payloadMarker...)
		src = after
	}
}

// appendSelectors appends each byte of src as a variation selector: bytes
// 0-15 as U+FE00-U+FE0F, bytes 16-255 as U+E0100-U+E01EF. It writes the
// UTF-8 directly, which is faster than utf8.AppendRune.
func appendSelectors(dst, src []byte) []byte {
	n := len(dst)
	dst = slices.Grow(dst, 4*len(src))[:n+4*len(src)]
	for _, b := range src {
		if b < 16 {
			dst[n], dst[n+1], dst[n+2] = 0xEF, 0xB8, 0x80|b
			n += 3
			continue
		}
		x := b - 16
		dst[n], dst[n+1], dst[n+2], dst[n+3] = 0xF3, 0xA0, 0x84+(x>>6), 0x80|(x&0x3F)
		n += 4
	}
	return dst[:n]
}

// The UTF-8 bytes of payloadMarker (U+034F) and of the start and end codes
// (U+2063, U+2064), which share their first two bytes. Reveal compares
// them byte by byte; TestFrameBytes checks them against the constants.
const (
	markerByte0, markerByte1 = 0xCD, 0x8F
	codeByte0, codeByte1     = 0xE2, 0x81
	startCodeByte2           = 0xA3
	endCodeByte2             = 0xA4
)

func isMarker(b []byte) bool {
	return len(b) >= 2 && b[0] == markerByte0 && b[1] == markerByte1
}

func isCode(b []byte, last byte) bool {
	return len(b) >= 3 && b[0] == codeByte0 && b[1] == codeByte1 && b[2] == last
}

// indexMarker returns the index of the first marker in b, or -1.
func indexMarker(b []byte) int {
	for i := 0; ; i++ {
		j := bytes.IndexByte(b[i:], markerByte0)
		if j < 0 {
			return -1
		}
		i += j
		if i+1 < len(b) && b[i+1] == markerByte1 {
			return i
		}
	}
}

// Reveal validates the Frilldora payload in input and applies opts in order.
// Use the inverse of the options passed to Hide, in reverse order.
func Reveal(input []byte, opts ...Option) ([]byte, error) {
	// Outside the frame, skip quoted and stray markers until the start code.
	for {
		i := indexMarker(input)
		if i < 0 {
			return nil, ErrNoPayload
		}
		input = input[i+len(payloadMarker):]
		if isMarker(input) {
			input = input[len(payloadMarker):]
		} else if isCode(input, startCodeByte2) {
			input = input[len(payloadStartCode):]
			break
		}
	}

	decoded, input, err := readGroup(make([]byte, 0, 64), input)
	if err != nil {
		return nil, err
	}
	sized := false
	for {
		if !sized && len(decoded) >= payloadHeaderSize {
			if decoded, err = reservePayload(decoded, len(input)); err != nil {
				return nil, err
			}
			sized = true
		}
		i := indexMarker(input)
		if i < 0 {
			return nil, ErrInvalidPayload
		}
		input = input[i+len(payloadMarker):]
		switch {
		case isMarker(input):
			input = input[len(payloadMarker):]
		case isCode(input, startCodeByte2):
			return nil, ErrInvalidPayload
		case isCode(input, endCodeByte2):
			return revealPayload(decoded, opts)
		default:
			if decoded, input, err = readGroup(decoded, input); err != nil {
				return nil, err
			}
		}
	}
}

// readGroup appends the bytes of the selector group at the start of in to
// dst and returns the input after the marker that closes the group. It
// decodes the 256 selectors that appendSelectors writes straight from their
// UTF-8, the more common four-byte form first.
func readGroup(dst, in []byte) ([]byte, []byte, error) {
	start := len(dst)
	for {
		if len(in) >= 4 && in[0] == 0xF3 && in[1] == 0xA0 && in[2]-0x84 < 4 && in[3]&0xC0 == 0x80 {
			x := (in[2]-0x84)<<6 | in[3]&0x3F // U+E0100 + x
			if x >= 240 {
				break
			}
			dst = append(dst, x+16)
			in = in[4:]
			continue
		}
		if len(in) >= 3 && in[0] == 0xEF && in[1] == 0xB8 && in[2]&0xF0 == 0x80 { // U+FE00-U+FE0F
			dst = append(dst, in[2]&0x0F)
			in = in[3:]
			continue
		}
		break
	}
	if len(dst) == start || !isMarker(in) {
		return nil, nil, ErrInvalidPayload
	}
	return dst, in[len(payloadMarker):], nil
}

// reservePayload checks the header once it is complete and makes room for
// the whole payload, so decoding does not grow the slice step by step. It
// rejects a frame early when its length cannot match: a payload byte takes
// at least three bytes of the remaining input.
func reservePayload(decoded []byte, remaining int) ([]byte, error) {
	if decoded[0] != payloadVersion {
		return nil, ErrInvalidPayload
	}
	size := binary.BigEndian.Uint64(decoded[1:9])
	have := uint64(len(decoded) - payloadHeaderSize)
	if size < have || size-have > uint64(remaining/3) {
		return nil, ErrInvalidPayload
	}
	return slices.Grow(decoded, int(size-have)), nil
}

func revealPayload(decoded []byte, opts []Option) ([]byte, error) {
	if len(decoded) < payloadHeaderSize || decoded[0] != payloadVersion {
		return nil, ErrInvalidPayload
	}

	payload := decoded[payloadHeaderSize:]
	size := binary.BigEndian.Uint64(decoded[1:9])
	checksum := binary.BigEndian.Uint32(decoded[9:payloadHeaderSize])
	if size != uint64(len(payload)) || checksum != crc32.ChecksumIEEE(payload) {
		return nil, ErrInvalidPayload
	}
	return applyOptions(payload, opts)
}

func applyOptions(data []byte, opts []Option) ([]byte, error) {
	for _, opt := range opts {
		var err error
		data, err = opt(data)
		if err != nil {
			return nil, err
		}
	}
	return data, nil
}

// toVariationSelector returns the variation selector that carries b.
func toVariationSelector(b byte) rune {
	if b < 16 {
		return rune(variationSelectorStart + int(b))
	}
	return rune(variationSelectorSupplementStart + int(b) - 16)
}
