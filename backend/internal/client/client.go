package client

import (
	"bytes"
	"net"
	"net/url"
	"strconv"
	"time"

	"http-work/internal/httpmsg"
)

const defaultTimeout = 5 * time.Second

type Client struct {
	Timeout time.Duration
}

type Request struct {
	Method string
	Host   string
	Port   int
	Target string
	Header httpmsg.Header
	Body   []byte
}

func (c Client) Do(req Request) (*httpmsg.Response, error) {
	raw, err := buildRequest(req)
	if err != nil {
		return nil, err
	}

	conn, err := c.dial(req.Host, req.Port)
	if err != nil {
		return nil, err
	}
	defer conn.Close()

	if timeout := c.timeout(); timeout > 0 {
		if err := conn.SetDeadline(time.Now().Add(timeout)); err != nil {
			return nil, err
		}
	}

	if _, err := conn.Write(raw); err != nil {
		return nil, err
	}

	head, rest, err := httpmsg.ReadHead(conn)
	if err != nil {
		return nil, err
	}

	response, err := httpmsg.ParseResponseHead(head)
	if err != nil {
		return nil, err
	}

	body, err := httpmsg.ReadBody(conn, response.Header, rest)
	if err != nil {
		return nil, err
	}
	response.Body = body

	return response, nil
}

func (c Client) Get(host string, port int, target string) (*httpmsg.Response, error) {
	return c.Do(Request{Method: "GET", Host: host, Port: port, Target: target})
}

func (c Client) PostForm(host string, port int, target string, values url.Values) (*httpmsg.Response, error) {
	header := httpmsg.Header{}
	header.Set("content-type", "application/x-www-form-urlencoded")

	return c.Do(Request{
		Method: "POST",
		Host:   host,
		Port:   port,
		Target: target,
		Header: header,
		Body:   []byte(values.Encode()),
	})
}

func (c Client) dial(host string, port int) (net.Conn, error) {
	dialer := net.Dialer{Timeout: c.timeout()}

	return dialer.Dial("tcp", net.JoinHostPort(host, strconv.Itoa(port)))
}

func (c Client) timeout() time.Duration {
	if c.Timeout <= 0 {
		return defaultTimeout
	}

	return c.Timeout
}

func buildRequest(req Request) ([]byte, error) {
	header := req.Header.Clone()
	if header == nil {
		header = httpmsg.Header{}
	}

	if header.Get("host") == "" {
		header.Set("host", net.JoinHostPort(req.Host, strconv.Itoa(req.Port)))
	}
	if header.Get("connection") == "" {
		header.Set("connection", "close")
	}
	if len(req.Body) > 0 && header.Get("content-length") == "" {
		header.Set("content-length", strconv.Itoa(len(req.Body)))
	}

	message := httpmsg.Request{
		Method:  req.Method,
		Target:  req.Target,
		Version: httpmsg.Version11,
		Header:  header,
		Body:    req.Body,
	}

	var buffer bytes.Buffer
	if err := message.Write(&buffer); err != nil {
		return nil, err
	}

	return buffer.Bytes(), nil
}
