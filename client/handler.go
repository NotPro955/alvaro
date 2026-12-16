package client

import (
	"io"
	"net"
	"time"

	"github.com/NotPro955/alvaro/backend"
)

type Client struct {
	conn net.Conn
}

func NewClient(client net.Conn) *Client {
	return &Client{
		conn: client,
	}
}

func (client *Client) Proxy(b *backend.Backend) {
	backConn, err := net.DialTimeout("tcp", b.Addr, 5*time.Second)
	if err != nil {
		client.conn.Close()
		return
	}
	b.ActiveConnections.Add(1)

	defer func() {
		client.conn.Close()
		b.ActiveConnections.Add(-1)
		backConn.Close()
	}()

	done := make(chan struct{}, 2)
	go func() { io.Copy(backConn, client.conn); done <- struct{}{} }()
	go func() { io.Copy(client.conn, backConn); done <- struct{}{} }()
	<-done

}
