package servermap

import (
	"sort"
	"strings"
	"testing"
)

func TestKnownServersExact(t *testing.T) {
	want := map[string]string{
		"com": "whois.verisign-grs.com",
		"net": "whois.verisign-grs.com",
		"org": "whois.publicinterestregistry.net",
		"io":  "whois.nic.io",
		"dev": "whois.nic.google",
		"sh":  "whois.nic.sh",
		"de":  "whois.denic.de",
		"uk":  "whois.nic.uk",
		"nl":  "whois.domain-registry.nl",
	}
	for tld, server := range want {
		got, err := ForDomain("example." + tld)
		if err != nil {
			t.Fatalf("tld %s: %v", tld, err)
		}
		if got != server {
			t.Errorf("tld %s: got %q, want %q", tld, got, server)
		}
	}
	if len(Known()) != len(want) {
		t.Errorf("map holds %d entries, want %d", len(Known()), len(want))
	}
}

func TestForDomainNormalization(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"example.com", "whois.verisign-grs.com"},
		{"EXAMPLE.COM", "whois.verisign-grs.com"},
		{"sub.deep.example.co.uk", "whois.nic.uk"},
		{"example.com.", "whois.verisign-grs.com"},
		{"  example.dev  ", "whois.nic.google"},
	}
	for _, tc := range cases {
		got, err := ForDomain(tc.in)
		if err != nil {
			t.Fatalf("ForDomain(%q): %v", tc.in, err)
		}
		if got != tc.want {
			t.Errorf("ForDomain(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestForDomainUnknownTLD(t *testing.T) {
	_, err := ForDomain("example.zz")
	if err == nil {
		t.Fatal("expected error for unknown tld")
	}
	if !strings.Contains(err.Error(), `no known whois server for tld "zz"`) {
		t.Errorf("unclear error: %q", err.Error())
	}
	if !strings.Contains(err.Error(), "--server") {
		t.Errorf("error %q should mention --server", err.Error())
	}
}

func TestForDomainInvalidInput(t *testing.T) {
	for _, in := range []string{"", "   ", "localhost", ".", "example.."} {
		if _, err := ForDomain(in); err == nil {
			t.Errorf("ForDomain(%q): expected error", in)
		}
	}
}

func TestKnownList(t *testing.T) {
	known := Known()
	sort.Strings(known)
	want := "com,de,dev,io,net,nl,org,sh,uk"
	if got := strings.Join(known, ","); got != want {
		t.Errorf("known list %q, want %q", got, want)
	}
}
