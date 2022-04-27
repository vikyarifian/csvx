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

