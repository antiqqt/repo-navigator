package orchestrator

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestFingerprint_stable(t *testing.T) {
	a := Fingerprint("x", "y")
	b := Fingerprint("x", "y")
	if a != b {
		t.Fatalf("expected stable fingerprint: %s vs %s", a, b)
	}
	d := Fingerprint("y", "x")
	if d == a {
		t.Fatalf("order should matter")
	}
}

func TestAppendDedupe(t *testing.T) {
	seen := map[string]struct{}{}
	list := []string{}
	list = AppendDedupe(list, seen, "first")
	list = AppendDedupe(list, seen, "first")
	list = AppendDedupe(list, seen, "second")

	if len(list) != 3 {
		t.Fatalf("len=%d want 3 got %v", len(list), list)
	}
	if list[1] != "Deduped noisy feedback: escalate strategy instead of repeating the same failing move." {
		t.Fatalf("unexpected dedupe sentinel: %q", list[1])
	}

	list2 := AppendDedupe(nil, seen, "")
	if len(list2) != 0 {
		t.Fatalf("empty hint must no-op")
	}
}

func TestFormatSandboxHint(t *testing.T) {
	s := FormatSandboxHint(3, "out", "sig1")
	var m map[string]string
	if err := json.Unmarshal([]byte(s), &m); err != nil {
		t.Fatal(err)
	}
	if m["kind"] != "sandbox_test_failure" || m["sig"] != "sig1" || m["sandbox"] != "out" {
		t.Fatalf("unexpected map: %+v", m)
	}
	if !strings.Contains(m["strategy"], "run_tests") {
		t.Fatalf("strategy: %q", m["strategy"])
	}
}
