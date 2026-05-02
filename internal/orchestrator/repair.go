package orchestrator

import (
	"encoding/json"
	"hash/fnv"
	"strconv"
)

// Fingerprint merges arbitrary strings into short dedupe IDs for guidance feedback.
func Fingerprint(parts ...string) string {
	h := fnv.New64a()
	for _, p := range parts {
		_, _ = h.Write([]byte(p))
		_, _ = h.Write([]byte{0xff})
	}
	return strconv.FormatUint(h.Sum64(), 36)
}

// AppendDedupe avoids flooding the coder with repeats of an identical remediation hint.
func AppendDedupe(list []string, seen map[string]struct{}, hint string) []string {
	if hint == "" {
		return list
	}
	sig := Fingerprint(hint)
	if _, ok := seen[sig]; ok {
		list = append(list, "Deduped noisy feedback: escalate strategy instead of repeating the same failing move.")
		return list
	}
	seen[sig] = struct{}{}
	list = append(list, hint)
	return list
}

// FormatSandboxHint composes deterministic repair guidance referencing exit output.
func FormatSandboxHint(exitCode int, stdoutSnippet string, dedupeSIG string) string {
	b, _ := json.Marshal(map[string]string{
		"kind":     "sandbox_test_failure",
		"sig":      dedupeSIG,
		"sandbox":  stdoutSnippet,
		"strategy": "Read failing tests/logs, revise patch, rerun run_tests selectively.",
	})
	return string(b)
}
