package cli

import (
	"bytes"
	"strings"
	"testing"
)

func TestVersionFlag(t *testing.T) {
	var out, errBuf bytes.Buffer
	if code := Run([]string{"-version"}, &out, &errBuf); code != 0 {
		t.Fatalf("exit code %d, want 0", code)
	}
	if out.String() != "whoisdiff version 0.1.0\n" {
		t.Errorf("got %q, want %q", out.String(), "whoisdiff version 0.1.0\n")
	}
	if errBuf.Len() != 0 {
		t.Errorf("stderr not empty: %q", errBuf.String())
	}
}

func TestVersionAlias(t *testing.T) {
	for _, arg := range []string{"--version", "version"} {
		var out, errBuf bytes.Buffer
		if code := Run([]string{arg}, &out, &errBuf); code != 0 {
			t.Fatalf("%s: exit code %d, want 0", arg, code)
		}
		if !strings.Contains(out.String(), "whoisdiff version 0.1.0") {
			t.Errorf("%s: bad output %q", arg, out.String())
		}
	}
}

func TestHelpFlag(t *testing.T) {
	var out, errBuf bytes.Buffer
	if code := Run([]string{"help"}, &out, &errBuf); code != 0 {
		t.Fatalf("exit code %d, want 0", code)
	}
	for _, want := range []string{"usage:", "query", "parse", "reverse", "diff", "--server", "-version"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("usage missing %q", want)
		}
	}
}

func TestNoArgsPrintsUsageToStderr(t *testing.T) {
	var out, errBuf bytes.Buffer
	if code := Run(nil, &out, &errBuf); code != 2 {
		t.Fatalf("exit code %d, want 2", code)
	}
	if !strings.Contains(errBuf.String(), "usage:") {
		t.Errorf("stderr missing usage, got %q", errBuf.String())
	}
}

func TestUnknownMode(t *testing.T) {
	var out, errBuf bytes.Buffer
	if code := Run([]string{"frobnicate"}, &out, &errBuf); code != 2 {
		t.Fatalf("exit code %d, want 2", code)
	}
	if !strings.Contains(errBuf.String(), `unknown mode "frobnicate"`) {
		t.Errorf("stderr missing unknown mode, got %q", errBuf.String())
	}
}
