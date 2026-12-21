package cmd

import (
	"errors"
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "hardener",
	Short: "Hardener is a cross-platform security auditing & hardening tool.",
	Long:  "Hardener is a cross-platform security auditing & hardening tool, able to identify & remediate security issues and audit your whole system.",
	// A runtime error (for example a refused rollback) is not a usage error:
	// Execute prints it once, without the flag reference.
	SilenceUsage:  true,
	SilenceErrors: true,
	Run: func(cmd *cobra.Command, args []string) {

	},
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		var gate *GateError
		if errors.As(err, &gate) {
			// The gate message was already reported by the run; exit with a
			// distinct code so pipelines can gate on required controls.
			fmt.Fprintf(os.Stderr, "GATE: %s\n", gate.Message)
			os.Exit(2)
		}
		_, err := fmt.Fprintf(os.Stderr, "Oops. An error while executing hardener '%s'\n", err)
		if err != nil {
			return
		}
		os.Exit(1)
	}
}
