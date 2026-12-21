package ui

import (
	"fmt"
	"os"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"golang.org/x/term"
)

var (
	// Colors (true color)
	Green  = lipgloss.Color("#04B575") // Passed / Success
	Red    = lipgloss.Color("#FF4C4C") // Failed / Error
	Blue   = lipgloss.Color("#18ABCC") // Info / Plan
	Amber  = lipgloss.Color("#FBBF24") // Highlight / Warning
	Cream  = lipgloss.Color("#FDF6E3") // Background
	Orange = lipgloss.Color("#FFA500")
)

// ------------------------
// Common box options
// ------------------------
var (
	boxPadding = 1
	// boxWidth wraps labels and boxes on a terminal. Without one (a pipe, a
	// log file, ssh without -t) nothing is wrapped, so commands quoted in
	// messages stay intact and can be copied.
	boxWidth = terminalWidth()
)

func terminalWidth() int {
	if term.IsTerminal(int(os.Stdout.Fd())) {
		return 60
	}
	return 0
}

// plain removes the padding lipgloss adds to the end of each line of a
// block. Without a terminal the output has no colors, so the spaces only
// clutter logs.
func plain(s string) string {
	if boxWidth != 0 {
		return s
	}
	lines := strings.Split(s, "\n")
	for i, line := range lines {
		lines[i] = strings.TrimRight(line, " ")
	}
	return strings.Join(lines, "\n")
}

func printBlock(s string) {
	fmt.Println(plain(s))
}

var paddedLabelBase = lipgloss.NewStyle().
	Bold(true).
	PaddingLeft(3).
	Width(boxWidth)

// ------------------------
// Header
// ------------------------
var Header = lipgloss.NewStyle().
	Bold(true).
	Foreground(Green).
	PaddingBottom(1).
	Align(lipgloss.Center)

// --- Status labels ---
func Info(msg string) string {
	return paddedLabelBase.Copy().
		Foreground(Cream).
		Render(msg)
}

func FinalInfo(msg string) string {
	// This style doesn't have the 3-space left padding, so it is separate.
	return lipgloss.NewStyle().
		Foreground(Cream).
		Bold(true).
		Render(msg)
}

// --- Status labels ---
func Passed(msg string) string {
	return paddedLabelBase.Copy().
		Foreground(Blue).
		Render(msg)
}

func Failed(msg string) string {
	return paddedLabelBase.Copy().
		Foreground(Orange).
		Render(msg)
}

func Report(msg string) string {
	// This style doesn't have the 3-space left padding.
	return lipgloss.NewStyle().
		Foreground(Cream).
		Bold(true).
		Render(msg)
}

// ------------------------
// Command block
// ------------------------
var CommandBlock = lipgloss.NewStyle().
	Border(lipgloss.RoundedBorder()).
	BorderForeground(Red).
	Foreground(Red).
	Padding(boxPadding, 2).
	Width(boxWidth).
	MarginBottom(2).
	Padding(boxPadding, 2)

// ------------------------
// Summary box
// ------------------------
var SummaryBox = lipgloss.NewStyle().
	Border(lipgloss.RoundedBorder()).
	BorderForeground(Green).
	Foreground(Green).
	Padding(boxPadding, 2).
	MarginLeft(3).
	MarginBottom(2).
	Width(boxWidth)

// ------------------------
// Info box
// ------------------------
var InfoBox = lipgloss.NewStyle().
	Border(lipgloss.RoundedBorder()).
	BorderForeground(Amber).
	Background(Cream).
	Foreground(Blue).
	Padding(boxPadding, 2).
	Width(boxWidth)

// ------------------------
// Log box
// ------------------------
var LogBox = lipgloss.NewStyle().
	Border(lipgloss.ThickBorder()).
	BorderForeground(Green).
	Foreground(Green).
	Padding(boxPadding, 2).
	Width(boxWidth)

// ------------------------
// Error box
// ------------------------
var ErrorBox = lipgloss.NewStyle().
	Foreground(Red).
	Bold(true).
	Padding(boxPadding, 3).
	Width(boxWidth)
