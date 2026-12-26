package mode

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net"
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

const thinResponse = `Domain Name: EXAMPLE.COM
Registrar WHOIS Server: REFERRAL
Registrar URL: https://www.registrar.example
Updated Date: 2024-06-01T12:00:00Z
Creation Date: 2020-01-01T12:00:00Z
Registry Expiry Date: 2025-01-01T12:00:00Z
Registrar: Example Registrar, Inc.
Registrar IANA ID: 168
Registrar Abuse Contact Email: abuse@registrar.example
Domain Status: clientDeleteProhibited https://icann.org/epp#clientDeleteProhibited
Domain Status: clientTransferProhibited https://icann.org/epp#clientTransferProhibited
Name Server: NS1.EXAMPLE.COM
Name Server: NS2.EXAMPLE.COM
DNSSEC: unsigned
Last update of whois database: 2025-12-20T10:00:00Z <<< 1.11
`

const thickResponse = `Domain Name: example.com
Registrar WHOIS Server: whois.registrar.example
Registrar URL: https://www.registrar.example
Updated Date: 2024-06-02T09:30:00Z
Creation Date: 2020-01-01T12:00:00Z
Registry Expiry Date: 2025-01-01T12:00:00Z
Registrar: Example Registrar, Inc.
Registrar IANA ID: 168
Registrar Abuse Contact Email: abuse@registrar.example
Domain Status: clientDeleteProhibited https://icann.org/epp#clientDeleteProhibited
Domain Status: clientTransferProhibited https://icann.org/epp#clientTransferProhibited
Name Server: ns1.example.com
Name Server: ns2.example.com
Registrant Organization: Example Organisation Ltd
Registrant State/Province: CA
`

func line(label, value string) string {
	return fmt.Sprintf("%-16s %s\n", label+":", value)
}

func TestQueryFollowsReferral(t *testing.T) {
	thick := newFakeServer(t, thickResponse, 0)
	thin := newFakeServer(t, strings.ReplaceAll(thinResponse, "REFERRAL", thick.addr()), 0)
	var out, errBuf bytes.Buffer
	code := RunQuery([]string{"--domain", "example.com", "--server", thin.addr(), "-t", "5s"}, &out, &errBuf)
	if code != 0 {
		t.Fatalf("exit %d, stderr %q", code, errBuf.String())
	}
	want := line("domain", "example.com") +
		line("registrar", "Example Registrar, Inc.") +
		line("registrar url", "https://www.registrar.example") +
		line("abuse email", "abuse@registrar.example") +
		line("iana id", "168") +
		line("created", "2020-01-01T12:00:00Z") +
		line("updated", "2024-06-02T09:30:00Z") +
		line("expires", "2025-01-01T12:00:00Z") +
		line("registrant org", "Example Organisation Ltd") +
		line("status", "clientDeleteProhibited") +
		line("status", "clientTransferProhibited") +
		line("nameserver", "ns1.example.com") +
		line("nameserver", "ns2.example.com") +
		line("referral server", thick.addr())
	if out.String() != want {
		t.Errorf("output mismatch\ngot:\n%s\nwant:\n%s", out.String(), want)
	}
	if thin.requestCount() != 1 || thin.lastRequest() != "example.com\r\n" {
		t.Errorf("thin server requests %d last %q", thin.requestCount(), thin.lastRequest())
	}
	if thick.requestCount() != 1 || thick.lastRequest() != "example.com\r\n" {
		t.Errorf("thick server requests %d last %q", thick.requestCount(), thick.lastRequest())
	}
	if !strings.Contains(errBuf.String(), "following referral to "+thick.addr()) {
		t.Errorf("stderr missing referral diag: %q", errBuf.String())
	}
}

func TestQueryThinSkipsReferral(t *testing.T) {
	thick := newFakeServer(t, thickResponse, 0)
	thin := newFakeServer(t, strings.ReplaceAll(thinResponse, "REFERRAL", thick.addr()), 0)
	var out, errBuf bytes.Buffer
	code := RunQuery([]string{"--domain", "example.com", "--server", thin.addr(), "--thin", "-t", "5s"}, &out, &errBuf)
	if code != 0 {
		t.Fatalf("exit %d, stderr %q", code, errBuf.String())
	}
	if thick.requestCount() != 0 {
		t.Errorf("thick server hit %d times with --thin", thick.requestCount())
	}
	want := line("domain", "EXAMPLE.COM") +
		line("registrar", "Example Registrar, Inc.") +
		line("registrar url", "https://www.registrar.example") +
		line("abuse email", "abuse@registrar.example") +
		line("iana id", "168") +
		line("created", "2020-01-01T12:00:00Z") +
		line("updated", "2024-06-01T12:00:00Z") +
		line("expires", "2025-01-01T12:00:00Z") +
		line("status", "clientDeleteProhibited") +
		line("status", "clientTransferProhibited") +
		line("nameserver", "ns1.example.com") +
		line("nameserver", "ns2.example.com") +
		line("referral server", thick.addr())
	if out.String() != want {
		t.Errorf("output mismatch\ngot:\n%s\nwant:\n%s", out.String(), want)
	}
}

