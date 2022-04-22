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

