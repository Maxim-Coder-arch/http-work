package server

import (
	"errors"
	"fmt"
	"html"
	"io"
	"log"
	"net"
	"os"
	"path/filepath"
	"time"

	"http-work/internal/httpmsg"
)

const (
	defaultTimeout = 5 * time.Second
	methodPost     = "POST"
	methodGet      = "GET"
)

type Config struct {
	Root         string
	MessagesPath string
	Timeout      time.Duration
	Logger       *log.Logger
}

type Server struct {
	root         string
	messagesPath string
	timeout      time.Duration
	logger       *log.Logger
}

func New(cfg Config) (*Server, error) {
	root, err := filepath.Abs(cfg.Root)
	if err != nil {
		return nil, err
	}

	info, err := os.Stat(root)
	if err != nil {
		return nil, err
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("server: %s is not a directory", root)
	}

	logger := cfg.Logger
	if logger == nil {
		logger = log.New(io.Discard, "", 0)
	}

	timeout := cfg.Timeout
	if timeout <= 0 {
		timeout = defaultTimeout
	}

	messagesPath := cfg.MessagesPath
	if messagesPath == "" {
		messagesPath = "messages.txt"
	}

	return &Server{
		root:         root,
		messagesPath: messagesPath,
		timeout:      timeout,
		logger:       logger,
	}, nil
}

func (s *Server) Root() string {
	return s.root
}

func (s *Server) ListenAndServe(addr string) error {
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}
	defer listener.Close()

	return s.Serve(listener)
}

func (s *Server) Serve(listener net.Listener) error {
	for {
		conn, err := listener.Accept()
		if err != nil {
			if errors.Is(err, net.ErrClosed) {
				return nil
			}

			return err
		}

		s.handleConn(conn)
	}
}

func (s *Server) handleConn(conn net.Conn) {
	defer conn.Close()

	remote := conn.RemoteAddr().String()
	method, target := "-", "-"
	status := 0

	defer func() {
		s.logger.Printf("%s %s %s -> %d", remote, method, target, status)
	}()

	if err := conn.SetDeadline(time.Now().Add(s.timeout)); err != nil {
		return
	}

	head, rest, err := httpmsg.ReadHead(conn)
	if err != nil {
		status = s.respond(conn, s.errorResponse(400, "Запрос оборвался до конца заголовков."))

		return
	}

	request, err := httpmsg.ParseRequestHead(head)
	if err != nil {
		status = s.respond(conn, s.errorResponse(400, "Не удалось разобрать строку запроса и заголовки."))

		return
	}

	method, target = request.Method, request.Target

	if request.Method == methodPost {
		body, err := httpmsg.ReadRequestBody(conn, request.Header, rest)
		if err != nil {
			status = s.respond(conn, s.errorResponse(400, "Не удалось прочитать тело запроса."))

			return
		}

		request.Body = body
	}

	status = s.respond(conn, s.route(request))
}

func (s *Server) route(request *httpmsg.Request) *httpmsg.Response {
	switch request.Method {
	case methodGet:
		return s.serveStatic(request.Target)

	case methodPost:
		if cleanTarget(request.Target) == "/submit" {
			return s.submit(request)
		}

		return methodNotAllowed()

	default:
		return methodNotAllowed()
	}
}

func (s *Server) respond(conn net.Conn, response *httpmsg.Response) int {
	if err := response.Write(conn); err != nil {
		s.logger.Printf("write: %v", err)
	}

	return response.Status
}

func (s *Server) errorResponse(status int, message string) *httpmsg.Response {
	title := fmt.Sprintf("%d %s", status, httpmsg.StatusText(status))

	body := page(title, fmt.Sprintf(`
<p class="eyebrow">%d · %s</p>
<h1>%s</h1>
<p><a class="button" href="/">На главную</a></p>`,
		status,
		httpmsg.StatusText(status),
		html.EscapeString(message),
	))

	response := httpmsg.NewResponse(status, body)
	response.Header.Set("content-type", "text/html; charset=utf-8")

	return response
}

func (s *Server) notFound(target string) *httpmsg.Response {
	return s.errorResponse(404, "Файл не найден: "+target)
}

func methodNotAllowed() *httpmsg.Response {
	body := page("405 Method Not Allowed", `
<p class="eyebrow">405 · Method Not Allowed</p>
<h1>Метод не разрешён</h1>
<p>Сервер принимает только GET, а форму — через <code>POST /submit</code>.</p>
<p><a class="button" href="/">На главную</a></p>`)

	response := httpmsg.NewResponse(405, body)
	response.Header.Set("content-type", "text/html; charset=utf-8")
	response.Header.Set("allow", methodGet)

	return response
}
