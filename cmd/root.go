// Package cmd defines the gor CLI. Commands stay thin; logic lives in
// internal packages.
package cmd

import (
	"fmt"
	"os"
	"runtime/debug"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:           "gor",
	Short:         "Go on Rails — scaffold full-stack Go + React apps",
	Long:          "gor scaffolds and generates full-stack apps: a Go API (Echo, pgx, sqlc, goose)\nwith an embedded React + Vite + TypeScript frontend, built into one binary.",
	Version:       version(),
	SilenceUsage:  true,
	SilenceErrors: true,
}

// version comes from the module metadata `go install` stamps into the
// binary, so it can never drift from the released tag again (a hardcoded
// string shipped as "0.3.0" for three releases). Source builds without a
// version show "devel".
func version() string {
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" && info.Main.Version != "(devel)" {
		return info.Main.Version
	}
	return "devel"
}

// Execute runs the CLI.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
