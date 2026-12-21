package executor

import (
	"fmt"
	"hardener/internal/config"
	"hardener/internal/scoring"
	"hardener/internal/ui"
	"maps"
	"slices"
	"strings"
)

func ratePct(passed, total int) float64 {
	if total == 0 {
		return 0
	}
	return float64(passed) / float64(total) * 100
}

// MakeScorings reports the check pass rate per security level and overall.
// Skipped and manual checks stay out of the rate, as they always have, and a
// fix counts as a pass only when its re-check passed - the next audit measures
// the resulting hardening. The overall rate is unweighted: one optional
// finding dents it exactly as much as one baseline finding, which is why the
// per-level rates come first and the overall one is labelled unweighted.
func MakeScorings(suiteResults []config.SuiteResult, fixesApplied map[string]bool) {
	type tally struct{ passed, total int }
	byLevel := map[string]*tally{}
	var overall tally
	for _, suite := range suiteResults {
		for _, r := range suite.Checks {
			if r.Skipped || r.SkippedDistro || r.SkippedMissing || r.Manual {
				continue
			}
			level := config.NormalizeSecurityLevel(r.SecurityLevel)
			t, ok := byLevel[level]
			if !ok {
				t = &tally{}
				byLevel[level] = t
			}
			t.total++
			overall.total++
			if r.Passed {
				t.passed++
				overall.passed++
			}
		}
	}
	var parts []string
	for _, level := range config.SecurityLevels {
		if t, ok := byLevel[level]; ok && t.total > 0 {
			parts = append(parts, fmt.Sprintf("%s: %d/%d (%.2f%%)", level, t.passed, t.total, ratePct(t.passed, t.total)))
			delete(byLevel, level)
		}
	}
	for _, level := range slices.Sorted(maps.Keys(byLevel)) {
		t := byLevel[level]
		if t.total == 0 {
			continue
		}
		name := level
		if name == "" {
			name = "(no level recorded)"
		}
		parts = append(parts, fmt.Sprintf("%s: %d/%d (%.2f%%)", name, t.passed, t.total, ratePct(t.passed, t.total)))
	}
	if overall.total > 0 {
		ui.PrintFinalInfo("Check pass rate - " + strings.Join(parts, ", "))
		ui.PrintFinalInfo(fmt.Sprintf("Check pass rate (unweighted, all levels): %d/%d (%.2f%%)", overall.passed, overall.total, ratePct(overall.passed, overall.total)))
	}
	// fixesApplied is empty for an audit, and for a fix run with nothing to
	// fix; a 0% fix rate would be meaningless there.
	fixScore := scoring.CalcFixScore(fixesApplied)
	if len(fixesApplied) > 0 {
		ui.PrintFinalInfo(fmt.Sprintf("Fix success rate (verified by re-check): %.2f%%", fixScore))
	}
}
