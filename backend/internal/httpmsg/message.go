package httpmsg

import (
	"fmt"
	"io"
	"sort"
	"strconv"
	"strings"
)

const (
	Version11 = "HTTP/1.1"
	CRLF      = "\r\n"
)

type Header map[string][]string

func (h Header) Get(name string) string {
	values := h[strings.ToLower(name)]
	if len(values) == 0 {
		return ""
	}

	return values[0]
}

func (h Header) Values(name string) []string {
	return h[strings.ToLower(name)]
}

func (h Header) Add(name, value string) {
	key := strings.ToLower(name)
	h[key] = append(h[key], value)
}

func (h Header) Set(name, value string) {
	h[strings.ToLower(name)] = []string{value}
}

func (h Header) Names() []string {
	names := make([]string, 0, len(h))
	for name := range h {
		names = append(names, name)
	}
	sort.Strings(names)

	return names
}

func (h Header) Clone() Header {
	clone := make(Header, len(h))
	for name, values := range h {
		clone[name] = append([]string(nil), values...)
	}

	return clone
}

func (h Header) writeTo(w io.Writer) error {
	for _, name := range h.Names() {
		for _, value := range h[name] {
			if _, err := fmt.Fprintf(w, "%s: %s%s", name, value, CRLF); err != nil {
				return err
			}
		}
	}

	return nil
}

type Request struct {
	Method  string
	Target  string
	Version string
	Header  Header
	Body    []byte
}

func NewRequest(method, target string) *Request {
	return &Request{
		Method:  method,
		Target:  target,
		Version: Version11,
		Header:  Header{},
	}
}

func (r *Request) Write(w io.Writer) error {
	version := r.Version
	if version == "" {
		version = Version11
	}

	if _, err := fmt.Fprintf(w, "%s %s %s%s", r.Method, r.Target, version, CRLF); err != nil {
		return err
	}
	if err := r.Header.writeTo(w); err != nil {
		return err
	}
	if _, err := io.WriteString(w, CRLF); err != nil {
		return err
	}

	_, err := w.Write(r.Body)

	return err
}

type Response struct {
	Version string
	Status  int
	Reason  string
	Header  Header
	Body    []byte
}

func NewResponse(status int, body []byte) *Response {
	header := Header{}
	header.Set("content-length", strconv.Itoa(len(body)))

	return &Response{
		Version: Version11,
		Status:  status,
		Reason:  StatusText(status),
		Header:  header,
		Body:    body,
	}
}

func (r *Response) Write(w io.Writer) error {
	version := r.Version
	if version == "" {
		version = Version11
	}
	reason := r.Reason
	if reason == "" {
		reason = StatusText(r.Status)
	}

	if _, err := fmt.Fprintf(w, "%s %d %s%s", version, r.Status, reason, CRLF); err != nil {
		return err
	}
	if err := r.Header.writeTo(w); err != nil {
		return err
	}
	if _, err := io.WriteString(w, CRLF); err != nil {
		return err
	}

	_, err := w.Write(r.Body)

	return err
}
