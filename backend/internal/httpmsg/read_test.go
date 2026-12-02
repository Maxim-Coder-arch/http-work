package httpmsg_test

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"
	"testing/iotest"

	"http-work/internal/httpmsg"
)

func TestParseRequestHead(t *testing.T) {
	head := []byte("GET /index.html?x=1 HTTP/1.1\r\nHost: 127.0.0.1:8000\r\nConnection: close\r\n")

	request, err := httpmsg.ParseRequestHead(head)
	if err != nil {
		t.Fatalf("parse request: %v", err)
	}

	if request.Method != "GET" {
		t.Errorf("method = %q, want GET", request.Method)
	}
	if request.Target != "/index.html?x=1" {
		t.Errorf("target = %q", request.Target)
	}
	if request.Version != "HTTP/1.1" {
		t.Errorf("version = %q", request.Version)
	}
	if got := request.Header.Get("host"); got != "127.0.0.1:8000" {
		t.Errorf("host = %q", got)
	}
	if got := request.Header.Get("Connection"); got != "close" {
		t.Errorf("connection = %q", got)
	}
}

func TestParseResponseHead(t *testing.T) {
	head := []byte("HTTP/1.1 404 Not Found\r\nContent-Type: text/plain\r\nContent-Length: 12\r\n")

	response, err := httpmsg.ParseResponseHead(head)
	if err != nil {
		t.Fatalf("parse response: %v", err)
	}

	if response.Status != 404 {
		t.Errorf("status = %d, want 404", response.Status)
	}
	if response.Reason != "Not Found" {
		t.Errorf("reason = %q", response.Reason)
	}
	if got := response.Header.Get("content-type"); got != "text/plain" {
		t.Errorf("content-type = %q", got)
	}
	if got := response.Header.Get("content-length"); got != "12" {
		t.Errorf("content-length = %q", got)
	}
}

func TestParseMalformedStartLine(t *testing.T) {
	for _, head := range []string{
		"",
		"GET /",
		"GET / SPDY/1.1",
		"HTTP/1.1 OK OK",
	} {
		if _, err := httpmsg.ParseRequestHead([]byte(head)); err == nil {
			t.Errorf("ParseRequestHead(%q) returned no error", head)
		}
	}
}

func TestParseMalformedHeader(t *testing.T) {
	head := []byte("GET / HTTP/1.1\r\nBrokenHeader\r\n")

	if _, err := httpmsg.ParseRequestHead(head); !errors.Is(err, httpmsg.ErrMalformedHeader) {
		t.Fatalf("err = %v, want ErrMalformedHeader", err)
	}
}

func TestReadHeadFragmented(t *testing.T) {
	raw := "POST /submit HTTP/1.1\r\nHost: 127.0.0.1\r\nContent-Length: 4\r\n\r\nbody"
	reader := iotest.OneByteReader(strings.NewReader(raw))

	head, rest, err := httpmsg.ReadHead(reader)
	if err != nil {
		t.Fatalf("read head: %v", err)
	}

	if !strings.Contains(string(head), "POST /submit HTTP/1.1") {
		t.Errorf("head = %q", head)
	}

	parsed, err := httpmsg.ParseRequestHead(head)
	if err != nil {
		t.Fatalf("parse head: %v", err)
	}

	body, err := httpmsg.ReadBody(reader, parsed.Header, rest)
	if err != nil {
		t.Fatalf("read body: %v", err)
	}

	if string(body) != "body" {
		t.Errorf("body = %q, want body", body)
	}
}

func TestReadHeadIncomplete(t *testing.T) {
	_, _, err := httpmsg.ReadHead(strings.NewReader("GET / HTTP/1.1\r\nHost: local"))

	if !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatalf("err = %v, want io.ErrUnexpectedEOF", err)
	}
}

func TestReadBodyByContentLength(t *testing.T) {
	header := httpmsg.Header{}
	header.Set("content-length", "10")

	body, err := httpmsg.ReadBody(strings.NewReader("world"), header, []byte("hello"))
	if err != nil {
		t.Fatalf("read body: %v", err)
	}

	if string(body) != "helloworld" {
		t.Errorf("body = %q, want helloworld", body)
	}
}

func TestReadBodyUntilClose(t *testing.T) {
	body, err := httpmsg.ReadBody(strings.NewReader("tail"), httpmsg.Header{}, []byte("head-"))
	if err != nil {
		t.Fatalf("read body: %v", err)
	}

	if string(body) != "head-tail" {
		t.Errorf("body = %q, want head-tail", body)
	}
}

func TestReadRequestBodyWithoutLength(t *testing.T) {
	body, err := httpmsg.ReadRequestBody(iotest.ErrReader(errors.New("must not read")), httpmsg.Header{}, nil)
	if err != nil {
		t.Fatalf("read request body: %v", err)
	}

	if len(body) != 0 {
		t.Errorf("body = %q, want empty", body)
	}
}

func TestInvalidContentLength(t *testing.T) {
	header := httpmsg.Header{}
	header.Set("content-length", "-5")

	_, err := httpmsg.ReadBody(strings.NewReader(""), header, nil)
	if !errors.Is(err, httpmsg.ErrInvalidContentLength) {
		t.Fatalf("err = %v, want ErrInvalidContentLength", err)
	}
}

func TestRequestRoundTrip(t *testing.T) {
	request := httpmsg.NewRequest("POST", "/submit")
	request.Header.Set("host", "127.0.0.1:8000")
	request.Header.Set("content-length", "11")
	request.Body = []byte("name=Anna&m")

	var buffer bytes.Buffer
	if err := request.Write(&buffer); err != nil {
		t.Fatalf("write request: %v", err)
	}

	head, rest, err := httpmsg.ReadHead(&buffer)
	if err != nil {
		t.Fatalf("read head: %v", err)
	}

	parsed, err := httpmsg.ParseRequestHead(head)
	if err != nil {
		t.Fatalf("parse head: %v", err)
	}

	if parsed.Method != "POST" || parsed.Target != "/submit" {
		t.Errorf("parsed = %s %s", parsed.Method, parsed.Target)
	}
	if string(rest) != "name=Anna&m" {
		t.Errorf("rest = %q", rest)
	}
}

func TestResponseRoundTrip(t *testing.T) {
	response := httpmsg.NewResponse(200, []byte("hello"))
	response.Header.Set("content-type", "text/plain")

	var buffer bytes.Buffer
	if err := response.Write(&buffer); err != nil {
		t.Fatalf("write response: %v", err)
	}

	head, rest, err := httpmsg.ReadHead(&buffer)
	if err != nil {
		t.Fatalf("read head: %v", err)
	}

	parsed, err := httpmsg.ParseResponseHead(head)
	if err != nil {
		t.Fatalf("parse head: %v", err)
	}

	if parsed.Status != 200 || parsed.Reason != "OK" {
		t.Errorf("status = %d %s", parsed.Status, parsed.Reason)
	}
	if parsed.Header.Get("content-length") != "5" {
		t.Errorf("content-length = %q", parsed.Header.Get("content-length"))
	}
	if string(rest) != "hello" {
		t.Errorf("rest = %q", rest)
	}
}
