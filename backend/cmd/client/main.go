package main

import (
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"http-work/internal/client"
	"http-work/internal/httpmsg"
)

func main() {
	host := flag.String("host", "127.0.0.1", "server host")
	port := flag.Int("port", 8000, "server port")
	target := flag.String("path", "/", "request target")
	method := flag.String("method", "GET", "HTTP method")
	data := flag.String("data", "", "urlencoded request body")
	flag.Parse()

	req := client.Request{
		Method: strings.ToUpper(*method),
		Host:   *host,
		Port:   *port,
		Target: *target,
	}

	if *data != "" {
		req.Header = httpmsg.Header{}
		req.Header.Set("content-type", "application/x-www-form-urlencoded")
		req.Body = []byte(*data)
	}

	httpClient := client.Client{Timeout: 5 * time.Second}

	response, err := httpClient.Do(req)
	if err != nil {
		fmt.Fprintf(os.Stderr, "client: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("%s %d %s\n", response.Version, response.Status, response.Reason)
	for _, name := range response.Header.Names() {
		for _, value := range response.Header.Values(name) {
			fmt.Printf("%s: %s\n", name, value)
		}
	}
	fmt.Println()
	fmt.Println(preview(response.Body, 300))
}

func preview(body []byte, limit int) string {
	text := strings.ToValidUTF8(string(body), "�")
	runes := []rune(text)

	if len(runes) <= limit {
		return text
	}

	return string(runes[:limit]) + "…"
}
