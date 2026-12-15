package ui

import (
	"fmt"
	"strings"
	"time"
)

func PrintWelcome(mode, message string) {
	if emit(mode, message) {
		return
	}
	msg := fmt.Sprintf("[> %s] %s", mode, message)
	fmt.Println(Header.Render(msg))
}

func PrintHeader(message string) {
	if emit("suite", message) {
		return
	}
	fmt.Println(Header.Render("[> HEADER] " + message))
}

func PrintDebug(platform string, arch string) {
	if emit("debug", fmt.Sprintf("platform=%s arch=%s", platform, arch)) {
		return
	}
	msg := fmt.Sprintf("[%s] platform: os=%s arch=%s",
		time.Now().Format("2006-01-02 15:04:05"),
		platform, arch,
	)
	fmt.Println(LogBox.Render(msg))
}

func PrintDebugMessage(message string, platform string, arch string) {
	if emit("debug", message) {
		return
	}
	msg := fmt.Sprintf("[%s] platform: os=%s arch=%s\n[MESSAGE]: %s",
		time.Now().Format("2006-01-02 15:04:05"),
		platform, arch, message,
	)
	fmt.Println(LogBox.Render(msg))
}

func Error(err error) error {
	return fmt.Errorf("%s", ErrorBox.Render("[> ERROR] "+err.Error()))
}

func ReturnError(message string, error error) error {
	text := message
	if error != nil {
		if text != "" {
			text += ": "
		}
		text += error.Error()
	}
	if emit("error", text) {
		return error
	}

	if message != "" {
		fmt.Println(ErrorBox.Render("[> ERROR] " + message))
	} else {
		fmt.Println(ErrorBox.Render("[> ERROR] " + error.Error()))
	}
	return error
}

func PrintErrorMessage(message string) {
	if emit("error", message) {
		return
	}
	fmt.Println(ErrorBox.Render("[> ERROR] " + message))
}

func PrintSummary(message string) {
	if emit("summary", message) {
		return
	}
	fmt.Println(SummaryBox.Render(message))
}

func PrintInfo(message string) {
	if emit("info", message) {
		return
	}
	fmt.Println(Info("[> INFO] " + message + "\n"))
}

func PrintErrorSummary(message string, errs []error) {
	if emit("error", fmt.Sprintf("%s: %v", message, errs)) {
		return
	}

	result := fmt.Sprintf("")
	result += message + "\n:"
	for _, err := range errs {
		result += err.Error() + "\n"
	}
}

func PrintFinalInfo(message string) {
	if emit("summary", message) {
		return
	}
	fmt.Println(FinalInfo("[> SUMMARY] " + message))
}

// PrintSkipped reports a check that did not run and why: its security level,
// its distro map, or its os/arch scope.
func PrintSkipped(id, reason string) {
	if emit("skip", id+" | "+reason) {
		return
	}
	msg := fmt.Sprintf("[> SKIPPED]: %s | %s\n", id, reason)
	fmt.Println(Info(msg))
}

func PrintSkippedMissing(id, resource string) {
	if emit("skip", fmt.Sprintf("%s | required resource %q unavailable", id, resource)) {
		return
	}
	msg := fmt.Sprintf("[> SKIPPED]: %s | Required resource %q not present on this system.\n", id, resource)
	fmt.Println(Info(msg))
}

func PrintPassed(id string) {
	if emit("pass", id+" | check passed") {
		return
	}
	msg := fmt.Sprintf("[> PASSED]: %s | Test succeeded.\n", id)
	fmt.Println(Passed(msg))
}

// Failure carries everything an operator needs to judge a failed check: what
// was checked, how urgent it is, and what to do about it. A bare
// id/expected/got line hid that an optional control failing on an unmodified
// system is a deferrable hardening step, not a broken machine.
type Failure struct {
	ID          string
	Level       string // normalized security_level of the check
	Urgency     string // operator wording for the level (UrgencyNote)
	Description string
	RiskDesc    string
	Expected    string
	Output      string
	Command     string
	Fix         string // the fix or manual procedure, empty in fix/dry-run modes
}

func PrintFailed(f Failure) {
	level := f.Level
	if level == "" {
		level = "unclassified"
	}
	if emit("fail", fmt.Sprintf("%s | level=%s | expected %s | got %s | %s", f.ID, level, f.Expected, f.Output, f.Command)) {
		return
	}
	var b strings.Builder
	fmt.Fprintf(&b, "[> FAILED] %s (%s)\n", f.ID, level)
	if f.Description != "" {
		fmt.Fprintf(&b, "  %-8s %s\n", "What:", f.Description)
	}
	if f.Urgency != "" {
		fmt.Fprintf(&b, "  %-8s %s\n", "Urgency:", f.Urgency)
	}
	fmt.Fprintf(&b, "  %-8s %s\n", "Desired:", f.Expected)
	fmt.Fprintf(&b, "  %-8s %s\n", "Got:", f.Output)
	fmt.Fprintf(&b, "  %-8s %s\n", "Command:", f.Command)
	if strings.TrimSpace(f.Fix) != "" {
		fmt.Fprintf(&b, "  %-8s %s\n", "Fix:", f.Fix)
	}
	if f.RiskDesc != "" {
		fmt.Fprintf(&b, "  %-8s %s\n", "Risk:", f.RiskDesc)
	}
	fmt.Println(Failed(b.String()))
}

func PrintFixed(message string) {
	if emit("fixed", message) {
		return
	}
	fmt.Println(Passed("[> FIXED] " + message + "\n"))
}

func PrintFailedAsBox(message string) {
	if emit("error", message) {
		return
	}
	fmt.Println(ErrorBox.Render(message + "\n"))
}

func PrintReport(message string) {
	if emit("report", message) {
		return
	}
	fmt.Println(Report(message))
}
