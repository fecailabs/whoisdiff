package cli

import (
	"fmt"
	"io"

	"github.com/fecailabs/whoisdiff/internal/mode"
	"github.com/fecailabs/whoisdiff/internal/usage"
)

const Version = "0.1.0"

func Run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(stderr, usage.Text)
		return 2
	}
	switch args[0] {
	case "query":
		return mode.RunQuery(args[1:], stdout, stderr)
	case "parse":
		return mode.RunParse(args[1:], stdout, stderr)
	case "reverse":
		return mode.RunReverse(args[1:], stdout, stderr)
	case "diff":
		return mode.RunDiff(args[1:], stdout, stderr)
	case "-version", "--version", "version":
		fmt.Fprintf(stdout, "whoisdiff version %s\n", Version)
		return 0
	case "-h", "--help", "help":
		fmt.Fprint(stdout, usage.Text)
		return 0
	default:
		fmt.Fprintf(stderr, "whoisdiff: unknown mode %q\n", args[0])
		fmt.Fprint(stderr, usage.Text)
		return 2
	}
}
