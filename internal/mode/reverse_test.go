package mode

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

const reverseResponse = `Name=SomeCompany

SOMECOMPANY.COM
some-company.NET
SomeCompanyIO.io
Repeat: somecompany.com
Visit somecompany.com tomorrow.

Phone: +1.5550100
Updated: 2025-11-02T00:00:00Z
NOTICE: authorised use only
`

func TestReverseModeExtractsDomains(t *testing.T) {
	srv := newFakeServer(t, reverseResponse, 0)
	var out, errBuf bytes.Buffer
	code := RunReverse([]string{"--server", srv.addr(), "--query", "Name=SomeCompany"}, &out, &errBuf)
	if code != 0 {
		t.Fatalf("exit %d, stderr %q", code, errBuf.String())
	}
	if srv.lastRequest() != "Name=SomeCompany\r\n" {
		t.Errorf("server got %q", srv.lastRequest())
	}
	want := "some-company.net\nsomecompany.com\nsomecompanyio.io\n"
	if out.String() != want {
		t.Errorf("got %q, want %q", out.String(), want)
	}
}

func TestReverseModeRawPrintsUntouched(t *testing.T) {
	srv := newFakeServer(t, reverseResponse, 0)
	var out, errBuf bytes.Buffer
	code := RunReverse([]string{"--server", srv.addr(), "--query", "Name=SomeCompany", "--raw"}, &out, &errBuf)
	if code != 0 {
		t.Fatalf("exit %d, stderr %q", code, errBuf.String())
	}
	if out.String() != reverseResponse {
		t.Errorf("raw output not untouched:\ngot:\n%q", out.String())
	}
}

func TestReverseModeJSONShape(t *testing.T) {
	srv := newFakeServer(t, reverseResponse, 0)
	var out, errBuf bytes.Buffer
	code := RunReverse([]string{"--server", srv.addr(), "--query", "Name=SomeCompany", "--json"}, &out, &errBuf)
	if code != 0 {
		t.Fatalf("exit %d, stderr %q", code, errBuf.String())
	}
	var m map[string]any
	if err := json.Unmarshal(out.Bytes(), &m); err != nil {
		t.Fatalf("unmarshal: %v\npayload:\n%s", err, out.String())
	}
	if m["server"] != srv.addr() {
		t.Errorf("server %v", m["server"])
	}
	if m["query"] != "Name=SomeCompany" {
		t.Errorf("query %v", m["query"])
	}
	if m["count"] != float64(3) {
		t.Errorf("count %v", m["count"])
	}
	domains, ok := m["domains"].([]any)
	if !ok || len(domains) != 3 || domains[0] != "some-company.net" {
		t.Errorf("domains %v", m["domains"])
	}
}

func TestReverseModeRequiresServerAndQuery(t *testing.T) {
	var out, errBuf bytes.Buffer
	if code := RunReverse([]string{"--query", "Name=X"}, &out, &errBuf); code != 2 {
		t.Errorf("missing --server: exit %d, want 2", code)
	}
	if !strings.Contains(errBuf.String(), "reverse requires --server") {
		t.Errorf("stderr %q", errBuf.String())
	}
	errBuf.Reset()
	if code := RunReverse([]string{"--server", "127.0.0.1:43"}, &out, &errBuf); code != 2 {
		t.Errorf("missing --query: exit %d, want 2", code)
	}
	if !strings.Contains(errBuf.String(), "reverse requires --query") {
		t.Errorf("stderr %q", errBuf.String())
	}
}
