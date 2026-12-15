package main

import (
	"fmt"
	"github.com/joho/godotenv"
	"net"
	"os"

	"github.com/NotPro955/alvaro/client"
)

var backends = []string{"127.0.0.1:9001", "127.0.0.1:9002"}

func main() {
	godotenv.Load()

	port := os.Getenv("PORT")
	if port == "" {
		panic("PORT IS required")
	}

	listener, err := net.Listen("tcp", ":"+port)
	if err != nil {
		fmt.Println("listener error: %s", err)
		os.Exit(1)
	}
	defer listener.Close()

	for {
		conn, err := listener.Accept()
		if err != nil {
			fmt.Println("Client connection error: %v", err)
			continue
		}

		go client.Proxy(conn, backends[0])
	}
}
