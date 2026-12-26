package mode

import (
	"flag"
	"io"
	"os"

	"github.com/fecailabs/whoisdiff/internal/parser"
)

func RunParse(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("parse", flag.ContinueOnError)
	o := newOptions(fs)
	fs.StringVar(&o.File, "f", "", "saved whois response file")
	if code, ok := parseArgs(fs, args, o, stdout, stderr, "parse"); !ok {
		return code
	}
	if o.File == "" {
		return usageErr(stderr, "parse requires -f FILE")
	}
	raw, err := os.ReadFile(o.File)
	if err != nil {
		return fail(stderr, "read %s: %v", o.File, err)
	}
	if o.Raw {
		return emit(o, stdout, stderr, raw)
	}
	return emitParsed(o, stdout, stderr, parser.Parse(string(raw)), nil)
}
