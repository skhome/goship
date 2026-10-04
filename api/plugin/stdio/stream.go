package stdio

import (
	"errors"
	"io"
)

// Stream represents a bidirectional stream that implements [io.ReadWriteCloser].
// It can be used to communicate via standard input and output.
type Stream struct {
	in  io.ReadCloser
	out io.WriteCloser
}

func NewStream(in io.ReadCloser, out io.WriteCloser) *Stream {
	return &Stream{in: in, out: out}
}

// Read reads up to len(p) bytes into p.
func (s Stream) Read(p []byte) (int, error) {
	return s.in.Read(p)
}

// Write writes len(p) bytes from p to the underlying data stream.
func (s Stream) Write(p []byte) (int, error) {
	return s.out.Write(p)
}

// Close the underlying streams.
func (s Stream) Close() error {
	return errors.Join(s.in.Close(), s.out.Close())
}
