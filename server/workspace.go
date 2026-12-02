package server

import (
	"bytes"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"unicode/utf8"
)

// Workspace file manager. Clients select a server-resolved task root or the
// global artifact root, then supply only relative paths. Absolute roots never
// come from file-operation request parameters.

const (
	maxWorkspaceRead   = 2 << 20
	maxWorkspaceUpload = 512 << 20
)

type wsLocation struct {
	root string
	abs  string
	rel  string
}

func wsProtectedMutation(rel string) bool {
	parts := strings.Split(strings.ToLower(filepath.ToSlash(rel)), "/")
	for _, part := range parts {
		switch part {
		case ".git", ".svn", ".hg", "node_modules":
			return true
		}
	}
	base := parts[len(parts)-1]
	return base == "jwt.key" || base == ".env" || strings.HasPrefix(base, ".env.") && base != ".env.example"
}

// wsRoot resolves the persisted task workspace. The global root remains the
// default for compatibility with existing clients.
func (s *Server) wsRoot(r *http.Request) (string, bool) {
	taskID := strings.TrimSpace(r.URL.Query().Get("task_id"))
	if taskID == "" {
		return filepath.Clean(s.m.dir), true
	}
	t, ok := s.m.Task(taskID)
	if !ok {
		return "", false
	}
	if t.WorkDir != "" {
		return filepath.Clean(t.WorkDir), true
	}
	root := filepath.Join(s.m.dir, "tasks", t.ID)
	if err := os.MkdirAll(root, 0o755); err != nil {
		return "", false
	}
	return root, true
}

