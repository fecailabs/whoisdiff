package mode

import (
	"bytes"
	"encoding/json"
	"os"
	"strings"
	"testing"
)

const snapA = `Domain Name: EXAMPLE.COM
Registrar: Old Registrar, Inc.
Updated Date: 2024-01-01T00:00:00Z
Creation Date: 2020-01-01T00:00:00Z
Registry Expiry Date: 2025-01-01T00:00:00Z
Domain Status: clientDeleteProhibited https://icann.org/epp#clientDeleteProhibited
Domain Status: clientTransferProhibited https://icann.org/epp#clientTransferProhibited
Name Server: NS1.EXAMPLE.COM
Name Server: NS2.EXAMPLE.COM
Name Server: NS3.EXAMPLE.COM
Registrant Organization: Example Org Ltd
`

const snapB = `Domain Name: EXAMPLE.COM
Registrar: Old Registrar, Inc.
Updated Date: 2024-01-01T00:00:00Z
Creation Date: 2020-01-01T00:00:00Z
Registry Expiry Date: 2026-02-03T00:00:00Z
Domain Status: clientDeleteProhibited https://icann.org/epp#clientDeleteProhibited
Domain Status: clientTransferProhibited https://icann.org/epp#clientTransferProhibited
Domain Status: clientHold https://icann.org/epp#clientHold
Name Server: NS1.EXAMPLE.COM
Name Server: NS2.EXAMPLE.COM
Registrant Organization: Example Org Ltd
`

func TestDiffModeReportsDifferences(t *testing.T) {
	pathA := writeTemp(t, "snapA.txt", snapA)
	pathB := writeTemp(t, "snapB.txt", snapB)
	var out, errBuf bytes.Buffer
	code := RunDiff([]string{"-a", pathA, "-b", pathB}, &out, &errBuf)
	if code != 1 {
		t.Fatalf("exit %d, want 1 on differences, stderr %q", code, errBuf.String())
	}
	want := "expiry: 2025-01-01T00:00:00Z -> 2026-02-03T00:00:00Z\n" +
		"nameserver removed: ns3.example.com\n" +
		"status added: clientHold\n"
	if out.String() != want {
		t.Errorf("got:\n%s\nwant:\n%s", out.String(), want)
	}
}

func TestDiffModeIdenticalFilesExitZero(t *testing.T) {
	pathA := writeTemp(t, "snapA.txt", snapA)
	pathB := writeTemp(t, "snapB.txt", snapA)
	var out, errBuf bytes.Buffer
	code := RunDiff([]string{"-a", pathA, "-b", pathB}, &out, &errBuf)
	if code != 0 {
		t.Fatalf("exit %d, want 0 on identical snapshots", code)
	}
	if out.String() != "no differences\n" {
		t.Errorf("output %q, want %q", out.String(), "no differences\n")
	}
}

func TestDiffModeJSONShape(t *testing.T) {
	pathA := writeTemp(t, "snapA.txt", snapA)
	pathB := writeTemp(t, "snapB.txt", snapB)
	var out, errBuf bytes.Buffer
	code := RunDiff([]string{"-a", pathA, "-b", pathB, "--json"}, &out, &errBuf)
	if code != 1 {
		t.Fatalf("exit %d, want 1 on differences", code)
	}
	var m map[string]any
	if err := json.Unmarshal(out.Bytes(), &m); err != nil {
		t.Fatalf("unmarshal: %v\npayload:\n%s", err, out.String())
	}
	if m["count"] != float64(3) {
		t.Errorf("count %v", m["count"])
	}
	diffs, ok := m["differences"].([]any)
	if !ok || len(diffs) != 3 {
		t.Fatalf("differences %v", m["differences"])
	}
	first := diffs[0].(map[string]any)
	if first["field"] != "expiry" || first["kind"] != "changed" || first["old"] != "2025-01-01T00:00:00Z" || first["new"] != "2026-02-03T00:00:00Z" {
		t.Errorf("first difference %v", first)
	}
	second := diffs[1].(map[string]any)
	if second["field"] != "nameserver" || second["kind"] != "removed" {
		t.Errorf("second difference %v", second)
	}
	third := diffs[2].(map[string]any)
	if third["field"] != "status" || third["kind"] != "added" || third["new"] != "clientHold" {
		t.Errorf("third difference %v", third)
	}
}

func TestDiffModeIdenticalJSONShape(t *testing.T) {
	pathA := writeTemp(t, "snapA.txt", snapA)
	pathB := writeTemp(t, "snapB.txt", snapA)
	var out, errBuf bytes.Buffer
	code := RunDiff([]string{"-a", pathA, "-b", pathB, "--json"}, &out, &errBuf)
	if code != 0 {
		t.Fatalf("exit %d, want 0", code)
	}
	if !strings.Contains(out.String(), `"differences": []`) {
		t.Errorf("empty json differences shape wrong: %q", out.String())
	}
	if !strings.Contains(out.String(), `"count": 0`) {
		t.Errorf("json count wrong: %q", out.String())
	}
}

func TestDiffModeRequiresFiles(t *testing.T) {
	var out, errBuf bytes.Buffer
	if code := RunDiff([]string{"-a", "one.txt"}, &out, &errBuf); code != 2 {
		t.Errorf("exit %d, want 2", code)
	}
	if !strings.Contains(errBuf.String(), "diff requires -a OLD and -b NEW") {
		t.Errorf("stderr %q", errBuf.String())
	}
}

func TestDiffModeOutputToFileKeepsExitCode(t *testing.T) {
	pathA := writeTemp(t, "snapA.txt", snapA)
	pathB := writeTemp(t, "snapB.txt", snapB)
	target := t.TempDir() + "/report.json"
	var out, errBuf bytes.Buffer
	code := RunDiff([]string{"-a", pathA, "-b", pathB, "--json", "-o", target}, &out, &errBuf)
	if code != 1 {
		t.Fatalf("exit %d, want 1 even with -o", code)
	}
	if out.Len() != 0 {
		t.Errorf("stdout should be empty with -o, got %q", out.String())
	}
	data, err := os.ReadFile(target)
	if err != nil {
		t.Fatalf("read report: %v", err)
	}
	if !strings.Contains(string(data), `"count": 3`) {
		t.Errorf("report missing count: %s", string(data))
	}
}
