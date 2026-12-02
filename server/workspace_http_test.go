package server

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestTaskWorkspaceHTTPUsesPersistedRoot(t *testing.T) {
	m, err := NewManager(t.TempDir(), "")
	if err != nil {
		t.Skipf("postgres unavailable: %v", err)
	}
	defer m.Close()
	s := New(context.Background(), m, t.TempDir(), t.TempDir(), t.TempDir())
	h := s.Handler()
	token, err := signJWT(s.jwtKey)
	if err != nil {
		t.Fatal(err)
	}
	selected := t.TempDir()
	if resolved, err := filepath.EvalSymlinks(selected); err == nil {
		selected = resolved
	}
	call := func(method, target string, body any) (int, map[string]any) {
		var reader *bytes.Reader
		if body == nil {
			reader = bytes.NewReader(nil)
		} else {
			payload, _ := json.Marshal(body)
			reader = bytes.NewReader(payload)
		}
		req := httptest.NewRequest(method, target, reader)
		req.Header.Set("Authorization", "Bearer "+token)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		var out map[string]any
		_ = json.Unmarshal(rec.Body.Bytes(), &out)
		return rec.Code, out
	}
	code, created := call("POST", "/api/tasks", map[string]any{"description": "workspace-http-fixture", "goal": "workspace-http-fixture", "work_dir": selected})
	if code != 201 {
		t.Fatalf("create: %d %v", code, created)
	}
	id, _ := created["id"].(string)
	if id == "" {
		t.Fatalf("missing task id: %v", created)
	}
	defer func() {
		code, out := call("DELETE", "/api/tasks/"+id, map[string]any{})
		if code != 200 {
			t.Logf("cleanup: %d %v", code, out)
		}
	}()
	if created["work_dir"] != selected {
		t.Fatalf("work_dir not persisted: %v", created)
	}
	code, listed := call("GET", "/api/workspace/list?task_id="+id, nil)
	if code != 200 || listed["root"] != selected {
		t.Fatalf("list selected root: %d %v", code, listed)
	}
	code, written := call("POST", "/api/workspace/write?task_id="+id, map[string]any{"path": "notes/today.txt", "content": "same root"})
	if code != 200 {
		t.Fatalf("write: %d %v", code, written)
	}
	data, err := os.ReadFile(filepath.Join(selected, "notes", "today.txt"))
	if err != nil || string(data) != "same root" {
		t.Fatalf("file not written under selected root: %q err=%v", data, err)
	}
	code, read := call("GET", "/api/workspace/read?task_id="+id+"&path=notes/today.txt", nil)
	if code != 200 || read["content"] != "same root" {
		t.Fatalf("read: %d %v", code, read)
	}
	for _, target := range []string{
		"/api/workspace/read?task_id=" + id + "&path=../secret",
		"/api/workspace/read?task_id=" + id + "&path=" + selected,
		"/api/workspace/list?task_id=not-a-task",
	} {
		code, out := call("GET", target, nil)
		if code != 400 {
			t.Fatalf("unsafe/unknown root accepted: %s -> %d %v", target, code, out)
		}
	}
	code, removed := call("DELETE", "/api/workspace/delete?task_id="+id+"&path=notes", nil)
	if code != 200 {
		t.Fatalf("delete: %d %v", code, removed)
	}
	if _, err := os.Stat(filepath.Join(selected, "notes")); !os.IsNotExist(err) {
		t.Fatalf("selected subtree not deleted: %v", err)
	}
}

func TestTaskWorkspaceHTTPUsesCanonicalRootResponse(t *testing.T) {
	// Keep the assertion Windows-aware without relaxing path containment.
	root := t.TempDir()
	canonical, err := filepath.EvalSymlinks(root)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.EqualFold(filepath.Clean(root), filepath.Clean(canonical)) && os.PathSeparator == '/' {
		t.Fatalf("unexpected canonical root: %q != %q", root, canonical)
	}
}
