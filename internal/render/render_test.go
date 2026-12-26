package render

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/fecailabs/whoisdiff/internal/diff"
	"github.com/fecailabs/whoisdiff/internal/parser"
)

func line(label, value string) string {
	return fmt.Sprintf("%-16s %s\n", label+":", value)
}

func sampleRecord() *parser.Record {
	return &parser.Record{
		Domain:              "EXAMPLE.COM",
		Registrar:           "Example Registrar, Inc.",
		RegistrarURL:        "https://www.registrar.example",
		RegistrarAbuseEmail: "abuse@registrar.example",
		RegistrarIANAID:     "168",
		Created:             "2020-01-01T12:00:00Z",
		Updated:             "2024-06-02T09:30:00Z",
		Expires:             "2025-01-01T12:00:00Z",
		Statuses:            []string{"clientDeleteProhibited", "clientTransferProhibited"},
		NameServers:         []string{"ns1.example.com", "ns2.example.com"},
		RegistrantOrg:       "Example Organisation Ltd",
		ReferralServer:      "whois.registrar.example",
	}
}

func TestRecordTextExact(t *testing.T) {
	want := line("domain", "EXAMPLE.COM") +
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
	if got := RecordText(sampleRecord()); got != want {
		t.Errorf("text mismatch\ngot:\n%s\nwant:\n%s", got, want)
	}
}

func TestRecordTextOmitsEmptyFields(t *testing.T) {
	if got := RecordText(&parser.Record{}); got != "" {
		t.Errorf("empty record rendered %q, want empty", got)
	}
	rec := &parser.Record{Domain: "X.COM", Statuses: []string{"ok"}}
	want := line("domain", "X.COM") + line("status", "ok")
	if got := RecordText(rec); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestDiffTextExact(t *testing.T) {
	diffs := []diff.Difference{
		{Field: "expiry", Kind: "changed", Old: "2025-01-01T00:00:00Z", New: "2026-02-03T00:00:00Z"},
		{Field: "nameserver", Kind: "removed", Old: "ns3.example.com", New: ""},
		{Field: "status", Kind: "added", Old: "", New: "clientHold"},
	}
	want := "expiry: 2025-01-01T00:00:00Z -> 2026-02-03T00:00:00Z\n" +
		"nameserver removed: ns3.example.com\n" +
		"status added: clientHold\n"
	if got := DiffText(diffs); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
	if got := DiffText(nil); got != "no differences\n" {
		t.Errorf("empty diff text %q, want %q", got, "no differences\n")
	}
}

func TestRecordJSONShape(t *testing.T) {
	data, err := JSON(sampleRecord())
	if err != nil {
		t.Fatalf("json: %v", err)
	}
	var m map[string]any
	if err := json.Unmarshal(data, &m); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	for _, key := range []string{"domain", "registrar", "registrar_url", "registrar_abuse_email", "registrar_iana_id", "created", "updated", "expires", "statuses", "name_servers", "registrant_org", "referral_server"} {
		if _, ok := m[key]; !ok {
			t.Errorf("json missing key %q", key)
		}
	}
	if m["registrar_url"] != "https://www.registrar.example" {
		t.Errorf("registrar_url %v", m["registrar_url"])
	}
	if ns, ok := m["name_servers"].([]any); !ok || len(ns) != 2 {
		t.Errorf("name_servers %v", m["name_servers"])
	}
	empty, err := JSON(&parser.Record{Domain: ""})
	if err != nil {
		t.Fatalf("json: %v", err)
	}
	if strings.TrimSpace(string(empty)) != "{}" {
		t.Errorf("empty record json %q, want {}", string(empty))
	}
}

func TestQueryResultJSONFlattensRecord(t *testing.T) {
	data, err := JSON(&QueryResult{Server: "127.0.0.1:43", ReferralServer: "whois.registrar.example", ReferralFollowed: true, Record: sampleRecord()})
	if err != nil {
		t.Fatalf("json: %v", err)
	}
	var m map[string]any
	if err := json.Unmarshal(data, &m); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if m["server"] != "127.0.0.1:43" {
		t.Errorf("server %v", m["server"])
	}
	if m["referral_followed"] != true {
		t.Errorf("referral_followed %v", m["referral_followed"])
	}
	if m["domain"] != "EXAMPLE.COM" {
		t.Errorf("flattened domain %v", m["domain"])
	}
	minimal, err := JSON(&QueryResult{Server: "s:43", Record: &parser.Record{Domain: "X.COM"}})
	if err != nil {
		t.Fatalf("json: %v", err)
	}
	var mm map[string]any
	if err := json.Unmarshal(minimal, &mm); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if _, ok := mm["referral_server"]; ok {
		t.Error("referral_server should be omitted when not followed")
	}
}

func TestReverseAndDiffJSONShapes(t *testing.T) {
	data, err := JSON(ReverseResult{Server: "s:43", Query: "Name=X", Domains: []string{"a.com"}, Count: 1})
	if err != nil {
		t.Fatalf("json: %v", err)
	}
	var m map[string]any
	if err := json.Unmarshal(data, &m); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if m["count"] != float64(1) || m["query"] != "Name=X" {
		t.Errorf("reverse json %v", m)
	}
	if d, ok := m["domains"].([]any); !ok || len(d) != 1 {
		t.Errorf("domains %v", m["domains"])
	}
	dd, err := JSON(DiffResult{Differences: []diff.Difference{{Field: "expiry", Kind: "changed", Old: "a", New: "b"}}, Count: 1})
	if err != nil {
		t.Fatalf("json: %v", err)
	}
	var md map[string]any
	if err := json.Unmarshal(dd, &md); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	list, ok := md["differences"].([]any)
	if !ok || len(list) != 1 {
		t.Fatalf("differences %v", md["differences"])
	}
	first := list[0].(map[string]any)
	for _, key := range []string{"field", "kind", "old", "new"} {
		if _, ok := first[key]; !ok {
			t.Errorf("difference missing key %q", key)
		}
	}
	empty, err := JSON(DiffResult{Differences: []diff.Difference{}, Count: 0})
	if err != nil {
		t.Fatalf("json: %v", err)
	}
	if !bytes.Contains(empty, []byte(`"differences": []`)) {
		t.Errorf("empty differences json %q, want empty array", string(empty))
	}
}

func TestColorize(t *testing.T) {
	in := "status added: clientHold\nnameserver removed: ns3.example.com\nexpiry: a -> b\n"
	out := Colorize(in)
	if !strings.Contains(out, "\x1b[32mstatus added: clientHold\x1b[0m") {
		t.Errorf("added line not green: %q", out)
	}
	if !strings.Contains(out, "\x1b[31mnameserver removed: ns3.example.com\x1b[0m") {
		t.Errorf("removed line not red: %q", out)
	}
	if !strings.Contains(out, "\x1b[33mexpiry: a -> b\x1b[0m") {
		t.Errorf("changed line not yellow: %q", out)
	}
}

func TestUseColorNonFile(t *testing.T) {
	var buf bytes.Buffer
	if UseColor(&buf, false) {
		t.Error("buffer writer should never enable colour")
	}
	if UseColor(&buf, true) {
		t.Error("-nc should disable colour")
	}
}
