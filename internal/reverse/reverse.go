package reverse

import (
	"regexp"
	"sort"
	"strings"
)

var pattern = regexp.MustCompile(`(?i)\b(?:[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?\.)+[a-z]{2,63}\b`)

func Extract(response string) []string {
	seen := make(map[string]bool)
	domains := []string{}
	for _, line := range strings.Split(response, "\n") {
		for _, m := range pattern.FindAllString(line, -1) {
			d := strings.ToLower(m)
			if !seen[d] {
				seen[d] = true
				domains = append(domains, d)
			}
		}
	}
	sort.Strings(domains)
	return domains
}
