package server

import (
	"bytes"
	"io"
	"log"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"http-work/internal/client"
	"http-work/internal/httpmsg"
)

func TestServeStatic(t *testing.T) {
	srv, _ := newTestServer(t)

	cases := []struct {
		name        string
		target      string
		status      int
		contentType string
		contains    string
	}{
		{"root", "/", 200, "text/html; charset=utf-8", "Главная"},
		{"index", "/index.html", 200, "text/html; charset=utf-8", "Главная"},
		{"query", "/index.html?version=2", 200, "text/html; charset=utf-8", "Главная"},
		{"about", "/about.html", 200, "text/html; charset=utf-8", "О странице"},
		{"css", "/style.css", 200, "text/css", "body"},
		{"image", "/image.png", 200, "image/png", ""},
		{"missing", "/nofile.html", 404, "text/html; charset=utf-8", "Файл не найден"},
		{"unknown type", "/data.bin", 200, "application/octet-stream", ""},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			response := roundTrip(t, srv, rawRequest("GET", testCase.target))

			if response.Status != testCase.status {
				t.Fatalf("status = %d, want %d", response.Status, testCase.status)
			}
			if got := response.Header.Get("content-type"); got != testCase.contentType {
				t.Errorf("content-type = %q, want %q", got, testCase.contentType)
			}
			if got := response.Header.Get("content-length"); got != strconv.Itoa(len(response.Body)) {
				t.Errorf("content-length = %q, body length = %d", got, len(response.Body))
			}
			if testCase.contains != "" && !strings.Contains(string(response.Body), testCase.contains) {
				t.Errorf("body does not contain %q", testCase.contains)
			}
		})
	}
}

func TestTraversalIsRejected(t *testing.T) {
	srv, _ := newTestServer(t)

	for _, target := range []string{"/../secret.txt", "/%2e%2e/secret.txt", "/..%2fsecret.txt"} {
		response := roundTrip(t, srv, rawRequest("GET", target))

		if response.Status != 404 {
			t.Errorf("%s: status = %d, want 404", target, response.Status)
		}
		if strings.Contains(string(response.Body), "top secret") {
			t.Errorf("%s: server leaked a file outside the root", target)
		}
	}
}

func TestMethodNotAllowed(t *testing.T) {
	srv, _ := newTestServer(t)

	cases := []struct {
		method string
		target string
	}{
		{"POST", "/"},
		{"PUT", "/index.html"},
		{"DELETE", "/index.html"},
		{"PATCH", "/about.html"},
	}

	for _, testCase := range cases {
		t.Run(testCase.method, func(t *testing.T) {
			response := roundTrip(t, srv, rawRequest(testCase.method, testCase.target))

			if response.Status != 405 {
				t.Fatalf("status = %d, want 405", response.Status)
			}
			if got := response.Header.Get("allow"); got != "GET" {
				t.Errorf("allow = %q, want GET", got)
			}
		})
	}
}

func TestSubmitForm(t *testing.T) {
	srv, _ := newTestServer(t)

	body := url.Values{"name": {"Anna"}, "message": {"Hello world"}}.Encode()
	response := roundTrip(t, srv, rawPost("/submit", body))

	if response.Status != 200 {
		t.Fatalf("status = %d, want 200", response.Status)
	}
	if got := response.Header.Get("content-type"); got != "text/html; charset=utf-8" {
		t.Errorf("content-type = %q", got)
	}
	if !strings.Contains(string(response.Body), "Привет, Anna!") {
		t.Error("body has no greeting")
	}
	if !strings.Contains(string(response.Body), "Hello world") {
		t.Error("body has no message")
	}

	messages, err := os.ReadFile(srv.messagesPath)
	if err != nil {
		t.Fatalf("read messages: %v", err)
	}
	if !strings.Contains(string(messages), "Anna\tHello world") {
		t.Errorf("messages = %q", messages)
	}
}

func TestSubmitEscapesHTML(t *testing.T) {
	srv, _ := newTestServer(t)

	body := url.Values{
		"name":    {"<b>Anna</b>"},
		"message": {"<script>alert(1)</script>"},
	}.Encode()

	response := roundTrip(t, srv, rawPost("/submit", body))
	html := string(response.Body)

	if strings.Contains(html, "<script>alert(1)</script>") {
		t.Error("server did not escape the message")
	}
	if !strings.Contains(html, "&lt;script&gt;alert(1)&lt;/script&gt;") {
		t.Error("escaped message is missing")
	}
	if !strings.Contains(html, "&lt;b&gt;Anna&lt;/b&gt;") {
		t.Error("escaped name is missing")
	}
}

func TestSubmitDefaults(t *testing.T) {
	srv, _ := newTestServer(t)

	response := roundTrip(t, srv, rawPost("/submit", ""))

	if response.Status != 200 {
		t.Fatalf("status = %d, want 200", response.Status)
	}
	if !strings.Contains(string(response.Body), "гость") {
		t.Error("body has no default name")
	}
}

