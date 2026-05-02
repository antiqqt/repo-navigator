package llm

import (
	"strings"
	"testing"
)

func TestTruncate(t *testing.T) {
	if truncate("abc", 10) != "abc" {
		t.Fatal(truncate("abc", 10))
	}
	s := truncate(strings.Repeat("x", 20), 5)
	if len(s) <= 5 || !strings.Contains(s, "truncated") {
		t.Fatalf("want truncation suffix, got %q", s)
	}
}

func TestExtractFinalDiff(t *testing.T) {
	const body = `
preamble
<<<FINAL_DIFF_START>>>
diff --git a/foo b/foo
+ok
<<<FINAL_DIFF_END>>>
trail
`
	got := extractFinalDiff(body)
	if !strings.Contains(got, "diff --git") {
		t.Fatalf("got %q", got)
	}
	if strings.Contains(got, "preamble") {
		t.Fatalf("unexpected preamble in %q", got)
	}
	if extractFinalDiff("no markers") != "" {
		t.Fatal()
	}
	if extractFinalDiff("<<<FINAL_DIFF_START>>>only") != "" {
		t.Fatal()
	}
}
