package client

import (
	"io"
	"net"
)

func Proxy(client net.Conn, backend string) {
	backConn, err := net.Dial("tcp", backend)
	if err != nil {
		client.Close()
		return
	}
	defer backConn.Close()

	done := make(chan struct{}, 2)
	go func() { io.Copy(backConn, client); done <- struct{}{} }()
	go func() { io.Copy(client, backConn); done <- struct{}{} }()
	<-done

}
