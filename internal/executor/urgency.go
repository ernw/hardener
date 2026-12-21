package executor

import (
	"hardener/internal/config"
	"hardener/internal/ui"
	"maps"
	"slices"
	"strings"
)

// UrgencyNote words a security level for an operator reading a finding: what
// the level means for how soon the control has to be in place. An optional
// control failing on an unmodified system is a deferrable hardening step, not
// a broken machine, and the wording says so.
func UrgencyNote(level string) string {
	switch config.NormalizeSecurityLevel(level) {
	case "baseline":
		return "required control - fix now"
	case "medium":
		return "recommended control - should be fixed"
	case "high":
		return "high-security control - assess the risk before fixing"
	case "optional":
		return "optional control - not urgent, safe to defer"
	default:
		return ""
	}
}

// urgencyLabel groups the levels for the findings recap: MUST for baseline,
// SHOULD for medium and high, MAY for optional.
func urgencyLabel(level string) string {
	switch config.NormalizeSecurityLevel(level) {
	case "baseline":
		return "MUST fix (baseline)"
	case "medium":
		return "SHOULD fix (medium)"
	case "high":
		return "SHOULD fix (high)"
	case "optional":
		return "MAY (optional)"
	default:
		if level == "" {
			return "no level recorded"
		}
		return level + " (unknown level)"
	}
}

// levelTag renders a check's security level for inline status lines.
func levelTag(level string) string {
	if l := config.NormalizeSecurityLevel(level); l != "" {
		return l
	}
	return "unclassified"
}

// outcomeClass mirrors the runner's and the dashboard's classification of a
// result, in the same order (internal/dashboard/model.go counts() and
// internal/dashboard/report.go resultMessage()).
type outcomeClass int

const (
	outcomePassed outcomeClass = iota
	outcomeFixed
	outcomeManual
	outcomeSkipped
	outcomeNotEffective
	outcomeError
	outcomeFailed
)

func classify(r config.CheckResult) outcomeClass {
	switch {
	case r.Skipped || r.SkippedDistro || r.SkippedMissing:
		return outcomeSkipped
	case r.Manual:
		return outcomeManual
	case r.FixVerified:
		return outcomeFixed
	case r.FixApplied:
		return outcomeNotEffective
	case r.Error != "":
		return outcomeError
	case r.Passed:
		return outcomePassed
	default:
		return outcomeFailed
	}
}

// findingNote marks a finding whose kind is not a plain failure.
func findingNote(r config.CheckResult) string {
	switch classify(r) {
	case outcomeError:
		return " (error)"
	case outcomeNotEffective:
		return " (fix not effective)"
	default:
		return ""
	}
}

// PrintUrgencyRecap groups the run's findings by security level so an
// operator sees what must be fixed, what should be fixed and what may wait.
// Command errors and fixes that did not take effect are marked; skipped and
// manual checks are not findings. Levels outside SecurityLevels cannot fail
// in a real run (such checks are skipped at every level); a synthetic result
// with one is still shown rather than dropped.
func PrintUrgencyRecap(suiteResults []config.SuiteResult) {
	byLevel := map[string][]string{}
	for _, suite := range suiteResults {
		for _, r := range suite.Checks {
			switch classify(r) {
			case outcomeFailed, outcomeError, outcomeNotEffective:
				level := config.NormalizeSecurityLevel(r.SecurityLevel)
				byLevel[level] = append(byLevel[level], r.ID+findingNote(r))
			}
		}
	}
	var lines []string
	for _, level := range config.SecurityLevels {
		if entries, ok := byLevel[level]; ok {
			lines = append(lines, "  "+urgencyLabel(level)+": "+strings.Join(entries, ", "))
			delete(byLevel, level)
		}
	}
	for _, level := range slices.Sorted(maps.Keys(byLevel)) {
		lines = append(lines, "  "+urgencyLabel(level)+": "+strings.Join(byLevel[level], ", "))
	}
	// A manual baseline check reports as passed, but nobody verified it: list
	// it so "no findings" is not read as "every required control is in place".
	if manual := ManualRequired(suiteResults); len(manual) > 0 {
		lines = append(lines, "  MUST confirm by hand (baseline, manual): "+strings.Join(manual, ", "))
	}
	if len(lines) == 0 {
		ui.PrintFinalInfo("Findings by urgency: none - every executed check passed or was fixed.")
		return
	}
	ui.PrintFinalInfo("Findings by urgency:\n" + strings.Join(lines, "\n"))
}

// ManualRequired lists the baseline checks that ran as manual: required
// controls the tool cannot verify, which an operator has to confirm by hand.
func ManualRequired(suiteResults []config.SuiteResult) []string {
	var ids []string
	for _, suite := range suiteResults {
		for _, r := range suite.Checks {
			if classify(r) == outcomeManual && config.NormalizeSecurityLevel(r.SecurityLevel) == "baseline" {
				ids = append(ids, r.ID)
			}
		}
	}
	return ids
}

// GateBlocked counts the findings that block a run under --fail-on <level>:
// failed checks, command errors and fixes that did not take effect, at the
// gate level or any more required one. Manual and skipped checks never
// block; a check whose level is unknown never runs, so it cannot block
// either. An unknown gate level blocks nothing (the CLI rejects it earlier).
func GateBlocked(suiteResults []config.SuiteResult, failOn string) (int, []string) {
	threshold := config.SecurityRank(failOn)
	if threshold < 0 {
		return 0, nil
	}
	count := 0
	var ids []string
	for _, suite := range suiteResults {
		for _, r := range suite.Checks {
			rank := config.SecurityRank(r.SecurityLevel)
			if rank < 0 || rank > threshold {
				continue
			}
			switch classify(r) {
			case outcomeFailed, outcomeError, outcomeNotEffective:
				count++
				ids = append(ids, r.ID+findingNote(r))
			}
		}
	}
	return count, ids
}
