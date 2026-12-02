package server

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func samePath(a, b string) bool {
	for _, path := range []*string{&a, &b} {
		if resolved, err := filepath.EvalSymlinks(*path); err == nil {
			*path = resolved
		}
		if runtime.GOOS == "windows" && strings.HasPrefix(*path, `\\?\`) {
			*path = strings.TrimPrefix(*path, `\\?\`)
		}
	}
	if runtime.GOOS == "windows" {
		return strings.EqualFold(filepath.Clean(a), filepath.Clean(b))
	}
	return a == b
}

func TestWorkspaceProtectedMutations(t *testing.T) {
	for _, rel := range []string{".git", ".git/config", "nested/.svn/entries", "node_modules/pkg", ".env", ".env.local", "jwt.key"} {
		if !wsProtectedMutation(rel) {
			t.Errorf("expected protected mutation: %q", rel)
		}
	}
	for _, rel := range []string{"README.md", "src/.gitignore", ".env.example", "git/file.txt"} {
		if wsProtectedMutation(rel) {
			t.Errorf("ordinary project path was protected: %q", rel)
		}
	}
}

func TestWorkspaceResolveConfinesRelativePaths(t *testing.T) {
	root := t.TempDir()
	for _, rel := range []string{"notes/today.txt", "中文 目录/file name.txt", "./safe.txt"} {
		loc, ok := wsResolveIn(root, rel)
		if !ok || !samePath(loc.root, root) || loc.rel == "" {
			t.Fatalf("resolve %q: root=%q loc.root=%q rel=%q ok=%v", rel, root, loc.root, loc.rel, ok)
		}
	}
	for _, rel := range []string{"../secret", "a/../../secret", "/etc/passwd", `C:\secret`, `C:/secret`} {
		if _, ok := wsResolveIn(root, rel); ok {
			t.Fatalf("path escaped workspace: %q", rel)
		}
	}
	loc, ok := wsResolveIn(root, "")
	if !ok || !samePath(loc.abs, root) || loc.rel != "" {
		t.Fatalf("root resolution: %+v ok=%v", loc, ok)
	}
}

func TestWorkspaceResolveRejectsSymlinkEscape(t *testing.T) {
	root := t.TempDir()
	outside := t.TempDir()
	if err := os.WriteFile(filepath.Join(outside, "secret.txt"), []byte("secret"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(root, "escape")); err != nil {
		t.Skipf("symlink unavailable on this host: %v", err)
	}
	for _, rel := range []string{"escape", "escape/secret.txt", "escape/new.txt"} {
		if _, ok := wsResolveIn(root, rel); ok {
			t.Fatalf("symlink escaped workspace: %q", rel)
		}
	}
}

func TestWorkspaceResolveAllowsCanonicalSelectedRoot(t *testing.T) {
	parent := t.TempDir()
	actual := filepath.Join(parent, "actual")
	if err := os.Mkdir(actual, 0o755); err != nil {
		t.Fatal(err)
	}
	if resolved, err := filepath.EvalSymlinks(actual); err == nil {
		actual = resolved
	}
	selected := filepath.Join(parent, "selected")
	if err := os.Symlink(actual, selected); err != nil {
		t.Skipf("symlink unavailable on this host: %v", err)
	}
	loc, ok := wsResolveIn(selected, "file.txt")
	if !ok || !samePath(loc.root, actual) || !samePath(loc.abs, filepath.Join(actual, "file.txt")) {
		t.Fatalf("selected root was not canonicalized: actual=%q root=%q abs=%q ok=%v", actual, loc.root, loc.abs, ok)
	}
}
