package diff

import (
	"testing"

	"github.com/fecailabs/whoisdiff/internal/parser"
)

func snapshotA() *parser.Record {
	return &parser.Record{
		Domain:        "EXAMPLE.COM",
		Registrar:     "Old Registrar, Inc.",
		Created:       "2020-01-01T00:00:00Z",
		Updated:       "2024-01-01T00:00:00Z",
		Expires:       "2025-01-01T00:00:00Z",
		Statuses:      []string{"clientDeleteProhibited", "clientTransferProhibited"},
		NameServers:   []string{"ns1.example.com", "ns2.example.com", "ns3.example.com"},
		RegistrantOrg: "Example Org Ltd",
	}
}

func snapshotB() *parser.Record {
	return &parser.Record{
		Domain:        "EXAMPLE.COM",
		Registrar:     "Old Registrar, Inc.",
		Created:       "2020-01-01T00:00:00Z",
		Updated:       "2024-01-01T00:00:00Z",
		Expires:       "2026-02-03T00:00:00Z",
		Statuses:      []string{"clientDeleteProhibited", "clientTransferProhibited", "clientHold"},
		NameServers:   []string{"ns1.example.com", "ns2.example.com"},
		RegistrantOrg: "Example Org Ltd",
	}
}

func TestCompareExactDifferences(t *testing.T) {
	got := Compare(snapshotA(), snapshotB())
	want := []Difference{
		{Field: "expiry", Kind: "changed", Old: "2025-01-01T00:00:00Z", New: "2026-02-03T00:00:00Z"},
		{Field: "nameserver", Kind: "removed", Old: "ns3.example.com", New: ""},
		{Field: "status", Kind: "added", Old: "", New: "clientHold"},
	}
	if len(got) != len(want) {
		t.Fatalf("got %d differences, want %d: %+v", len(got), len(want), got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("difference %d: got %+v, want %+v", i, got[i], want[i])
		}
	}
}

func TestCompareIdenticalRecords(t *testing.T) {
	got := Compare(snapshotA(), snapshotA())
	if len(got) != 0 {
		t.Errorf("identical records produced %+v", got)
	}
	if got == nil {
		t.Error("differences must be an empty slice, not nil")
	}
}

func TestCompareScalarAddedAndRemoved(t *testing.T) {
	a := &parser.Record{Registrar: "Alpha"}
	b := &parser.Record{Registrar: "Alpha", RegistrantOrg: "New Org"}
	got := Compare(a, b)
	want := Difference{Field: "registrant org", Kind: "added", Old: "", New: "New Org"}
	if len(got) != 1 || got[0] != want {
		t.Errorf("got %+v, want [%+v]", got, want)
	}
	got = Compare(b, a)
	want = Difference{Field: "registrant org", Kind: "removed", Old: "New Org", New: ""}
	if len(got) != 1 || got[0] != want {
		t.Errorf("got %+v, want [%+v]", got, want)
	}
}

func TestCompareDifferentDomainsReported(t *testing.T) {
	a := &parser.Record{Domain: "EXAMPLE.COM"}
	b := &parser.Record{Domain: "OTHER.COM"}
	got := Compare(a, b)
	want := Difference{Field: "domain", Kind: "changed", Old: "EXAMPLE.COM", New: "OTHER.COM"}
	if len(got) != 1 || got[0] != want {
		t.Errorf("got %+v, want [%+v]", got, want)
	}
}

func TestCompareListOrderStable(t *testing.T) {
	a := &parser.Record{Statuses: []string{"s1", "s2"}, NameServers: []string{"n1", "n2"}}
	b := &parser.Record{Statuses: []string{"s3", "s2"}, NameServers: []string{"n3", "n2"}}
	got := Compare(a, b)
	want := []Difference{
		{Field: "nameserver", Kind: "removed", Old: "n1", New: ""},
		{Field: "nameserver", Kind: "added", Old: "", New: "n3"},
		{Field: "status", Kind: "removed", Old: "s1", New: ""},
		{Field: "status", Kind: "added", Old: "", New: "s3"},
	}
	if len(got) != len(want) {
		t.Fatalf("got %+v, want %+v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("difference %d: got %+v, want %+v", i, got[i], want[i])
		}
	}
}
