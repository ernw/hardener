package executor

import (
	"strings"
	"testing"

	"hardener/internal/config"
)

func TestUrgencyNoteWordsEachLevel(t *testing.T) {
	cases := map[string]string{
		"baseline": "required control - fix now",
		"medium":   "recommended control - should be fixed",
		"high":     "high-security control - assess the risk before fixing",
		"optional": "optional control - not urgent, safe to defer",
		" High ":   "high-security control - assess the risk before fixing",
		"":         "",
		"hihg":     "",
	}
	for level, want := range cases {
		if got := UrgencyNote(level); got != want {
			t.Errorf("UrgencyNote(%q) = %q, want %q", level, got, want)
		}
	}
}

// gateResults covers every outcome class at every level, including the
// synthetic cases a real run cannot produce.
func gateResults() []config.SuiteResult {
	mk := func(id, level string, r config.CheckResult) config.SuiteResult {
		r.ID, r.SecurityLevel = id, level
		return config.SuiteResult{Title: "s", Checks: []config.CheckResult{r}}
	}
	return []config.SuiteResult{
		mk("base-fail", "baseline", config.CheckResult{}),
		mk("base-error", "baseline", config.CheckResult{Error: "boom"}),
		mk("base-pass", "baseline", config.CheckResult{Passed: true}),
		mk("base-manual", "baseline", config.CheckResult{Manual: true}),
		mk("base-skip", "baseline", config.CheckResult{Skipped: true}),
		mk("base-fixed", "baseline", config.CheckResult{FixVerified: true}),
		mk("base-ineffective", "baseline", config.CheckResult{FixApplied: true}),
		mk("med-fail", "medium", config.CheckResult{}),
		mk("high-error", "high", config.CheckResult{Error: "boom"}),
		mk("opt-fail", "optional", config.CheckResult{}),
		mk("nosuchlevel-fail", "hihg", config.CheckResult{}),
	}
}

func TestGateBlockedCountsOnlyFindingsAtOrBelowThreshold(t *testing.T) {
	results := gateResults()
	cases := []struct {
		failOn string
		want   int
	}{
		// baseline: base-fail, base-error, base-ineffective
		{"baseline", 3},
		// medium: + med-fail
		{"medium", 4},
		// high: + high-error
		{"high", 5},
		// optional: + opt-fail
		{"optional", 6},
		// manual, skipped and fixed checks never block; an unknown level
		// never blocks.
		{"hihg", 0},
		{"", 0},
	}
	for _, c := range cases {
		n, ids := GateBlocked(results, c.failOn)
		if n != c.want {
			t.Errorf("GateBlocked(%q) = %d (%v), want %d", c.failOn, n, ids, c.want)
		}
	}
}

func TestGateBlockedMarksNonPlainFailures(t *testing.T) {
	n, ids := GateBlocked(gateResults(), "baseline")
	if n != 3 || len(ids) != 3 {
		t.Fatalf("GateBlocked(baseline) = %d %v, want 3 ids", n, ids)
	}
	joined := strings.Join(ids, ", ")
	for _, want := range []string{"base-fail", "base-error (error)", "base-ineffective (fix not effective)"} {
		if !strings.Contains(joined, want) {
			t.Errorf("blocking ids missing %q: %v", want, ids)
		}
	}
}

func TestPrintUrgencyRecapGroupsByLevel(t *testing.T) {
	logs := captureLog(t, func() { PrintUrgencyRecap(gateResults()) })
	out := strings.Join(logs["summary"], "\n")
	for _, want := range []string{
		"MUST fix (baseline): base-fail, base-error (error), base-ineffective (fix not effective)",
		"SHOULD fix (medium): med-fail",
		"SHOULD fix (high): high-error (error)",
		"MAY (optional): opt-fail",
		"hihg (unknown level): nosuchlevel-fail",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("recap missing %q:\n%s", want, out)
		}
	}
}

func TestPrintUrgencyRecapCleanRun(t *testing.T) {
	results := []config.SuiteResult{{Title: "s", Checks: []config.CheckResult{
		{ID: "p", SecurityLevel: "baseline", Passed: true},
		{ID: "f", SecurityLevel: "optional", FixApplied: true, FixVerified: true},
	}}}
	logs := captureLog(t, func() { PrintUrgencyRecap(results) })
	out := strings.Join(logs["summary"], "\n")
	if !strings.Contains(out, "none") {
		t.Fatalf("clean run recap: %s", out)
	}
}

func TestManualRequiredListsOnlyBaselineManualChecks(t *testing.T) {
	results := append(gateResults(), config.SuiteResult{Checks: []config.CheckResult{
		{ID: "med-manual", SecurityLevel: "medium", Manual: true},
		{ID: "base-manual-skipped", SecurityLevel: "baseline", Manual: true, Skipped: true},
	}})
	if got := strings.Join(ManualRequired(results), ","); got != "base-manual" {
		t.Errorf("ManualRequired = %q, want %q", got, "base-manual")
	}
}
