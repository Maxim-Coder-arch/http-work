package main

import (
	"flag"
	"log"
	"os"

	"http-work/internal/server"
)

func main() {
	addr := flag.String("addr", "127.0.0.1:8000", "listen address")
	root := flag.String("root", "site", "directory with static files")
	messages := flag.String("messages", "messages.txt", "file for submitted messages")
	flag.Parse()

	logger := log.New(os.Stdout, "", 0)

	httpServer, err := server.New(server.Config{
		Root:         *root,
		MessagesPath: *messages,
		Logger:       logger,
	})
	if err != nil {
		logger.Fatalf("server: %v", err)
	}

	logger.Printf("HTTP-сервер: http://%s/", *addr)

	if err := httpServer.ListenAndServe(*addr); err != nil {
		logger.Fatalf("server: %v", err)
	}
}
