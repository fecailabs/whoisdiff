package mode

import (
	"flag"
	"io"
	"strings"

	"github.com/fecailabs/whoisdiff/internal/client"
	"github.com/fecailabs/whoisdiff/internal/render"
	"github.com/fecailabs/whoisdiff/internal/reverse"
)

func RunReverse(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("reverse", flag.ContinueOnError)
	o := newOptions(fs)
	fs.StringVar(&o.Query, "query", "", "reverse query string")
	if code, ok := parseArgs(fs, args, o, stdout, stderr, "reverse"); !ok {
		return code
	}
	if o.Server == "" {
		return usageErr(stderr, "reverse requires --server")
	}
	if o.Query == "" {
		return usageErr(stderr, "reverse requires --query")
	}
	c := &client.Client{Server: o.Server, Port: o.Port, Timeout: o.Timeout}
	diag(o, stderr, "reverse query via %s", c.Addr())
	raw, err := c.Query(o.Query)
	if err != nil {
		return fail(stderr, "%v", err)
	}
	if o.Raw {
		return emit(o, stdout, stderr, []byte(raw))
	}
	domains := reverse.Extract(raw)
	var content []byte
	if o.JSON {
		content, err = render.JSON(render.ReverseResult{Server: c.Addr(), Query: o.Query, Domains: domains, Count: len(domains)})
		if err != nil {
			return fail(stderr, "%v", err)
		}
	} else {
		content = []byte(strings.Join(domains, "\n"))
		if len(domains) > 0 {
			content = append(content, '\n')
		}
	}
	return emit(o, stdout, stderr, content)
}
