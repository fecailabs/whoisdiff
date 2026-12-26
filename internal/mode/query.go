package mode

import (
	"flag"
	"io"

	"github.com/fecailabs/whoisdiff/internal/client"
	"github.com/fecailabs/whoisdiff/internal/parser"
	"github.com/fecailabs/whoisdiff/internal/render"
	"github.com/fecailabs/whoisdiff/internal/servermap"
)

func RunQuery(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("query", flag.ContinueOnError)
	o := newOptions(fs)
	fs.StringVar(&o.Domain, "domain", "", "domain to query")
	if code, ok := parseArgs(fs, args, o, stdout, stderr, "query"); !ok {
		return code
	}
	if o.Domain == "" {
		return usageErr(stderr, "query requires --domain")
	}
	server, err := resolveServer(o.Domain, o.Server)
	if err != nil {
		return fail(stderr, "%v", err)
	}
	first := &client.Client{Server: server, Port: o.Port, Timeout: o.Timeout}
	diag(o, stderr, "query %s via %s", o.Domain, first.Addr())
	raw, err := first.Query(o.Domain)
	if err != nil {
		return fail(stderr, "%v", err)
	}
	if o.Raw {
		return emit(o, stdout, stderr, []byte(raw))
	}
	rec := parser.Parse(raw)
	followed := false
	if !o.Thin && rec.ReferralServer != "" {
		host, port := client.SplitServer(rec.ReferralServer)
		if host != "" && referralAddr(host, port, o.Port) != first.Addr() {
			second := &client.Client{Server: host, Port: portOr(port, o.Port), Timeout: o.Timeout}
			diag(o, stderr, "following referral to %s", second.Addr())
			thickRaw, err := second.Query(o.Domain)
			if err != nil {
				diag(o, stderr, "referral query failed: %v", err)
			} else {
				rec = parser.Merge(rec, parser.Parse(thickRaw))
				followed = true
			}
		}
	}
	return emitParsed(o, stdout, stderr, rec, &render.QueryResult{
		Server:           first.Addr(),
		ReferralServer:   rec.ReferralServer,
		ReferralFollowed: followed,
		Record:           rec,
	})
}

func resolveServer(domain, override string) (string, error) {
	if override != "" {
		return override, nil
	}
	return servermap.ForDomain(domain)
}

func portOr(port, fallback int) int {
	if port > 0 {
		return port
	}
	return fallback
}

func referralAddr(host string, port, fallback int) string {
	return (&client.Client{Server: host, Port: portOr(port, fallback)}).Addr()
}
