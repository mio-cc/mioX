package tool

import "io"

// sessionStream is the incremental stdin/stdout stream owned by an interactive
// process. Unix uses a real PTY; Windows may use pipes for line-oriented REPLs.
type sessionStream interface {
	io.Reader
	io.Writer
	io.Closer
}

// interactiveSessionSupported reports line-oriented interactive session
// support, independent of full terminal-emulation support.
func interactiveSessionSupported() bool {
	return ptySupported() || pipeSupported()
}
