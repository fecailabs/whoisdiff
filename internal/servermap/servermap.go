package servermap

import (
	"fmt"
	"strings"
)

var servers = map[string]string{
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

func ForDomain(domain string) (string, error) {
	cleaned := strings.TrimSuffix(strings.ToLower(strings.TrimSpace(domain)), ".")
	labels := strings.Split(cleaned, ".")
	if len(labels) == 0 || labels[len(labels)-1] == "" {
		return "", fmt.Errorf("cannot read tld from domain %q; pass --server", domain)
	}
	tld := labels[len(labels)-1]
	if server, ok := servers[tld]; ok {
		return server, nil
	}
	return "", fmt.Errorf("no known whois server for tld %q; pass --server", tld)
}

func Known() []string {
	out := make([]string, 0, len(servers))
	for tld := range servers {
		out = append(out, tld)
	}
	return out
}
