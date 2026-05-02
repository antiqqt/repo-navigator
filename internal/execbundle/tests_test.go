package execbundle

import (
	"strings"
	"testing"
)

func TestRunGoTests_noop(t *testing.T) {
	rep, err := RunGoTests(t.TempDir(), "noop", "")
	if err != nil {
		t.Fatal(err)
	}
	if !rep.Succeeded {
		t.Fatal(rep)
	}
	if !strings.Contains(rep.Command, "noop") {
		t.Fatalf("%q", rep.Command)
	}
}
