package ui

import (
	"strings"
	"testing"
)

func TestBlocksHaveNoTrailingSpacesWithoutTerminal(t *testing.T) {
	if boxWidth != 0 {
		t.Skip("stdout is a terminal")
	}
	out := plain(Failed("[> FAILED]: id | Test failed, fix needed. \nDesired Output: 1 \nOutput: 0 \nUsed command: a-much-longer-command | grep -c x\n"))
	for i, line := range strings.Split(out, "\n") {
		if strings.HasSuffix(line, " ") {
			t.Fatalf("line %d ends with a space: %q", i, line)
		}
	}
	if !strings.Contains(out, "Used command: a-much-longer-command | grep -c x") {
		t.Fatalf("command was changed: %q", out)
	}
}
