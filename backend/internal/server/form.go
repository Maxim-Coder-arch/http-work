package server

import (
	"fmt"
	"html"
	"net/url"
	"os"
	"strings"
	"time"

	"http-work/internal/httpmsg"
)

func (s *Server) submit(request *httpmsg.Request) *httpmsg.Response {
	values, err := url.ParseQuery(string(request.Body))
	if err != nil {
		return s.errorResponse(400, "Не удалось разобрать поля формы.")
	}

	name := strings.TrimSpace(values.Get("name"))
	message := strings.TrimSpace(values.Get("message"))

	if name == "" {
		name = "гость"
	}
	if message == "" {
		message = "сообщение не заполнено"
	}

	s.appendMessage(name, message)

	body := page("Привет, "+name, fmt.Sprintf(`
<p class="eyebrow">Сообщение принято</p>
<h1>Привет, %s!</h1>
<p class="message">%s</p>
<p><a class="button" href="/form.html">Отправить ещё</a></p>`,
		html.EscapeString(name),
		html.EscapeString(message),
	))

	response := httpmsg.NewResponse(200, body)
	response.Header.Set("content-type", "text/html; charset=utf-8")

	return response
}

func (s *Server) appendMessage(name, message string) {
	line := fmt.Sprintf("%s\t%s\t%s\n",
		time.Now().UTC().Format(time.RFC3339),
		singleLine(name),
		singleLine(message),
	)

	file, err := os.OpenFile(s.messagesPath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		s.logger.Printf("messages: %v", err)

		return
	}
	defer file.Close()

	if _, err := file.WriteString(line); err != nil {
		s.logger.Printf("messages: %v", err)
	}
}

func singleLine(value string) string {
	return strings.NewReplacer("\r", " ", "\n", " ", "\t", " ").Replace(value)
}
