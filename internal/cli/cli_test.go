package cli

import (
	"bytes"
	"context"
	"strings"
	"testing"
)

func run(args ...string) (code int, stdout, stderr string) {
	var out, errOut bytes.Buffer
	code = Run(context.Background(), args, &out, &errOut)
	return code, out.String(), errOut.String()
}

func TestVersion(t *testing.T) {
	code, out, errOut := run("version")
	if code != 0 || !strings.HasPrefix(out, "gowall ") || errOut != "" {
		t.Errorf("Run(version) = %d, %q, %q; want 0, \"gowall ...\", \"\"", code, out, errOut)
	}
}

func TestUnknownCommand(t *testing.T) {
	code, out, errOut := run("nope")
	if code != 2 || out != "" || !strings.Contains(errOut, `unknown command "nope"`) {
		t.Errorf("Run(nope) = %d, %q, %q; want 2, \"\", unknown command", code, out, errOut)
	}
}
