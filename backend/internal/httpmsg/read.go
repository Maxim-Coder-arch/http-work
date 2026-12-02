package httpmsg

import (
	"bytes"
	"errors"
	"io"
	"strconv"
	"strings"
)

var (
	ErrHeadTooLarge         = errors.New("httpmsg: header block is too large")
	ErrMalformedStartLine   = errors.New("httpmsg: malformed start line")
	ErrMalformedHeader      = errors.New("httpmsg: malformed header")
	ErrInvalidStatusCode    = errors.New("httpmsg: invalid status code")
	ErrInvalidContentLength = errors.New("httpmsg: invalid content length")
)

const maxHeadSize = 64 << 10

var headSeparator = []byte(CRLF + CRLF)

func ReadHead(r io.Reader) ([]byte, []byte, error) {
	buffer := make([]byte, 0, 4096)
	chunk := make([]byte, 4096)

	for {
		n, err := r.Read(chunk)
		if n > 0 {
			buffer = append(buffer, chunk[:n]...)

			if index := bytes.Index(buffer, headSeparator); index >= 0 {
				return buffer[:index], buffer[index+len(headSeparator):], nil
			}
			if len(buffer) > maxHeadSize {
				return nil, nil, ErrHeadTooLarge
			}
		}

		if err != nil {
			if errors.Is(err, io.EOF) {
				return nil, nil, io.ErrUnexpectedEOF
			}

			return nil, nil, err
		}
	}
}

func ParseRequestHead(head []byte) (*Request, error) {
	lines := strings.Split(string(head), CRLF)
	if len(lines) == 0 || strings.TrimSpace(lines[0]) == "" {
		return nil, ErrMalformedStartLine
	}

	fields := strings.Fields(lines[0])
	if len(fields) != 3 {
		return nil, ErrMalformedStartLine
	}

	method, target, version := fields[0], fields[1], fields[2]
	if !strings.HasPrefix(version, "HTTP/") {
		return nil, ErrMalformedStartLine
	}

	header, err := parseHeader(lines[1:])
	if err != nil {
		return nil, err
	}

	return &Request{
		Method:  method,
		Target:  target,
		Version: version,
		Header:  header,
	}, nil
}

func ParseResponseHead(head []byte) (*Response, error) {
	lines := strings.Split(string(head), CRLF)
	if len(lines) == 0 || strings.TrimSpace(lines[0]) == "" {
		return nil, ErrMalformedStartLine
	}

	fields := strings.SplitN(lines[0], " ", 3)
	if len(fields) < 2 {
		return nil, ErrMalformedStartLine
	}

	version := fields[0]
	if !strings.HasPrefix(version, "HTTP/") {
		return nil, ErrMalformedStartLine
	}

	status, err := strconv.Atoi(fields[1])
	if err != nil || status < 100 || status > 599 {
		return nil, ErrInvalidStatusCode
	}

	reason := ""
	if len(fields) == 3 {
		reason = strings.TrimSpace(fields[2])
	}

	header, err := parseHeader(lines[1:])
	if err != nil {
		return nil, err
	}

	return &Response{
		Version: version,
		Status:  status,
		Reason:  reason,
		Header:  header,
	}, nil
}

func ReadBody(r io.Reader, header Header, prefix []byte) ([]byte, error) {
	raw := strings.TrimSpace(header.Get("content-length"))
	if raw == "" {
		return readToEnd(r, prefix)
	}

	return readBody(r, raw, prefix)
}

func ReadRequestBody(r io.Reader, header Header, prefix []byte) ([]byte, error) {
	raw := strings.TrimSpace(header.Get("content-length"))
	if raw == "" {
		return []byte{}, nil
	}

	return readBody(r, raw, prefix)
}

func readBody(r io.Reader, raw string, prefix []byte) ([]byte, error) {
	length, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || length < 0 {
		return nil, ErrInvalidContentLength
	}

	body := bytes.NewBuffer(make([]byte, 0, int(min(length, 1<<20))))
	body.Write(prefix)

	if int64(body.Len()) < length {
		if _, err := io.CopyN(body, r, length-int64(body.Len())); err != nil {
			return nil, err
		}
	}

	data := body.Bytes()
	if int64(len(data)) > length {
		data = data[:length]
	}

	return data, nil
}

func parseHeader(lines []string) (Header, error) {
	header := Header{}

	for _, line := range lines {
		if line == "" {
			continue
		}

		index := strings.IndexByte(line, ':')
		if index <= 0 {
			return nil, ErrMalformedHeader
		}

		name := strings.TrimSpace(line[:index])
		if name == "" || strings.ContainsAny(name, " \t") {
			return nil, ErrMalformedHeader
		}

		value := strings.TrimSpace(line[index+1:])
		header.Add(name, value)
	}

	return header, nil
}

func readToEnd(r io.Reader, prefix []byte) ([]byte, error) {
	body := bytes.NewBuffer(append([]byte(nil), prefix...))
	if _, err := io.Copy(body, r); err != nil {
		return nil, err
	}

	return body.Bytes(), nil
}
