package mode

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"time"

	"github.com/fecailabs/whoisdiff/internal/usage"
)

type Options struct {
	Server  string
	Port    int
	Raw     bool
	Thin    bool
	JSON    bool
	Out     string
	Timeout time.Duration
	Quiet   bool
	NoColor bool
	Domain  string
	File    string
	Query   string
	FileA   string
	FileB   string
}

func newOptions(fs *flag.FlagSet) *Options {
	o := &Options{Port: 43, Timeout: 10 * time.Second}
	fs.SetOutput(io.Discard)
	fs.StringVar(&o.Server, "server", "", "whois server host or host:port")
	fs.IntVar(&o.Port, "p", 43, "tcp port")
	fs.BoolVar(&o.Raw, "raw", false, "print raw content untouched")
	fs.BoolVar(&o.Thin, "thin", false, "do not follow registrar referrals")
	fs.BoolVar(&o.JSON, "json", false, "emit json output")
	fs.StringVar(&o.Out, "o", "", "write output to file")
	fs.DurationVar(&o.Timeout, "t", 10*time.Second, "network timeout")
	fs.BoolVar(&o.Quiet, "q", false, "suppress stderr diagnostics")
	fs.BoolVar(&o.NoColor, "nc", false, "disable colour")
	return o
}

func parseArgs(fs *flag.FlagSet, args []string, o *Options, stdout, stderr io.Writer, name string) (int, bool) {
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			fmt.Fprint(stdout, usage.Text)
			return 0, false
		}
		return usageErr(stderr, "%s: %v", name, err), false
	}
	return 0, true
}
