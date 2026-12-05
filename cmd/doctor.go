package cmd

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/spf13/cobra"

	"github.com/karurosux/go-on-rails/internal/deps"
)

func init() {
	var fix bool

	doctorCmd := &cobra.Command{
		Use:   "doctor",
		Short: "Check that every tool gor relies on is installed (--fix installs the missing ones)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			// Order matters for --fix: go first (the go-install tools
			// need it), then the other package-manager tools, then the
			// `go install` tools.
			required := []string{"go", "node", "npm", "git", "sqlc", "goose", "air"}
			optional := []string{"docker", "flutter"}

			var missing []string
			for _, name := range required {
				if !report(name, false) {
					missing = append(missing, name)
				}
			}
			for _, name := range optional {
				report(name, true)
			}

			if len(missing) == 0 {
				fmt.Println("\nEverything gor needs is installed.")
				return nil
			}
			if !fix {
				fmt.Println("\nRun `gor doctor --fix` to install the missing tools,")
				fmt.Println("or install them with the commands above and re-run `gor doctor`.")
				return nil
			}
			return fixMissing(missing)
		},
	}
	doctorCmd.Flags().BoolVar(&fix, "fix", false, "install the missing required tools")
	rootCmd.AddCommand(doctorCmd)
}

// fixMissing installs the missing required tools with the platform's
// package manager (or `go install`), then re-checks them.
func fixMissing(missing []string) error {
	fmt.Println()
	seen := map[string]bool{} // dedupe: node and npm share one package
	for _, name := range missing {
		install := deps.InstallCommand(name)
		if install == "" {
			tool, _ := deps.Known(name)
			fmt.Printf("  no installer known for %s on this system — see %s\n", name, tool.URL)
			continue
		}
		if seen[install] {
			continue
		}
		seen[install] = true
		fmt.Printf("  $ %s\n", install)
		if err := runShell(install); err != nil {
			return fmt.Errorf("installing %s failed: %w", name, err)
		}
	}

	fmt.Println("\nRe-checking:")
	allGood := true
	for _, name := range missing {
		allGood = report(name, false) && allGood
	}
	if allGood {
		fmt.Println("\nEverything gor needs is installed.")
		return nil
	}
	warnGopathBin(missing)
	fmt.Println("\nSome tools are still missing — install them manually (URLs above)")
	fmt.Println("and re-run `gor doctor`.")
	return nil
}

// warnGopathBin explains the most common "installed but still missing"
// cause: $(go env GOPATH)/bin not being on PATH.
func warnGopathBin(missing []string) {
	goInstalled := false
	for _, name := range missing {
		if deps.GoInstalled(name) {
			goInstalled = true
		}
	}
	if !goInstalled || !deps.Have("go") {
		return
	}
	out, err := exec.Command("go", "env", "GOPATH").Output()
	if err != nil {
		return
	}
	bin := filepath.Join(strings.TrimSpace(string(out)), "bin")
	if !strings.Contains(os.Getenv("PATH"), bin) {
		fmt.Printf("\nNote: %s is not on your PATH — the `go install` tools live there.\n", bin)
		fmt.Printf("Add it to your shell profile:  export PATH=\"$PATH:%s\"\n", bin)
	}
}

// runShell executes a shell command with output streamed to the terminal.
func runShell(command string) error {
	var cmd *exec.Cmd
	if runtime.GOOS == "windows" {
		cmd = exec.Command("cmd", "/C", command)
	} else {
		cmd = exec.Command("sh", "-c", command)
	}
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin // sudo may prompt for a password
	return cmd.Run()
}

// report prints one tool's status and returns whether it is present.
func report(name string, optional bool) bool {
	tool, _ := deps.Known(name)
	if deps.Have(name) {
		fmt.Printf("  ok       %-7s %s\n", name, tool.Why)
		return true
	}
	label := "MISSING"
	if optional {
		label = "absent "
	}
	install := deps.InstallCommand(name)
	if install == "" {
		install = "see " + tool.URL
	}
	fmt.Printf("  %s  %-7s %s\n           install: %s\n", label, name, tool.Why, install)
	return false
}