// wsResolve confines a path to its root and rejects symlink/reparse-point
// traversal below that root. The selected root itself may be a link chosen by
// the user; it is canonicalized before descendants are checked.
func wsResolveIn(root, rel string) (wsLocation, bool) {
	canonicalRoot, err := filepath.EvalSymlinks(root)
	if err != nil {
		return wsLocation{}, false
	}
	canonicalRoot = filepath.Clean(canonicalRoot)
	rel = strings.TrimSpace(rel)
	if rel == "" || rel == "." {
		return wsLocation{root: canonicalRoot, abs: canonicalRoot}, true
	}
	if filepath.IsAbs(rel) || filepath.VolumeName(rel) != "" || strings.HasPrefix(rel, "/") || strings.HasPrefix(rel, `\`) {
		return wsLocation{}, false
	}
	clean := filepath.Clean(filepath.FromSlash(rel))
	if clean == ".." || strings.HasPrefix(clean, ".."+string(os.PathSeparator)) {
		return wsLocation{}, false
	}
	abs := filepath.Join(canonicalRoot, clean)
	if abs != canonicalRoot && !strings.HasPrefix(abs, canonicalRoot+string(os.PathSeparator)) {
		return wsLocation{}, false
	}
	// Check every existing component, including the leaf. A missing leaf is OK
	// for write/mkdir, but all of its existing parents must still be real dirs.
	current := canonicalRoot
	for _, part := range strings.Split(clean, string(os.PathSeparator)) {
		current = filepath.Join(current, part)
		info, statErr := os.Lstat(current)
		if statErr != nil {
			if os.IsNotExist(statErr) {
				break
			}
			return wsLocation{}, false
		}
		if info.Mode()&os.ModeSymlink != 0 {
			return wsLocation{}, false
		}
	}
	relOut, err := filepath.Rel(canonicalRoot, abs)
	if err != nil {
		return wsLocation{}, false
	}
	return wsLocation{root: canonicalRoot, abs: abs, rel: filepath.ToSlash(relOut)}, true
}

func (s *Server) wsResolve(r *http.Request, rel string) (wsLocation, bool) {
	root, ok := s.wsRoot(r)
	if !ok {
		return wsLocation{}, false
	}
	return wsResolveIn(root, rel)
}

func wsResponse(loc wsLocation) map[string]any {
	return map[string]any{"path": loc.rel, "root": loc.root}
}

type wsEntry struct {
	Name      string `json:"name"`
	Path      string `json:"path"`
	Dir       bool   `json:"dir"`
	Protected bool   `json:"protected,omitempty"`
	Size      int64  `json:"size"`
	MTime     int64  `json:"mtime"`
}

func (s *Server) wsList(w http.ResponseWriter, r *http.Request) {
	loc, ok := s.wsResolve(r, r.URL.Query().Get("path"))
	if !ok {
		writeErr(w, 400, "非法路径、任务不存在或目录不可访问")
		return
	}
	fi, err := os.Stat(loc.abs)
	if err != nil {
		writeErr(w, 404, "路径不存在")
		return
	}
	if !fi.IsDir() {
		writeErr(w, 400, "不是目录")
		return
	}
	ents, err := os.ReadDir(loc.abs)
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	out := make([]wsEntry, 0, len(ents))
	for _, e := range ents {
		info, err := e.Info()
		if err != nil {
			continue
		}
		child, valid := wsResolveIn(loc.root, filepath.Join(loc.rel, e.Name()))
		if !valid {
			continue
		}
		out = append(out, wsEntry{Name: e.Name(), Path: child.rel, Dir: e.IsDir(), Protected: wsProtectedMutation(child.rel), Size: info.Size(), MTime: info.ModTime().UnixMilli()})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Dir != out[j].Dir {
			return out[i].Dir
		}
		return strings.ToLower(out[i].Name) < strings.ToLower(out[j].Name)
	})
	resp := wsResponse(loc)
	resp["entries"] = out
	writeJSON(w, 200, resp)
}

func (s *Server) wsRead(w http.ResponseWriter, r *http.Request) {
	loc, ok := s.wsResolve(r, r.URL.Query().Get("path"))
	if !ok {
		writeErr(w, 400, "非法路径、任务不存在或目录不可访问")
		return
	}
	fi, err := os.Stat(loc.abs)
	if err != nil {
		writeErr(w, 404, "文件不存在")
		return
	}
	if fi.IsDir() {
		writeErr(w, 400, "是目录，不能作为文件读取")
		return
	}
	resp := wsResponse(loc)
	resp["protected"] = wsProtectedMutation(loc.rel)
	resp["size"] = fi.Size()
	if fi.Size() > maxWorkspaceRead {
		resp["too_large"] = true
		resp["binary"] = true
		writeJSON(w, 200, resp)
		return
	}
	data, err := os.ReadFile(loc.abs)
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	if bytes.IndexByte(data, 0) >= 0 || !utf8.Valid(data) {
		resp["binary"] = true
		writeJSON(w, 200, resp)
		return
	}
	resp["binary"] = false
	resp["content"] = string(data)
	writeJSON(w, 200, resp)
}

func (s *Server) wsWrite(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Path    string `json:"path"`
		Content string `json:"content"`
	}
	if err := decode(r, &req); err != nil {
		writeErr(w, 400, err.Error())
		return
	}
	loc, ok := s.wsResolve(r, req.Path)
	if !ok || loc.abs == loc.root || wsProtectedMutation(loc.rel) {
		writeErr(w, 400, "该路径受保护，不能在文件管理器中修改")
		return
	}
	if fi, err := os.Stat(loc.abs); err == nil && fi.IsDir() {
		writeErr(w, 400, "目标是目录")
		return
	}
	if err := os.MkdirAll(filepath.Dir(loc.abs), 0o755); err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	if err := os.WriteFile(loc.abs, []byte(req.Content), 0o644); err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	resp := wsResponse(loc)
	resp["ok"] = true
	writeJSON(w, 200, resp)
}

func (s *Server) wsMkdir(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Path string `json:"path"`
	}
	if err := decode(r, &req); err != nil {
		writeErr(w, 400, err.Error())
		return
	}
	loc, ok := s.wsResolve(r, req.Path)
	if !ok || loc.abs == loc.root || wsProtectedMutation(loc.rel) {
		writeErr(w, 400, "该路径受保护，不能在文件管理器中修改")
		return
	}
	if err := os.MkdirAll(loc.abs, 0o755); err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	resp := wsResponse(loc)
	resp["ok"] = true
	writeJSON(w, 200, resp)
}

func (s *Server) wsDelete(w http.ResponseWriter, r *http.Request) {
	loc, ok := s.wsResolve(r, r.URL.Query().Get("path"))
	if !ok || loc.abs == loc.root || wsProtectedMutation(loc.rel) {
		writeErr(w, 400, "该路径受保护，不能在文件管理器中修改")
		return
	}
	if _, err := os.Lstat(loc.abs); err != nil {
		writeErr(w, 404, "路径不存在")
		return
	}
	if err := os.RemoveAll(loc.abs); err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	writeJSON(w, 200, map[string]any{"ok": true})
}

func (s *Server) wsDownload(w http.ResponseWriter, r *http.Request) {
	loc, ok := s.wsResolve(r, r.URL.Query().Get("path"))
	if !ok {
		writeErr(w, 400, "非法路径、任务不存在或目录不可访问")
		return
	}
	fi, err := os.Stat(loc.abs)
	if err != nil || fi.IsDir() {
		writeErr(w, 404, "文件不存在")
		return
	}
	name := filepath.Base(loc.abs)
	w.Header().Set("Content-Disposition", "attachment; filename=\""+sanitizeFilename(name)+"\"; filename*=UTF-8''"+url.PathEscape(name))
	http.ServeFile(w, r, loc.abs)
}

func (s *Server) wsUpload(w http.ResponseWriter, r *http.Request) {
	loc, ok := s.wsResolve(r, r.URL.Query().Get("path"))
	if !ok {
		writeErr(w, 400, "非法路径、任务不存在或目录不可访问")
		return
	}
	if fi, err := os.Stat(loc.abs); err != nil || !fi.IsDir() {
		writeErr(w, 400, "目标目录不存在")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxWorkspaceUpload)
	if err := r.ParseMultipartForm(32 << 20); err != nil {
		writeErr(w, 400, "解析上传失败或超出大小限制："+err.Error())
		return
	}
	files := r.MultipartForm.File["file"]
	if len(files) == 0 {
		writeErr(w, 400, "缺少上传文件(表单字段 file)")
		return
	}
	saved := 0
	for _, hdr := range files {
		name := filepath.Base(hdr.Filename)
		if name == "" || name == "." || name == ".." {
			continue
		}
		dest, valid := wsResolveIn(loc.root, filepath.Join(loc.rel, name))
		if !valid || wsProtectedMutation(dest.rel) {
			continue
		}
		if err := saveUpload(hdr, dest.abs); err != nil {
			writeErr(w, 500, err.Error())
			return
		}
		saved++
	}
	writeJSON(w, 200, map[string]any{"uploaded": saved})
}

func saveUpload(hdr *multipart.FileHeader, dest string) error {
	src, err := hdr.Open()
	if err != nil {
		return err
	}
	defer src.Close()
	out, err := os.Create(dest)
	if err != nil {
		return err
	}
	defer out.Close()
	_, err = io.Copy(out, src)
	return err
}

func sanitizeFilename(name string) string {
	name = strings.ReplaceAll(name, "\"", "")
	name = strings.ReplaceAll(name, "\\", "")
	name = strings.ReplaceAll(name, "\n", "")
	name = strings.ReplaceAll(name, "\r", "")
	return name
}
