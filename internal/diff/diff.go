package diff

import (
	"slices"

	"github.com/fecailabs/whoisdiff/internal/parser"
)

type Difference struct {
	Field string `json:"field"`
	Kind  string `json:"kind"`
	Old   string `json:"old"`
	New   string `json:"new"`
}

func Compare(a, b *parser.Record) []Difference {
	out := []Difference{}
	pairs := []struct {
		field string
		oldV  string
		newV  string
	}{
		{"domain", a.Domain, b.Domain},
		{"registrar", a.Registrar, b.Registrar},
		{"registrar url", a.RegistrarURL, b.RegistrarURL},
		{"abuse email", a.RegistrarAbuseEmail, b.RegistrarAbuseEmail},
		{"iana id", a.RegistrarIANAID, b.RegistrarIANAID},
		{"created", a.Created, b.Created},
		{"updated", a.Updated, b.Updated},
		{"expiry", a.Expires, b.Expires},
		{"registrant org", a.RegistrantOrg, b.RegistrantOrg},
	}
	for _, p := range pairs {
		if p.oldV == p.newV {
			continue
		}
		kind := "changed"
		switch {
		case p.oldV == "":
			kind = "added"
		case p.newV == "":
			kind = "removed"
		}
		out = append(out, Difference{Field: p.field, Kind: kind, Old: p.oldV, New: p.newV})
	}
	out = append(out, listDiffs("nameserver", a.NameServers, b.NameServers)...)
	out = append(out, listDiffs("status", a.Statuses, b.Statuses)...)
	return out
}

func listDiffs(field string, oldList, newList []string) []Difference {
	out := []Difference{}
	for _, v := range oldList {
		if !slices.Contains(newList, v) {
			out = append(out, Difference{Field: field, Kind: "removed", Old: v})
		}
	}
	for _, v := range newList {
		if !slices.Contains(oldList, v) {
			out = append(out, Difference{Field: field, Kind: "added", New: v})
		}
	}
	return out
}
