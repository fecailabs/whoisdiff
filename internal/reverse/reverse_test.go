package reverse

import (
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

func TestExtractExact(t *testing.T) {
	got := Extract(reverseResponse)
	want := []string{"some-company.net", "somecompany.com", "somecompanyio.io"}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestExtractEmpty(t *testing.T) {
	for _, in := range []string{"", "nothing here", "1.2.3.4 is an ip", "::::"} {
		got := Extract(in)
		if got == nil {
			t.Errorf("Extract(%q) returned nil, want empty slice", in)
		}
		if len(got) != 0 {
			t.Errorf("Extract(%q) = %v, want empty", in, got)
		}
	}
}

func TestExtractNormalizesCaseAndDedups(t *testing.T) {
	in := "MiXeD.Example.COM\nmixed.example.com\nMIXED.EXAMPLE.COM.\n"
	got := Extract(in)
	if strings.Join(got, ",") != "mixed.example.com" {
		t.Errorf("got %v, want [mixed.example.com]", got)
	}
}

func TestExtractSubdomainsAndPunctuation(t *testing.T) {
	in := "host: mail.somecompany.com, ns1.somecompany.com.\n"
	got := Extract(in)
	want := []string{"mail.somecompany.com", "ns1.somecompany.com"}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Errorf("got %v, want %v", got, want)
	}
}
