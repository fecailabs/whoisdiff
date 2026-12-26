package mode

import (
	"fmt"
	"io"
	"os"

	"github.com/fecailabs/whoisdiff/internal/parser"
	"github.com/fecailabs/whoisdiff/internal/render"
)

func emit(o *Options, stdout, stderr io.Writer, content []byte) int {
	if o.Out != "" {
		if err := os.WriteFile(o.Out, content, 0600); err != nil {
			return fail(stderr, "write %s: %v", o.Out, err)
		}
		return 0
	}
	if _, err := stdout.Write(content); err != nil {
		return fail(stderr, "write stdout: %v", err)
	}
	return 0
}

func emitParsed(o *Options, stdout, stderr io.Writer, rec *parser.Record, meta *render.QueryResult) int {
	var content []byte
	var err error
	if o.JSON {
		var payload any = rec
		if meta != nil {
			payload = meta
		}
		content, err = render.JSON(payload)
	} else {
		content = []byte(render.RecordText(rec))
	}
	if err != nil {
		return fail(stderr, "%v", err)
	}
	return emit(o, stdout, stderr, content)
}

func diag(o *Options, stderr io.Writer, format string, args ...any) {
	if !o.Quiet {
		fmt.Fprintf(stderr, "whoisdiff: "+format+"\n", args...)
	}
}

func fail(stderr io.Writer, format string, args ...any) int {
	fmt.Fprintf(stderr, "whoisdiff: "+format+"\n", args...)
	return 1
}

func usageErr(stderr io.Writer, format string, args ...any) int {
	fmt.Fprintf(stderr, "whoisdiff: "+format+"\n", args...)
	fmt.Fprintln(stderr, "whoisdiff: run 'whoisdiff help' for usage")
	return 2
}
