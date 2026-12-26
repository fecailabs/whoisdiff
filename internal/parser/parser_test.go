package parser

import (
	"strings"
	"testing"
)

const verisignThin = `Domain Name: EXAMPLE.COM
Registry Domain ID: 2336799_DOMAIN_COM-VRSN
Registrar WHOIS Server: whois.registrar.example
Registrar URL: https://www.registrar.example
Updated Date: 2024-06-01T12:00:00Z
Creation Date: 2020-01-01T12:00:00Z
Registry Expiry Date: 2025-01-01T12:00:00Z
Registrar: Example Registrar, Inc.
Registrar IANA ID: 168
Registrar Abuse Contact Email: abuse@registrar.example
Registrar Abuse Contact Phone: +1.5551234567
Domain Status: clientDeleteProhibited https://icann.org/epp#clientDeleteProhibited
Domain Status: clientTransferProhibited https://icann.org/epp#clientTransferProhibited
Name Server: NS1.EXAMPLE.COM
Name Server: NS2.EXAMPLE.COM
DNSSEC: unsigned
URL of the ICANN Whois Inaccuracy Complaint Form: https://www.icann.org/wicf/
Last update of whois database: 2025-12-20T10:00:00Z <<< 1.11
`

const registrarThick = `Domain Name: example.com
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

const ianaStyle = `% IANA WHOIS server
% for more information on IANA, visit https://www.iana.org
% This query returned 1 object

domain:       EXAMPLE.COM
organisation: Internet Assigned Numbers Authority
created:      1995-08-14T04:00:00Z
changed:      2024-08-14T04:00:00Z
expires:      2026-08-14T04:00:00Z

whois server: whois.registrar.example

Domain status: serverDeleteProhibited https://icann.org/epp#serverDeleteProhibited
`

const nicStyle = `Domain Name: example.dev
Registry Domain ID: 123456789-DEV
Registrar: Google LLC
Registrar URL: https://domains.google
Registrar IANA ID: 895
Registrar Abuse Contact Email: registrar-abuse@google.com
Domain Status: clientTransferProhibited https://icann.org/epp#clientTransferProhibited
Name Server: ns-cloud-a1.googledomains.com
Name Server: ns-cloud-a2.googledomains.com
Registrant Organization: Acme Corp
Creation Date: 2023-03-01T00:00:00Z
Registry Expiry Date: 2027-03-01T00:00:00Z
Updated Date: 2025-02-15T00:00:00Z
`

const nominetStyle = `    Domain name:
        example.co.uk

    Registrant:
        Example Trading Ltd

    Registrant type:
        UK Limited Company, (Company number: 01234567)

    Registrar:
        Nominet Registrar Example [Tag = EXAMPLETAG]
        URL: https://www.exampletag.co.uk

    Relevant dates:
        Registered on: 01-Feb-2019
        Expiry date:  01-Feb-2027
        Last updated:  05-Mar-2025

    Registration status:
        Registered until expiry date.

    Name servers:
        ns1.examplehosting.co.uk        213.248.199.16
        ns2.examplehosting.co.uk        213.248.199.17
