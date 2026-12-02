//go:build windows

package tool

import (
	"strings"
	"testing"
	"time"
)

func TestWindowsInteractiveSessionPipe(t *testing.T) {
	m, err := NewManager("test-windows-pipe")
	if err != nil {
		t.Fatal(err)
	}
	defer m.Cleanup()
	s, err := m.openSession("cmd /d /s /c \"more\"", "", nil, 24, 80, "hands-free", nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.ptmx.Write([]byte("pipe-session-proof\r\n")); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		out, _, _ := s.readSince(0, 0, 8192, true)
		if strings.Contains(out, "pipe-session-proof") {
			s.kill()
			return
		}
		time.Sleep(30 * time.Millisecond)
	}
	s.kill()
	t.Fatal("pipe-backed interactive session did not echo stdin")
}
