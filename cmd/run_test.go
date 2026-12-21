package cmd

import (
	"strings"
	"testing"
)

func TestHardwareInfoWithoutDeviceIdentifiers(t *testing.T) {
	info := `Hardware Overview:
      Model Name: MacBook Pro
      Chip: Apple M5 Pro
      Serial Number (system): ABCDEF123456
      Hardware UUID: 00000000-1111-2222-3333-444444444444
      Provisioning UDID: 00006050-0000000000000000
      Activation Lock Status: Enabled`
	got := withoutDeviceIdentifiers(info)
	for _, gone := range []string{"ABCDEF123456", "Hardware UUID", "UDID"} {
		if strings.Contains(got, gone) {
			t.Fatalf("identifier %q still present:\n%s", gone, got)
		}
	}
	for _, kept := range []string{"Model Name: MacBook Pro", "Chip: Apple M5 Pro", "Activation Lock Status"} {
		if !strings.Contains(got, kept) {
			t.Fatalf("%q removed:\n%s", kept, got)
		}
	}
}
