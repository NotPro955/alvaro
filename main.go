package main

import (
	"fmt"
	"github.com/joho/godotenv"
	"net"
	"os"

	"github.com/NotPro955/alvaro/backend"
	"github.com/NotPro955/alvaro/client"
)

var list = []string{"127.0.0.1:9001", "127.0.0.1:9002"}

func main() {
	godotenv.Load()

	port := os.Getenv("PORT")
	if port == "" {
		panic("PORT IS required")
	}
	fmt.Println("starting alvaro...")

	backends := backend.LoadBackends(list)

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
		cli := client.NewClient(conn)

		srv := backend.Selection(backends)
		go cli.Proxy(srv)
	}
}
