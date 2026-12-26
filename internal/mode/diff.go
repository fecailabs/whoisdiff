package mode

import (
	"flag"
	"io"
	"os"

	"github.com/fecailabs/whoisdiff/internal/diff"
	"github.com/fecailabs/whoisdiff/internal/parser"
	"github.com/fecailabs/whoisdiff/internal/render"
)

func RunDiff(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("diff", flag.ContinueOnError)
	o := newOptions(fs)
	fs.StringVar(&o.FileA, "a", "", "old snapshot file")
	fs.StringVar(&o.FileB, "b", "", "new snapshot file")
	if code, ok := parseArgs(fs, args, o, stdout, stderr, "diff"); !ok {
		return code
	}
	if o.FileA == "" || o.FileB == "" {
		return usageErr(stderr, "diff requires -a OLD and -b NEW")
	}
	rawA, err := os.ReadFile(o.FileA)
	if err != nil {
		return fail(stderr, "read %s: %v", o.FileA, err)
	}
	rawB, err := os.ReadFile(o.FileB)
	if err != nil {
		return fail(stderr, "read %s: %v", o.FileB, err)
	}
	differences := diff.Compare(parser.Parse(string(rawA)), parser.Parse(string(rawB)))
	var content []byte
	if o.JSON {
		content, err = render.JSON(render.DiffResult{Differences: differences, Count: len(differences)})
		if err != nil {
			return fail(stderr, "%v", err)
		}
	} else {
		text := render.DiffText(differences)
		if len(differences) > 0 && render.UseColor(stdout, o.NoColor) {
			text = render.Colorize(text)
		}
		content = []byte(text)
	}
	if code := emit(o, stdout, stderr, content); code != 0 {
		return code
	}
	if len(differences) > 0 {
		return 1
	}
	return 0
}