func TestQueryRawPassesThrough(t *testing.T) {
	thick := newFakeServer(t, thickResponse, 0)
	thinText := strings.ReplaceAll(thinResponse, "REFERRAL", thick.addr())
	thin := newFakeServer(t, thinText, 0)
	var out, errBuf bytes.Buffer
	code := RunQuery([]string{"--domain", "example.com", "--server", thin.addr(), "--raw"}, &out, &errBuf)
	if code != 0 {
		t.Fatalf("exit %d, stderr %q", code, errBuf.String())
	}
	if out.String() != thinText {
		t.Errorf("raw output not untouched:\ngot:\n%q\nwant:\n%q", out.String(), thinText)
	}
	if thick.requestCount() != 0 {
		t.Errorf("raw mode must not follow referral, thick hit %d times", thick.requestCount())
	}
}

func TestQueryJSONShape(t *testing.T) {
	thick := newFakeServer(t, thickResponse, 0)
	thin := newFakeServer(t, strings.ReplaceAll(thinResponse, "REFERRAL", thick.addr()), 0)
	var out, errBuf bytes.Buffer
	code := RunQuery([]string{"--domain", "example.com", "--server", thin.addr(), "--json"}, &out, &errBuf)
	if code != 0 {
		t.Fatalf("exit %d, stderr %q", code, errBuf.String())
	}
	var m map[string]any
	if err := json.Unmarshal(out.Bytes(), &m); err != nil {
		t.Fatalf("unmarshal: %v\npayload:\n%s", err, out.String())
	}
	if m["domain"] != "example.com" {
		t.Errorf("domain %v", m["domain"])
	}
	if m["server"] != thin.addr() {
		t.Errorf("server %v, want %v", m["server"], thin.addr())
	}
	if m["referral_followed"] != true {
		t.Errorf("referral_followed %v", m["referral_followed"])
	}
	if m["referral_server"] != thick.addr() {
		t.Errorf("referral_server %v", m["referral_server"])
	}
	if m["registrar"] != "Example Registrar, Inc." {
		t.Errorf("registrar %v", m["registrar"])
	}
	if m["registrant_org"] != "Example Organisation Ltd" {
		t.Errorf("registrant_org %v", m["registrant_org"])
	}
	ns, ok := m["name_servers"].([]any)
	if !ok || len(ns) != 2 || ns[0] != "ns1.example.com" {
		t.Errorf("name_servers %v", m["name_servers"])
	}
	st, ok := m["statuses"].([]any)
	if !ok || len(st) != 2 || st[0] != "clientDeleteProhibited" {
		t.Errorf("statuses %v", m["statuses"])
	}
}

func TestQueryUnknownTLD(t *testing.T) {
	var out, errBuf bytes.Buffer
	code := RunQuery([]string{"--domain", "example.zz"}, &out, &errBuf)
	if code != 1 {
		t.Fatalf("exit %d, want 1", code)
	}
	if !strings.Contains(errBuf.String(), `no known whois server for tld "zz"`) {
		t.Errorf("stderr %q", errBuf.String())
	}
}

func TestQueryConnectionRefused(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	port := ln.Addr().(*net.TCPAddr).Port
	ln.Close()
	var out, errBuf bytes.Buffer
	code := RunQuery([]string{"--domain", "example.com", "--server", "127.0.0.1", "-p", fmt.Sprint(port), "-t", "2s"}, &out, &errBuf)
	if code != 1 {
		t.Fatalf("exit %d, want 1", code)
	}
	if !strings.Contains(errBuf.String(), "connect") {
		t.Errorf("stderr %q missing connect error", errBuf.String())
	}
}

func TestResolveServer(t *testing.T) {
	got, err := resolveServer("example.com", "")
	if err != nil || got != "whois.verisign-grs.com" {
		t.Errorf("com resolution (%q, %v)", got, err)
	}
	got, err = resolveServer("example.com", "127.0.0.1:1043")
	if err != nil || got != "127.0.0.1:1043" {
		t.Errorf("override ignored: (%q, %v)", got, err)
	}
	_, err = resolveServer("example.zz", "")
	if err == nil {
		t.Error("unknown tld must error without --server")
	}
}

func TestQueryQuietSuppressesDiagnostics(t *testing.T) {
	srv := newFakeServer(t, thickResponse, 0)
	var out, errBuf bytes.Buffer
	code := RunQuery([]string{"--domain", "example.com", "--server", srv.addr(), "--thin", "-q"}, &out, &errBuf)
	if code != 0 {
		t.Fatalf("exit %d, stderr %q", code, errBuf.String())
	}
	if errBuf.Len() != 0 {
		t.Errorf("quiet mode left stderr %q", errBuf.String())
	}
}

func TestQueryHelpFlag(t *testing.T) {
	var out, errBuf bytes.Buffer
	code := RunQuery([]string{"-h"}, &out, &errBuf)
	if code != 0 {
		t.Fatalf("exit %d, want 0", code)
	}
	if !strings.Contains(out.String(), "usage:") {
		t.Errorf("help output %q", out.String())
	}
}

func TestQueryMissingDomain(t *testing.T) {
	var out, errBuf bytes.Buffer
	code := RunQuery(nil, &out, &errBuf)
	if code != 2 {
		t.Fatalf("exit %d, want 2", code)
	}
	if !strings.Contains(errBuf.String(), "query requires --domain") {
		t.Errorf("stderr %q", errBuf.String())
	}
}
