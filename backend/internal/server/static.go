package server

import (
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"http-work/internal/httpmsg"
)

var contentTypes = map[string]string{
	".html": "text/html; charset=utf-8",
	".txt":  "text/plain; charset=utf-8",
	".css":  "text/css",
	".png":  "image/png",
	".jpg":  "image/jpeg",
}

func (s *Server) serveStatic(target string) *httpmsg.Response {
	path, err := url.PathUnescape(cleanTarget(target))
	if err != nil {
		return s.errorResponse(400, "Некорректная кодировка пути.")
	}

	if path == "" || path == "/" {
		path = "/index.html"
	}
	if strings.ContainsRune(path, 0) {
		return s.notFound(path)
	}

	full, ok := s.resolve(path)
	if !ok {
		return s.notFound(path)
	}

	info, err := os.Stat(full)
	if err != nil || info.IsDir() {
		return s.notFound(path)
	}

	body, err := os.ReadFile(full)
	if err != nil {
		return s.notFound(path)
	}

	response := httpmsg.NewResponse(200, body)
	response.Header.Set("content-type", contentType(full))

	return response
}

func (s *Server) resolve(path string) (string, bool) {
	full := filepath.Join(s.root, filepath.FromSlash(strings.TrimPrefix(path, "/")))

	absolute, err := filepath.Abs(full)
	if err != nil {
		return "", false
	}

	relative, err := filepath.Rel(s.root, absolute)
	if err != nil {
		return "", false
	}
	if relative == ".." || strings.HasPrefix(relative, ".."+string(os.PathSeparator)) {
		return "", false
	}

	return absolute, true
}

func contentType(name string) string {
	if value, ok := contentTypes[strings.ToLower(filepath.Ext(name))]; ok {
		return value
	}

	return "application/octet-stream"
}

func cleanTarget(target string) string {
	if index := strings.IndexByte(target, '?'); index >= 0 {
		return target[:index]
	}

	return target
}