`

func TestParseVerisignThin(t *testing.T) {
	rec := Parse(verisignThin)
	if rec.Domain != "EXAMPLE.COM" {
		t.Errorf("domain %q", rec.Domain)
	}
	if rec.Registrar != "Example Registrar, Inc." {
		t.Errorf("registrar %q", rec.Registrar)
	}
	if rec.RegistrarURL != "https://www.registrar.example" {
		t.Errorf("registrar url %q", rec.RegistrarURL)
	}
	if rec.ReferralServer != "whois.registrar.example" {
		t.Errorf("referral %q", rec.ReferralServer)
	}
	if rec.RegistrarAbuseEmail != "abuse@registrar.example" {
		t.Errorf("abuse %q", rec.RegistrarAbuseEmail)
	}
	if rec.RegistrarIANAID != "168" {
		t.Errorf("iana id %q", rec.RegistrarIANAID)
	}
	if rec.Created != "2020-01-01T12:00:00Z" {
		t.Errorf("created %q", rec.Created)
	}
	if rec.Updated != "2024-06-01T12:00:00Z" {
		t.Errorf("updated %q, whois db timestamp leaked", rec.Updated)
	}
	if rec.Expires != "2025-01-01T12:00:00Z" {
		t.Errorf("expires %q", rec.Expires)
	}
	if rec.RegistrantOrg != "" {
		t.Errorf("registrant org %q, thin response has none", rec.RegistrantOrg)
	}
	wantStatus := []string{"clientDeleteProhibited", "clientTransferProhibited"}
	if strings.Join(rec.Statuses, ",") != strings.Join(wantStatus, ",") {
		t.Errorf("statuses %v, want %v", rec.Statuses, wantStatus)
	}
	wantNS := []string{"ns1.example.com", "ns2.example.com"}
	if strings.Join(rec.NameServers, ",") != strings.Join(wantNS, ",") {
		t.Errorf("nameservers %v, want %v", rec.NameServers, wantNS)
	}
}

func TestParseRegistrarThick(t *testing.T) {
	rec := Parse(registrarThick)
	if rec.RegistrantOrg != "Example Organisation Ltd" {
		t.Errorf("registrant org %q", rec.RegistrantOrg)
	}
	if rec.Updated != "2024-06-02T09:30:00Z" {
		t.Errorf("updated %q", rec.Updated)
	}
	if rec.Registrar != "Example Registrar, Inc." {
		t.Errorf("registrar %q", rec.Registrar)
	}
	if rec.Domain != "example.com" {
		t.Errorf("domain %q", rec.Domain)
	}
}

func TestParseIANAStyle(t *testing.T) {
	rec := Parse(ianaStyle)
	if rec.Domain != "EXAMPLE.COM" {
		t.Errorf("domain %q", rec.Domain)
	}
	if rec.Created != "1995-08-14T04:00:00Z" {
		t.Errorf("created %q", rec.Created)
	}
	if rec.Updated != "2024-08-14T04:00:00Z" {
		t.Errorf("updated %q", rec.Updated)
	}
	if rec.Expires != "2026-08-14T04:00:00Z" {
		t.Errorf("expires %q", rec.Expires)
	}
	if rec.ReferralServer != "whois.registrar.example" {
		t.Errorf("referral %q", rec.ReferralServer)
	}
	if strings.Join(rec.Statuses, ",") != "serverDeleteProhibited" {
		t.Errorf("statuses %v", rec.Statuses)
	}
	if rec.RegistrantOrg != "" {
		t.Errorf("registrant org %q, iana organisation is not the registrant", rec.RegistrantOrg)
	}
}

func TestParseNICStyle(t *testing.T) {
	rec := Parse(nicStyle)
	if rec.Registrar != "Google LLC" {
		t.Errorf("registrar %q", rec.Registrar)
	}
	if rec.RegistrarAbuseEmail != "registrar-abuse@google.com" {
		t.Errorf("abuse %q", rec.RegistrarAbuseEmail)
	}
	if rec.RegistrantOrg != "Acme Corp" {
		t.Errorf("registrant org %q", rec.RegistrantOrg)
	}
	if rec.Expires != "2027-03-01T00:00:00Z" {
		t.Errorf("expires %q", rec.Expires)
	}
	wantNS := "ns-cloud-a1.googledomains.com,ns-cloud-a2.googledomains.com"
	if got := strings.Join(rec.NameServers, ","); got != wantNS {
		t.Errorf("nameservers %q, want %q", got, wantNS)
	}
	if strings.Join(rec.Statuses, ",") != "clientTransferProhibited" {
		t.Errorf("statuses %v", rec.Statuses)
	}
}

func TestParseNominetStyle(t *testing.T) {
	rec := Parse(nominetStyle)
	if rec.Domain != "example.co.uk" {
		t.Errorf("domain %q", rec.Domain)
	}
	if rec.RegistrantOrg != "Example Trading Ltd" {
		t.Errorf("registrant org %q", rec.RegistrantOrg)
	}
	if rec.Registrar != "Nominet Registrar Example [Tag = EXAMPLETAG]" {
		t.Errorf("registrar %q", rec.Registrar)
	}
	if rec.RegistrarURL != "https://www.exampletag.co.uk" {
		t.Errorf("registrar url %q", rec.RegistrarURL)
	}
	if rec.Created != "01-Feb-2019" {
		t.Errorf("created %q", rec.Created)
	}
	if rec.Expires != "01-Feb-2027" {
		t.Errorf("expires %q", rec.Expires)
	}
	if rec.Updated != "05-Mar-2025" {
		t.Errorf("updated %q", rec.Updated)
	}
	if strings.Join(rec.Statuses, "|") != "Registered until expiry date." {
		t.Errorf("statuses %v", rec.Statuses)
	}
	wantNS := "ns1.examplehosting.co.uk,ns2.examplehosting.co.uk"
	if got := strings.Join(rec.NameServers, ","); got != wantNS {
		t.Errorf("nameservers %q, want %q", got, wantNS)
	}
}

func TestParseMalformedInputs(t *testing.T) {
	inputs := map[string]string{
		"empty":        "",
		"binary":       "\x00\x01\x02\xff\xfe",
		"no colons":    "just some text without separators",
		"lone colon":   ":",
		"triple colon": ":::",
		"empty value":  "Domain Name: ",
		"notice only":  "% NOTICE: this line is a comment",
		"long junk":    strings.Repeat("garbage:", 500),
		"newlines":     "\n\n\n",
	}
	for name, in := range inputs {
		rec := Parse(in)
		if rec.Domain != "" || rec.Registrar != "" || rec.Expires != "" || rec.Created != "" {
			t.Errorf("%s: scalar fields populated from junk: %+v", name, rec)
		}
		if len(rec.Statuses) != 0 || len(rec.NameServers) != 0 {
			t.Errorf("%s: list fields populated from junk: %+v", name, rec)
		}
		if rec.ReferralServer != "" || rec.RegistrantOrg != "" {
			t.Errorf("%s: referral or org populated from junk: %+v", name, rec)
		}
	}
}

func TestStatusNormalization(t *testing.T) {
	cases := []struct{ in, want string }{
		{"clientDeleteProhibited https://icann.org/epp#clientDeleteProhibited", "clientDeleteProhibited"},
		{"clientTransferProhibited (https://icann.org/epp#clientTransferProhibited)", "clientTransferProhibited"},
		{"Renewal required.", "Renewal required."},
		{"ok", "ok"},
		{"https://icann.org/epp#only", ""},
	}
	for _, tc := range cases {
		rec := Parse("Domain Status: " + tc.in + "\n")
		got := ""
		if len(rec.Statuses) > 0 {
			got = rec.Statuses[0]
		}
		if got != tc.want {
			t.Errorf("status %q: got %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestNameServerDedupAndNormalize(t *testing.T) {
	in := "Name Server: NS1.X.COM\nName Server: ns1.x.com.\nName Server: NS2.X.com 192.0.2.1\nName Server: ns1.x.com\n"
	rec := Parse(in)
	want := "ns1.x.com,ns2.x.com"
	if got := strings.Join(rec.NameServers, ","); got != want {
		t.Errorf("nameservers %q, want %q", got, want)
	}
}

func TestMergeThinThick(t *testing.T) {
	thin := &Record{
		Domain:         "EXAMPLE.COM",
		ReferralServer: "whois.registrar.example",
		NameServers:    []string{"ns1.example.com"},
		Created:        "2020-01-01T12:00:00Z",
	}
	thick := &Record{
		Domain:         "example.com",
		Registrar:      "Example Registrar, Inc.",
		RegistrantOrg:  "Example Organisation Ltd",
		Updated:        "2024-06-02T09:30:00Z",
		NameServers:    []string{"ns1.example.com", "ns2.example.com"},
		ReferralServer: "whois.other.example",
	}
	m := Merge(thin, thick)
	if m.Domain != "example.com" {
		t.Errorf("domain %q", m.Domain)
	}
	if m.Registrar != "Example Registrar, Inc." {
		t.Errorf("registrar %q", m.Registrar)
	}
	if m.RegistrantOrg != "Example Organisation Ltd" {
		t.Errorf("registrant org %q", m.RegistrantOrg)
	}
	if m.Created != "2020-01-01T12:00:00Z" {
		t.Errorf("created %q", m.Created)
	}
	if m.ReferralServer != "whois.registrar.example" {
		t.Errorf("referral %q, thin referral must win over thick self reference", m.ReferralServer)
	}
	if strings.Join(m.NameServers, ",") != "ns1.example.com,ns2.example.com" {
		t.Errorf("nameservers %v", m.NameServers)
	}
	if Merge(nil, thick) != thick {
		t.Error("Merge(nil, thick) should return thick")
	}
	if Merge(thin, nil) != thin {
		t.Error("Merge(thin, nil) should return thin")
	}
}

func TestParseDocumentedKeysDoNotCrash(t *testing.T) {
	in := "Status: ACTIVE\nupdated on: 2025-01-01\nexpires on: 2026-01-01\nnserver: a.dns.example\npaid till: 2026-06-06\nabuse email: abuse@x.example\nwhois server: whois://whois.x.example:7000\n"
	rec := Parse(in)
	if strings.Join(rec.Statuses, ",") != "ACTIVE" {
		t.Errorf("statuses %v", rec.Statuses)
	}
	if rec.Updated != "2025-01-01" || rec.Expires != "2026-01-01" {
		t.Errorf("dates updated %q expires %q", rec.Updated, rec.Expires)
	}
	if strings.Join(rec.NameServers, ",") != "a.dns.example" {
		t.Errorf("nameservers %v", rec.NameServers)
	}
	if rec.ReferralServer != "whois://whois.x.example:7000" {
		t.Errorf("referral %q", rec.ReferralServer)
	}
}
