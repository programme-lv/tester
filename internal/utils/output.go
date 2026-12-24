package utils

import (
	"errors"
	"io"
	"strings"
)

const (
	// MaxStdoutBytes is above the 50 MiB limit for test files, so no correct
	// answer reaches it. Without it, a print left in a loop fills the memory of
	// the tester and takes down every queued submission with it.
	MaxStdoutBytes = 64 << 20
	// MaxStderrBytes only has to keep a compiler message or a stack trace.
	MaxStderrBytes = 1 << 20
)

// ErrOutputLimit is returned by OutputBuffer when it is full.
var ErrOutputLimit = errors.New("output limit exceeded")

// ReadStdout reads up to limit bytes. A program that prints more gets a broken
// pipe, which normally ends it with SIGPIPE.
func ReadStdout(r io.ReadCloser, limit int64) ([]byte, error) {
	data, err := io.ReadAll(io.LimitReader(r, limit))
	if err == nil && int64(len(data)) == limit {
		_ = r.Close()
	}
	return data, err
}

// ReadStderr keeps the first limit bytes and reads the rest without storing
// it, because stderr must not stop the solution of an interactive task.
func ReadStderr(r io.Reader, limit int64) ([]byte, error) {
	data, err := io.ReadAll(io.LimitReader(r, limit))
	if err != nil {
		return data, err
	}
	_, err = io.Copy(io.Discard, r)
	return data, err
}

// OutputBuffer collects text up to MaxStdoutBytes and then fails the write.
type OutputBuffer struct {
	text strings.Builder
}

func (b *OutputBuffer) Write(p []byte) (int, error) {
	if b.text.Len()+len(p) > MaxStdoutBytes {
		return 0, ErrOutputLimit
	}
	return b.text.Write(p)
}

func (b *OutputBuffer) String() string { return b.text.String() }
