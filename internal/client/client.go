package client

import (
	"fmt"
	"io"
	"net"
	"strconv"
	"strings"
	"time"
)

type Client struct {
	Server  string
	Port    int
	Timeout time.Duration
}

func New(server string, port int, timeout time.Duration) *Client {
	return &Client{Server: server, Port: port, Timeout: timeout}
}

func (c *Client) Addr() string {
	host, port := SplitServer(c.Server)
	if host == "" {
		host = c.Server
	}
	if port <= 0 {
		port = c.Port
	}
	if port <= 0 {
		port = 43
	}
	return net.JoinHostPort(host, strconv.Itoa(port))
}

func (c *Client) Query(q string) (string, error) {
	addr := c.Addr()
	var dialer net.Dialer
	if c.Timeout > 0 {
		dialer.Timeout = c.Timeout
	}
	conn, err := dialer.Dial("tcp", addr)
	if err != nil {
		return "", fmt.Errorf("connect %s: %w", addr, err)
	}
	defer conn.Close()
	if c.Timeout > 0 {
		if err := conn.SetDeadline(time.Now().Add(c.Timeout)); err != nil {
			return "", fmt.Errorf("deadline %s: %w", addr, err)
		}
	}
	if _, err := io.WriteString(conn, q+"\r\n"); err != nil {
		return "", fmt.Errorf("send to %s: %w", addr, err)
	}
	data, err := io.ReadAll(conn)
	if err != nil {
		return "", fmt.Errorf("read from %s: %w", addr, err)
	}
	return string(data), nil
}

func SplitServer(value string) (string, int) {
	value = strings.TrimSpace(value)
	value = strings.TrimPrefix(value, "whois://")
	value = strings.TrimPrefix(value, "https://")
	value = strings.TrimPrefix(value, "http://")
	host, portStr, err := net.SplitHostPort(value)
	if err != nil {
		return value, 0
	}
	port, perr := strconv.Atoi(portStr)
	if perr != nil || port <= 0 || port > 65535 {
		return host, 0
	}
	return host, port
}
