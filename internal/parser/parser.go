package parser

import "strings"

type Record struct {
	Domain              string   `json:"domain,omitempty"`
	Registrar           string   `json:"registrar,omitempty"`
	RegistrarURL        string   `json:"registrar_url,omitempty"`
	RegistrarAbuseEmail string   `json:"registrar_abuse_email,omitempty"`
	RegistrarIANAID     string   `json:"registrar_iana_id,omitempty"`
	Created             string   `json:"created,omitempty"`
	Updated             string   `json:"updated,omitempty"`
	Expires             string   `json:"expires,omitempty"`
	Statuses            []string `json:"statuses,omitempty"`
	NameServers         []string `json:"name_servers,omitempty"`
	RegistrantOrg       string   `json:"registrant_org,omitempty"`
	ReferralServer      string   `json:"referral_server,omitempty"`
}

func Parse(raw string) *Record {
	rec := &Record{}
	lines := strings.Split(raw, "\n")
	for i := 0; i < len(lines); i++ {
		line := strings.TrimSpace(lines[i])
		if skip(line) {
			continue
		}
		idx := strings.Index(line, ":")
		if idx < 0 {
			continue
		}
		key := normalizeKey(line[:idx])
		values := []string{strings.TrimSpace(line[idx+1:])}
		if values[0] == "" && i+1 < len(lines) {
			if block, last := continuation(lines, i+1); len(block) > 0 {
				values = block
				i = last
			}
		}
		for _, value := range values {
			if value != "" {
				rec.apply(key, value)
			}
		}
	}
	return rec
}

func skip(line string) bool {
	return line == "" || strings.HasPrefix(line, "%") || strings.HasPrefix(line, "#")
}

func continuation(lines []string, start int) ([]string, int) {
	block := []string{}
	j := start
	for j < len(lines) {
		next := strings.TrimSpace(lines[j])
		if next == "" || strings.Contains(next, ":") || skip(next) {
			break
		}
		block = append(block, next)
		j++
	}
	return block, j - 1
}

func normalizeKey(s string) string {
	return strings.Join(strings.Fields(strings.ToLower(s)), " ")
}

func (r *Record) apply(key, value string) {
	switch key {
	case "domain name", "domain":
		setFirst(&r.Domain, value)
	case "registrar":
		setFirst(&r.Registrar, value)
	case "registrar url", "url":
		setFirst(&r.RegistrarURL, value)
	case "registrar whois server", "whois server":
		setFirst(&r.ReferralServer, value)
	case "registrar abuse contact email", "registrar abuse email", "abuse contact email", "abuse email":
		setFirst(&r.RegistrarAbuseEmail, value)
	case "registrar iana id", "iana id":
		setFirst(&r.RegistrarIANAID, value)
	case "creation date", "created", "created date", "registered on", "registration date":
		setFirst(&r.Created, value)
	case "updated date", "updated on", "last updated", "last modified", "changed":
		setFirst(&r.Updated, value)
	case "registry expiry date", "expiry date", "expiry", "expiration date", "expires", "expires on", "paid till":
		setFirst(&r.Expires, value)
	case "domain status", "status", "registration status":
		if s := normalizeStatus(value); s != "" {
			r.Statuses = appendUnique(r.Statuses, s)
		}
	case "name server", "nameserver", "name servers", "nserver", "nameservers":
		fields := strings.Fields(value)
		if len(fields) > 0 {
			ns := strings.TrimSuffix(strings.ToLower(fields[0]), ".")
			if ns != "" {
				r.NameServers = appendUnique(r.NameServers, ns)
			}
		}
	case "registrant organization", "registrant organisation", "registrant":
		setFirst(&r.RegistrantOrg, value)
	}
}

func Merge(thin, thick *Record) *Record {
	if thin == nil {
		return thick
	}
	if thick == nil {
		return thin
	}
	return &Record{
		Domain:              pick(thin.Domain, thick.Domain),
		Registrar:           pick(thin.Registrar, thick.Registrar),
		RegistrarURL:        pick(thin.RegistrarURL, thick.RegistrarURL),
		RegistrarAbuseEmail: pick(thin.RegistrarAbuseEmail, thick.RegistrarAbuseEmail),
		RegistrarIANAID:     pick(thin.RegistrarIANAID, thick.RegistrarIANAID),
		Created:             pick(thin.Created, thick.Created),
		Updated:             pick(thin.Updated, thick.Updated),
		Expires:             pick(thin.Expires, thick.Expires),
		RegistrantOrg:       pick(thin.RegistrantOrg, thick.RegistrantOrg),
		ReferralServer:      pick(thick.ReferralServer, thin.ReferralServer),
		Statuses:            pickList(thick.Statuses, thin.Statuses),
		NameServers:         pickList(thick.NameServers, thin.NameServers),
	}
}

func pick(a, b string) string {
	if b != "" {
		return b
	}
	return a
}

func pickList(primary, fallback []string) []string {
	if len(primary) > 0 {
		return primary
	}
	return fallback
}

func setFirst(dst *string, value string) {
	if *dst == "" {
		*dst = value
	}
}

func appendUnique(list []string, value string) []string {
	for _, item := range list {
		if item == value {
			return list
		}
	}
	return append(list, value)
}

func normalizeStatus(value string) string {
	fields := strings.Fields(value)
	for i, f := range fields {
		if strings.Contains(strings.ToLower(f), "http") {
			return strings.Join(fields[:i], " ")
		}
	}
	return strings.Join(fields, " ")
}
