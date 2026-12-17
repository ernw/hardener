package executor

import (
	"strings"
	"testing"

	"hardener/internal/config"
)

func TestMakeScoringsReportsPerLevelRates(t *testing.T) {
	results := []config.SuiteResult{
		{Title: "s", Checks: []config.CheckResult{
			{ID: "b1", SecurityLevel: "baseline", Passed: true},
			{ID: "b2", SecurityLevel: "baseline"},
			{ID: "b3", SecurityLevel: "baseline", Manual: true},
			{ID: "b4", SecurityLevel: "baseline", Skipped: true},
			{ID: "m1", SecurityLevel: "medium", Passed: true},
			{ID: "o1", SecurityLevel: "optional"},
			{ID: "o2", SecurityLevel: "optional", Passed: true},
		}},
	}
	logs := captureLog(t, func() { MakeScorings(results, nil) })
	out := strings.Join(logs["summary"], "\n")
	for _, want := range []string{
		"baseline: 1/2 (50.00%)",
		"medium: 1/1 (100.00%)",
		"optional: 1/2 (50.00%)",
		"Check pass rate (unweighted, all levels): 3/5 (60.00%)",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("scoring missing %q:\n%s", want, out)
		}
	}
	// An audit records no fixes, so it prints no fix rate.
	if strings.Contains(out, "Fix success rate") {
		t.Errorf("audit printed a fix rate:\n%s", out)
	}
}

func TestMakeScoringsFixVerifiedIsNotAPass(t *testing.T) {
	// A fix counts as a pass only in the next audit; the run's rate keeps
	// describing the state the audit found (dashboard semantics).
	results := []config.SuiteResult{{Title: "s", Checks: []config.CheckResult{
		{ID: "f1", SecurityLevel: "baseline", FixApplied: true, FixVerified: true},
	}}}
	logs := captureLog(t, func() { MakeScorings(results, map[string]bool{"f1": true}) })
	out := strings.Join(logs["summary"], "\n")
	if !strings.Contains(out, "baseline: 0/1 (0.00%)") {
		t.Errorf("fixed check counted as a pass:\n%s", out)
	}
	if !strings.Contains(out, "Fix success rate (verified by re-check): 100.00%") {
		t.Errorf("fix rate missing:\n%s", out)
	}
}
