//go:build windows

package tool

import (
	"io"
	"os"
	"os/exec"
	"sync"
)

// windowsSessionPipe preserves the incremental stream used by interactive
// sessions. It is not a console PTY: full-screen console applications still
// need ConPTY, but REPLs and line-oriented programs can exchange stdin/stdout.
type windowsSessionPipe struct {
	io.Reader
	io.Writer
	closer io.Closer
	once   sync.Once
}

func (p *windowsSessionPipe) Close() error {
	var err error
	p.once.Do(func() { err = p.closer.Close() })
	return err
}

// startPTY starts a pipe-backed interactive process on Windows. The shared
// session manager only requires an incremental read/write/close stream.
func startPTY(cmd *exec.Cmd, _, _ int) (*os.File, error) {
	return nil, errPipeSessionRequiresFile
}

func ptySupported() bool { return false }

// pipeSupported reports whether line-oriented interactive sessions are
// available. Full terminal emulation remains a separate platform capability.
func pipeSupported() bool { return true }

func startSessionPipe(cmd *exec.Cmd) (sessionStream, error) {
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	cmd.Stderr = cmd.Stdout
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	return &windowsSessionPipe{Reader: stdout, Writer: stdin, closer: stdin}, nil
}

// Kept for source compatibility with the PTY-only helper signature; the shared
// session manager uses startSessionPipe on Windows instead.
var errPipeSessionRequiresFile = os.ErrInvalid
