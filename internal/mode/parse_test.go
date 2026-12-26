package mode

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeTemp(t *testing.T, name, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		t.Fatalf("write temp: %v", err)
	}
	return path
}

func TestParseModeText(t *testing.T) {
	path := writeTemp(t, "thick.txt", thickResponse)
	var out, errBuf bytes.Buffer
	code := RunParse([]string{"-f", path}, &out, &errBuf)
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
		line("referral server", "whois.registrar.example")
	if out.String() != want {
		t.Errorf("output mismatch\ngot:\n%s\nwant:\n%s", out.String(), want)
	}
}

func TestParseModeJSONShape(t *testing.T) {
	path := writeTemp(t, "thick.txt", thickResponse)
	var out, errBuf bytes.Buffer
	code := RunParse([]string{"-f", path, "--json"}, &out, &errBuf)
	if code != 0 {
		t.Fatalf("exit %d, stderr %q", code, errBuf.String())
	}
	var m map[string]any
	if err := json.Unmarshal(out.Bytes(), &m); err != nil {
		t.Fatalf("unmarshal: %v\npayload:\n%s", err, out.String())
	}
	if m["registrant_org"] != "Example Organisation Ltd" {
		t.Errorf("registrant_org %v", m["registrant_org"])
	}
	if _, ok := m["server"]; ok {
		t.Error("offline parse output must not carry server metadata")
	}
	if _, ok := m["referral_followed"]; ok {
		t.Error("offline parse output must not carry referral_followed")
	}
}

func TestParseModeRawPassesFileThrough(t *testing.T) {
	path := writeTemp(t, "thick.txt", thickResponse)
	var out, errBuf bytes.Buffer
	code := RunParse([]string{"-f", path, "--raw"}, &out, &errBuf)
	if code != 0 {
		t.Fatalf("exit %d, stderr %q", code, errBuf.String())
	}
	if out.String() != thickResponse {
		t.Errorf("raw parse output not untouched")
	}
}

func TestParseModeRequiresFile(t *testing.T) {
	var out, errBuf bytes.Buffer
	if code := RunParse(nil, &out, &errBuf); code != 2 {
		t.Fatalf("exit %d, want 2", code)
	}
	if !strings.Contains(errBuf.String(), "parse requires -f FILE") {
		t.Errorf("stderr %q", errBuf.String())
	}
}

func TestParseModeMissingFile(t *testing.T) {
	var out, errBuf bytes.Buffer
	code := RunParse([]string{"-f", "/nonexistent/whois/snapshot.txt"}, &out, &errBuf)
	if code != 1 {
		t.Fatalf("exit %d, want 1", code)
	}
	if !strings.Contains(errBuf.String(), "read /nonexistent/whois/snapshot.txt") {
		t.Errorf("stderr %q", errBuf.String())
	}
}

func TestParseModeOutputFile(t *testing.T) {
	path := writeTemp(t, "thick.txt", thickResponse)
	target := filepath.Join(t.TempDir(), "out.json")
	var out, errBuf bytes.Buffer
	code := RunParse([]string{"-f", path, "--json", "-o", target}, &out, &errBuf)
	if code != 0 {
		t.Fatalf("exit %d, stderr %q", code, errBuf.String())
	}
	if out.Len() != 0 {
		t.Errorf("stdout should be empty with -o, got %q", out.String())
	}
	data, err := os.ReadFile(target)
	if err != nil {
		t.Fatalf("read output file: %v", err)
	}
	var m map[string]any
	if err := json.Unmarshal(data, &m); err != nil {
		t.Fatalf("output file not json: %v\n%s", err, string(data))
	}
	if m["domain"] != "example.com" {
		t.Errorf("output file domain %v", m["domain"])
	}
}
