package reader

import (
	"bytes"
	"io"
)

// Reader is a custom wrapper around io.Reader that handles BOM and delimiter sniffing.
type Reader struct {
	r   io.Reader
	raw []byte
}

func NewReader(r io.Reader) (*Reader, error) {
	data, err := io.ReadAll(r)
	if err != nil {
		return nil, err
	}
	return &Reader{
		r:   bytes.NewReader(data),
		raw: data,
	}, nil
}

func (r *Reader) Read(p []byte) (int, error) {
	return r.r.Read(p)
}

func (r *Reader) DetectAndStripBOM() error {
	if len(r.raw) >= 3 && r.raw[0] == 0xEF && r.raw[1] == 0xBB && r.raw[2] == 0xBF {
		r.raw = r.raw[3:]
		r.r = bytes.NewReader(r.raw)
	}
	return nil
}

func (r *Reader) SniffDelimiter() (rune, error) {
	line := ""
	for i, b := range r.raw {
		if b == '\n' || b == '\r' {
			line = string(r.raw[:i])
			break
		}
	}
	if line == "" && len(r.raw) > 0 {
		line = string(r.raw)
	}

	candidates := []rune{';', ',', '\t', '|'}
	counts := make(map[rune]int)
	for _, c := range line {
		for _, cand := range candidates {
			if c == cand {
				counts[cand]++
			}
		}
	}

	maxCount := 0
	detected := ','
	for _, cand := range candidates {
		if counts[cand] > maxCount {
			maxCount = counts[cand]
			detected = cand
		}
	}

	return detected, nil
}