func TestBadRequest(t *testing.T) {
	srv, _ := newTestServer(t)

	for _, raw := range []string{"BROKEN\r\n\r\n", "GET /\r\n\r\n", "GET / HTTP/1.1\r\nNoColon\r\n\r\n"} {
		response := roundTrip(t, srv, raw)

		if response.Status != 400 {
			t.Errorf("%q: status = %d, want 400", raw, response.Status)
		}
	}
}

func TestLogLine(t *testing.T) {
	var logBuffer bytes.Buffer
	srv, _ := newTestServer(t)
	srv.logger = log.New(&logBuffer, "", 0)

	roundTrip(t, srv, rawRequest("GET", "/index.html"))

	if !strings.Contains(logBuffer.String(), "GET /index.html -> 200") {
		t.Errorf("log = %q", logBuffer.String())
	}
}

func TestClientServerIntegration(t *testing.T) {
	srv, _ := newTestServer(t)

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	t.Cleanup(func() { listener.Close() })

	go srv.Serve(listener)

	port := listener.Addr().(*net.TCPAddr).Port
	httpClient := client.Client{Timeout: 2 * time.Second}

	image, err := httpClient.Get("127.0.0.1", port, "/image.png")
	if err != nil {
		t.Fatalf("get image: %v", err)
	}
	if image.Status != 200 {
		t.Errorf("image status = %d", image.Status)
	}
	if got := image.Header.Get("content-length"); got != strconv.Itoa(len(image.Body)) {
		t.Errorf("content-length = %q, body = %d", got, len(image.Body))
	}

	missing, err := httpClient.Get("127.0.0.1", port, "/nofile.html")
	if err != nil {
		t.Fatalf("get missing file: %v", err)
	}
	if missing.Status != 404 {
		t.Errorf("missing status = %d, want 404", missing.Status)
	}

	notAllowed, err := httpClient.PostForm("127.0.0.1", port, "/", nil)
	if err != nil {
		t.Fatalf("post to root: %v", err)
	}
	if notAllowed.Status != 405 {
		t.Errorf("post status = %d, want 405", notAllowed.Status)
	}
	if got := notAllowed.Header.Get("allow"); got != "GET" {
		t.Errorf("allow = %q", got)
	}

	greeting, err := httpClient.PostForm("127.0.0.1", port, "/submit", url.Values{
		"name":    {"Anna"},
		"message": {"Hello"},
	})
	if err != nil {
		t.Fatalf("submit form: %v", err)
	}
	if greeting.Status != 200 {
		t.Errorf("submit status = %d, want 200", greeting.Status)
	}
	if !strings.Contains(string(greeting.Body), "Привет, Anna!") {
		t.Error("greeting body is missing")
	}
}

func newTestServer(t *testing.T) (*Server, string) {
	t.Helper()

	base := t.TempDir()
	root := filepath.Join(base, "site")

	files := map[string]string{
		"index.html": "<h1>Главная</h1>",
		"about.html": "<h1>О странице</h1>",
		"form.html":  "<form></form>",
		"style.css":  "body { color: red; }",
		"image.png":  "\x89PNG\r\n",
		"data.bin":   "\x00\x01\x02",
	}

	for name, content := range files {
		writeTestFile(t, filepath.Join(root, name), content)
	}
	writeTestFile(t, filepath.Join(base, "secret.txt"), "top secret")

	srv, err := New(Config{
		Root:         root,
		MessagesPath: filepath.Join(base, "messages.txt"),
		Timeout:      time.Second,
		Logger:       log.New(io.Discard, "", 0),
	})
	if err != nil {
		t.Fatalf("new server: %v", err)
	}

	return srv, base
}

func writeTestFile(t *testing.T, name, content string) {
	t.Helper()

	if err := os.MkdirAll(filepath.Dir(name), 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(name, []byte(content), 0o644); err != nil {
		t.Fatalf("write %s: %v", name, err)
	}
}

func rawRequest(method, target string) string {
	return method + " " + target + " HTTP/1.1\r\nHost: 127.0.0.1:8000\r\nConnection: close\r\n\r\n"
}

func rawPost(target, body string) string {
	return "POST " + target + " HTTP/1.1\r\nHost: 127.0.0.1:8000\r\n" +
		"Content-Type: application/x-www-form-urlencoded\r\n" +
		"Content-Length: " + strconv.Itoa(len(body)) + "\r\n" +
		"Connection: close\r\n\r\n" + body
}

func roundTrip(t *testing.T, srv *Server, raw string) *httpmsg.Response {
	t.Helper()

	clientConn, serverConn := net.Pipe()
	defer clientConn.Close()

	go srv.handleConn(serverConn)

	if _, err := io.WriteString(clientConn, raw); err != nil {
		t.Fatalf("write request: %v", err)
	}

	data, err := io.ReadAll(clientConn)
	if err != nil {
		t.Fatalf("read response: %v", err)
	}

	head, rest, err := httpmsg.ReadHead(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("read response head: %v", err)
	}

	response, err := httpmsg.ParseResponseHead(head)
	if err != nil {
		t.Fatalf("parse response head: %v", err)
	}

	body, err := httpmsg.ReadBody(bytes.NewReader(rest), response.Header, nil)
	if err != nil {
		t.Fatalf("read response body: %v", err)
	}
	response.Body = body

	return response
}
