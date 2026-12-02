package client_test

import (
	"net"
	"net/url"
	"strconv"
	"strings"
	"testing"
	"time"

	"http-work/internal/client"
	"http-work/internal/httpmsg"
)

func TestClientGet(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	t.Cleanup(func() { listener.Close() })

	requests := make(chan string, 1)
	go func() {
		conn, err := listener.Accept()
		if err != nil {
			return
		}
		defer conn.Close()

		head, _, err := httpmsg.ReadHead(conn)
		if err != nil {
			return
		}
		requests <- string(head)

		conn.Write([]byte("HTTP/1.1 200 OK\r\nContent-Type: text/plain\r\nContent-Length: 5\r\n\r\nhello"))
	}()

	port := listener.Addr().(*net.TCPAddr).Port
	httpClient := client.Client{Timeout: 2 * time.Second}

	response, err := httpClient.Get("127.0.0.1", port, "/index.html")
	if err != nil {
		t.Fatalf("get: %v", err)
	}

	if response.Status != 200 {
		t.Errorf("status = %d, want 200", response.Status)
	}
	if string(response.Body) != "hello" {
		t.Errorf("body = %q, want hello", response.Body)
	}
	if got := response.Header.Get("content-length"); got != "5" {
		t.Errorf("content-length = %q", got)
	}

	raw := <-requests
	if !strings.HasPrefix(raw, "GET /index.html HTTP/1.1\r\n") {
		t.Errorf("request line = %q", strings.SplitN(raw, "\r\n", 2)[0])
	}
	if !strings.Contains(raw, "host: 127.0.0.1:"+strconv.Itoa(port)) {
		t.Errorf("request has no host header: %q", raw)
	}
	if !strings.Contains(raw, "connection: close") {
		t.Errorf("request has no connection header: %q", raw)
	}
}

func TestClientPostForm(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	t.Cleanup(func() { listener.Close() })

	requests := make(chan string, 1)
	go func() {
		conn, err := listener.Accept()
		if err != nil {
			return
		}
		defer conn.Close()

		head, rest, err := httpmsg.ReadHead(conn)
		if err != nil {
			return
		}

		request, err := httpmsg.ParseRequestHead(head)
		if err != nil {
			return
		}

		body, err := httpmsg.ReadBody(conn, request.Header, rest)
		if err != nil {
			return
		}
		requests <- string(head) + "\r\n\r\n" + string(body)

		conn.Write([]byte("HTTP/1.1 200 OK\r\nContent-Length: 2\r\n\r\nok"))
	}()

	port := listener.Addr().(*net.TCPAddr).Port
	httpClient := client.Client{Timeout: 2 * time.Second}

	response, err := httpClient.PostForm("127.0.0.1", port, "/submit", url.Values{
		"name":    {"Anna"},
		"message": {"Hello"},
	})
	if err != nil {
		t.Fatalf("post form: %v", err)
	}

	if response.Status != 200 {
		t.Errorf("status = %d, want 200", response.Status)
	}

	raw := <-requests
	if !strings.HasPrefix(raw, "POST /submit HTTP/1.1") {
		t.Errorf("request line = %q", strings.SplitN(raw, "\r\n", 2)[0])
	}
	if !strings.Contains(raw, "content-type: application/x-www-form-urlencoded") {
		t.Errorf("request has no content-type: %q", raw)
	}
	if !strings.Contains(raw, "content-length: 23") {
		t.Errorf("request has no content-length: %q", raw)
	}
	if !strings.HasSuffix(raw, "message=Hello&name=Anna") {
		t.Errorf("body = %q", raw)
	}
}

func TestClientConnectionRefused(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}

	port := listener.Addr().(*net.TCPAddr).Port
	listener.Close()

	httpClient := client.Client{Timeout: 500 * time.Millisecond}
	if _, err := httpClient.Get("127.0.0.1", port, "/"); err == nil {
		t.Fatal("expected a connection error")
	}
}
