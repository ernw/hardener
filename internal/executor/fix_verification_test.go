package executor

import (
	"os"
	"path/filepath"
	"testing"

	"hardener/internal/config"
)

// Issue #13: FIXED must mean the check passes afterwards, not exit code 0.
func TestFixIsVerifiedByRerunningTheCheck(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "setting.conf")
	if err := os.WriteFile(path, []byte("0"), 0600); err != nil {
		t.Fatal(err)
	}
	ctx := &config.ExecContext{BaseDir: dir, RunID: "test-run", SecurityLevel: "baseline"}
	suites := []config.TestSuite{{Title: "Category", Checks: []config.Check{
		// Fix works: the check reads the file the fix writes.
		{ID: "effective", Command: "cat '" + path + "'", Expected: "1", Fix: "printf 1 > '" + path + "'", AffectedFile: path, SecurityLevel: "baseline"},
		// Fix exits 0 but changes nothing the check sees.
		{ID: "ineffective", Command: "printf 0", Expected: "1", Fix: "true", PostAction: "Reboot required", SecurityLevel: "baseline"},
		// Fix command fails.
		{ID: "failing", Command: "printf 0", Expected: "1", Fix: "exit 3", SecurityLevel: "baseline"},
	}}}
	results, _, fixes, err := RunSuitesObserved(ctx, ModeFix, "linux", "amd64", suites, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	checks := results[0].Checks
	if !checks[0].FixApplied || !checks[0].FixVerified {
		t.Fatalf("effective fix not verified: %+v", checks[0])
	}
	if !checks[1].FixApplied || checks[1].FixVerified {
		t.Fatalf("ineffective fix reported as verified: %+v", checks[1])
	}
	if checks[2].FixApplied || checks[2].FixVerified {
		t.Fatalf("failing fix reported as applied: %+v", checks[2])
	}
	if !fixes["effective"] || fixes["ineffective"] || fixes["failing"] {
		t.Fatalf("fix score counts unverified fixes: %v", fixes)
	}
}

// Issue #15: no fix may run without a usable rollback record.
func TestFixDoesNotRunWhenBackupFails(t *testing.T) {
	dir := t.TempDir()
	marker := filepath.Join(dir, "fix-ran")
	affected := filepath.Join(dir, "setting.conf")
	if err := os.WriteFile(affected, []byte("0"), 0600); err != nil {
		t.Fatal(err)
	}
	// runs.json cannot be written below a regular file.
	history := filepath.Join(dir, "not-a-directory")
	if err := os.WriteFile(history, nil, 0600); err != nil {
		t.Fatal(err)
	}
	ctx := &config.ExecContext{BaseDir: history, RunID: "test-run", SecurityLevel: "baseline"}
	check := config.Check{
		ID: "unbackupable", Command: "printf 0", Expected: "1",
		Fix:          "touch '" + marker + "'",
		AffectedFile: affected,
	}
	applied, _, err := RunFix(ctx, check)
	if applied || err == nil {
		t.Fatalf("applied=%v err=%v, want refusal", applied, err)
	}
	if _, statErr := os.Stat(marker); !os.IsNotExist(statErr) {
		t.Fatal("fix ran although the backup failed")
	}
}

// A check that fails cannot tell the current state, so fix mode must not
// change it: the fix would run blind and its re-check would fail anyway.
func TestFixDoesNotRunWhenTheCheckFails(t *testing.T) {
	dir := t.TempDir()
	marker := filepath.Join(dir, "fix-ran")
	ctx := &config.ExecContext{BaseDir: dir, RunID: "test-run", SecurityLevel: "baseline"}
	check := config.Check{
		ID: "unreadable", Command: "echo 'User interaction is not allowed.' >&2; exit 36", Expected: "1",
		Fix: "touch '" + marker + "'", SecurityLevel: "baseline",
	}
	for _, dryRun := range []bool{false, true} {
		ctx.DryRun = dryRun
		result, _ := runCheck(ctx, ModeFix, check, "baseline")
		if result.Error == "" || result.FixApplied || result.FixSkipped == "" {
			t.Fatalf("dry run %v: want an error and a skipped fix, got %+v", dryRun, result)
		}
	}
	if _, err := os.Stat(marker); !os.IsNotExist(err) {
		t.Fatal("fix ran although the check failed")
	}
}

// A fix that exits non-zero is reported in FixError, and Output keeps the
// value the check found. A manual fix also keeps the check's value.
func TestFailedAndManualFixesKeepTheCheckOutput(t *testing.T) {
	ctx := &config.ExecContext{BaseDir: t.TempDir(), RunID: "test-run", SecurityLevel: "baseline"}
	failing := config.Check{ID: "failing", Command: "echo found-42", Expected: "1", Fix: "echo broken >&2; exit 3", SecurityLevel: "baseline"}
	result, _ := runCheck(ctx, ModeFix, failing, "baseline")
	if result.FixApplied || result.FixError == "" || result.Output != "found-42" || result.Error != "" {
		t.Fatalf("failing fix: %+v", result)
	}
	manual := config.Check{ID: "manual", Command: "echo found-7", Expected: "1", Fix: "Manual action required: change it by hand", SecurityLevel: "baseline"}
	result, _ = runCheck(ctx, ModeFix, manual, "baseline")
	if result.FixApplied || result.FixError != "" || result.Output != "found-7" {
		t.Fatalf("manual fix: %+v", result)
	}
}
