package client

import (
	"net"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

type fakeServer struct {
	ln       net.Listener
	response string
	delay    time.Duration
	mu       sync.Mutex
	requests []string
}

func newFakeServer(t *testing.T, response string, delay time.Duration) *fakeServer {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	s := &fakeServer{ln: ln, response: response, delay: delay}
	go s.serve()
	t.Cleanup(func() { ln.Close() })
	return s
}

func (s *fakeServer) serve() {
	for {
		conn, err := s.ln.Accept()
		if err != nil {
			return
		}
		go s.handle(conn)
	}
}

func (s *fakeServer) handle(conn net.Conn) {
	defer conn.Close()
	buf := make([]byte, 4096)
	n, _ := conn.Read(buf)
	s.mu.Lock()
	s.requests = append(s.requests, string(buf[:n]))
	s.mu.Unlock()
	if s.delay > 0 {
		time.Sleep(s.delay)
	}
	conn.Write([]byte(s.response))
}

func (s *fakeServer) addr() string { return s.ln.Addr().String() }

func (s *fakeServer) port() int { return s.ln.Addr().(*net.TCPAddr).Port }

func (s *fakeServer) requestCount() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.requests)
}

func (s *fakeServer) lastRequest() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.requests) == 0 {
		return ""
	}
	return s.requests[len(s.requests)-1]
}

const cannedThin = "Domain Name: EXAMPLE.COM\r\nRegistrar: Example Registrar, Inc.\r\n"

func TestQuerySendsDomainAndReadsResponse(t *testing.T) {
	srv := newFakeServer(t, cannedThin, 0)
	c := New(srv.addr(), 43, 5*time.Second)
	got, err := c.Query("example.com")
	if err != nil {
		t.Fatalf("query: %v", err)
	}
	if got != cannedThin {
		t.Errorf("response got %q, want %q", got, cannedThin)
	}
	if srv.requestCount() != 1 {
		t.Fatalf("server saw %d requests, want 1", srv.requestCount())
	}
	if srv.lastRequest() != "example.com\r\n" {
		t.Errorf("request got %q, want %q", srv.lastRequest(), "example.com\r\n")
	}
}

func TestQueryPortOverride(t *testing.T) {
	srv := newFakeServer(t, cannedThin, 0)
	c := New("127.0.0.1", srv.port(), 5*time.Second)
	if got, err := c.Query("example.com"); err != nil || got != cannedThin {
		t.Fatalf("query err %v response %q", err, got)
	}
	if want := net.JoinHostPort("127.0.0.1", strconv.Itoa(srv.port())); c.Addr() != want {
		t.Errorf("addr got %q, want %q", c.Addr(), want)
	}
}

func TestQueryTimeout(t *testing.T) {
	srv := newFakeServer(t, cannedThin, 2*time.Second)
	c := New(srv.addr(), 43, 150*time.Millisecond)
	start := time.Now()
	_, err := c.Query("example.com")
	elapsed := time.Since(start)
	if err == nil {
		t.Fatal("expected timeout error, got nil")
	}
	if !strings.Contains(err.Error(), "read from") {
		t.Errorf("error %q missing read phase", err.Error())
	}
	if elapsed >= time.Second {
		t.Errorf("timeout took %v, want well under 1s", elapsed)
	}
}

func TestQueryConnectRefused(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	port := ln.Addr().(*net.TCPAddr).Port
	ln.Close()
	c := New("127.0.0.1", port, time.Second)
	_, err = c.Query("example.com")
	if err == nil {
		t.Fatal("expected connection error, got nil")
	}
	if !strings.Contains(err.Error(), "connect") {
		t.Errorf("error %q missing connect phase", err.Error())
	}
}

func TestSplitServer(t *testing.T) {
	cases := []struct {
		in       string
		wantHost string
		wantPort int
	}{
		{"whois.verisign-grs.com", "whois.verisign-grs.com", 0},
		{"  whois.nic.uk  ", "whois.nic.uk", 0},
		{"127.0.0.1:1043", "127.0.0.1", 1043},
		{"whois://whois.registrar.example", "whois.registrar.example", 0},
		{"whois://whois.registrar.example:7000", "whois.registrar.example", 7000},
		{"[::1]:43", "::1", 43},
		{"host:notaport", "host", 0},
		{"", "", 0},
	}
	for _, tc := range cases {
		host, port := SplitServer(tc.in)
		if host != tc.wantHost || port != tc.wantPort {
			t.Errorf("SplitServer(%q) = (%q, %d), want (%q, %d)", tc.in, host, port, tc.wantHost, tc.wantPort)
		}
	}
}
