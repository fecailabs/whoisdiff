package render

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/fecailabs/whoisdiff/internal/diff"
	"github.com/fecailabs/whoisdiff/internal/parser"
)

const labelWidth = 16

type QueryResult struct {
	Server           string `json:"server"`
	ReferralServer   string `json:"referral_server,omitempty"`
	ReferralFollowed bool   `json:"referral_followed"`
	*parser.Record
}

type ReverseResult struct {
	Server  string   `json:"server"`
	Query   string   `json:"query"`
	Domains []string `json:"domains"`
	Count   int      `json:"count"`
}

type DiffResult struct {
	Differences []diff.Difference `json:"differences"`
	Count       int               `json:"count"`
}

func RecordText(r *parser.Record) string {
	var b strings.Builder
	line := func(label, value string) {
		if value != "" {
			fmt.Fprintf(&b, "%-*s %s\n", labelWidth, label+":", value)
		}
	}
	line("domain", r.Domain)
	line("registrar", r.Registrar)
	line("registrar url", r.RegistrarURL)
	line("abuse email", r.RegistrarAbuseEmail)
	line("iana id", r.RegistrarIANAID)
	line("created", r.Created)
	line("updated", r.Updated)
	line("expires", r.Expires)
	line("registrant org", r.RegistrantOrg)
	for _, s := range r.Statuses {
		line("status", s)
	}
	for _, ns := range r.NameServers {
		line("nameserver", ns)
	}
	line("referral server", r.ReferralServer)
	return b.String()
}

func DiffText(diffs []diff.Difference) string {
	var b strings.Builder
	for _, d := range diffs {
		switch d.Kind {
		case "added":
			fmt.Fprintf(&b, "%s added: %s\n", d.Field, d.New)
		case "removed":
			fmt.Fprintf(&b, "%s removed: %s\n", d.Field, d.Old)
		default:
			fmt.Fprintf(&b, "%s: %s -> %s\n", d.Field, d.Old, d.New)
		}
	}
	if b.Len() == 0 {
		b.WriteString("no differences\n")
	}
	return b.String()
}

func JSON(v any) ([]byte, error) {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(data, '\n'), nil
}

func Colorize(text string) string {
	var b strings.Builder
	for _, line := range strings.Split(strings.TrimSuffix(text, "\n"), "\n") {
		switch {
		case strings.Contains(line, " added:"):
			fmt.Fprintf(&b, "\x1b[32m%s\x1b[0m\n", line)
		case strings.Contains(line, " removed:"):
			fmt.Fprintf(&b, "\x1b[31m%s\x1b[0m\n", line)
		default:
			fmt.Fprintf(&b, "\x1b[33m%s\x1b[0m\n", line)
		}
	}
	return b.String()
}

func UseColor(w io.Writer, noColor bool) bool {
	if noColor {
		return false
	}
	f, ok := w.(*os.File)
	if !ok {
		return false
	}
	info, err := f.Stat()
	if err != nil {
		return false
	}
	return info.Mode()&os.ModeCharDevice != 0
}
