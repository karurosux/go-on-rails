// Package deps checks for the external tools gor shells out to and
// produces actionable install instructions when they are missing.
package deps

import (
	"fmt"
	"os/exec"
	"runtime"
	"strings"
)

// Tool describes an external dependency.
type Tool struct {
	Name string
	Why  string
	URL  string
}

var tools = map[string]Tool{
	"go": {
		Name: "go",
		Why:  "compiles the backend",
		URL:  "https://go.dev/dl/",
	},
	"node": {
		Name: "node",
		Why:  "runs the Vite frontend",
		URL:  "https://nodejs.org",
	},
	"npm": {
		Name: "npm",
		Why:  "installs frontend packages (ships with Node)",
		URL:  "https://nodejs.org",
	},
	"sqlc": {
		Name: "sqlc",
		Why:  "generates type-safe Go from SQL queries",
		URL:  "https://docs.sqlc.dev/en/latest/overview/install.html",
	},
	"goose": {
		Name: "goose",
		Why:  "runs database migrations",
		URL:  "https://github.com/pressly/goose",
	},
	"air": {
		Name: "air",
		Why:  "hot-reloads the Go server in development",
		URL:  "https://github.com/air-verse/air",
	},
	"git": {
		Name: "git",
		Why:  "initializes the project repository",
		URL:  "https://git-scm.com",
	},
	"flutter": {
		Name: "flutter",
		Why:  "builds and runs the mobile app (only with `gor g mobile`)",
		URL:  "https://docs.flutter.dev/get-started/install",
	},
	"docker": {
		Name: "docker",
		Why:  "runs the development Postgres (optional)",
		URL:  "https://docs.docker.com/get-docker/",
	},
}

// goInstalls lists the tools installed with `go install` on every platform.
var goInstalls = map[string]string{
	"sqlc":  "github.com/sqlc-dev/sqlc/cmd/sqlc@latest",
	"goose": "github.com/pressly/goose/v3/cmd/goose@latest",
	"air":   "github.com/air-verse/air@latest",
}

// pmPackages maps tool -> package manager -> package argument(s).
// An absent entry means the tool has no one-line install there; the
// tool's URL is the fallback.
var pmPackages = map[string]map[string]string{
	"go":      {"brew": "go", "apt-get": "golang-go", "dnf": "golang", "pacman": "go", "apk": "go", "winget": "GoLang.Go"},
	"node":    {"brew": "node", "apt-get": "nodejs npm", "dnf": "nodejs", "pacman": "nodejs npm", "apk": "nodejs npm", "winget": "OpenJS.NodeJS.LTS"},
	"npm":     {"brew": "node", "apt-get": "nodejs npm", "dnf": "nodejs", "pacman": "nodejs npm", "apk": "nodejs npm", "winget": "OpenJS.NodeJS.LTS"},
	"git":     {"brew": "git", "apt-get": "git", "dnf": "git", "pacman": "git", "apk": "git", "winget": "Git.Git"},
	"docker":  {"brew": "--cask docker", "apt-get": "docker.io", "dnf": "docker", "pacman": "docker"},
	"flutter": {"brew": "--cask flutter"},
}

// DetectPM returns the first package manager found for this OS, or "".
func DetectPM() string {
	var candidates []string
	switch runtime.GOOS {
	case "darwin":
		candidates = []string{"brew"}
	case "linux":
		candidates = []string{"apt-get", "dnf", "pacman", "apk", "brew"}
	case "windows":
		candidates = []string{"winget"}
	}
	for _, pm := range candidates {
		if Have(pm) {
			return pm
		}
	}
	return ""
}

func pmCommand(pm, pkgs string) string {
	switch pm {
	case "brew":
		return "brew install " + pkgs
	case "apt-get":
		return "sudo apt-get install -y " + pkgs
	case "dnf":
		return "sudo dnf install -y " + pkgs
	case "pacman":
		return "sudo pacman -S --noconfirm " + pkgs
	case "apk":
		return "sudo apk add " + pkgs
	case "winget":
		return "winget install --id " + pkgs
	}
	return ""
}

// InstallCommand returns the command that installs the named tool on this
// machine, or "" when none is known (point the user at the tool's URL).
func InstallCommand(name string) string {
	return installCommandFor(name, DetectPM())
}

func installCommandFor(name, pm string) string {
	if path, ok := goInstalls[name]; ok {
		return "go install " + path
	}
	if pkgs, ok := pmPackages[name][pm]; ok {
		return pmCommand(pm, pkgs)
	}
	return ""
}

// GoInstalled reports whether the named tool is installed via `go install`
// (and therefore lands in $(go env GOPATH)/bin).
func GoInstalled(name string) bool {
	_, ok := goInstalls[name]
	return ok
}

// Have reports whether the named tool is on PATH.
func Have(name string) bool {
	_, err := exec.LookPath(name)
	return err == nil
}

// Check returns an error with install instructions if any named tool is missing.
func Check(names ...string) error {
	var missing []Tool
	for _, n := range names {
		if !Have(n) {
			t, ok := tools[n]
			if !ok {
				t = Tool{Name: n}
			}
			missing = append(missing, t)
		}
	}
	if len(missing) == 0 {
		return nil
	}
	var b strings.Builder
	b.WriteString("missing required tools:\n")
	goInstall := false
	for _, t := range missing {
		install := InstallCommand(t.Name)
		if install == "" {
			install = "see " + t.URL
		}
		if GoInstalled(t.Name) {
			goInstall = true
		}
		fmt.Fprintf(&b, "\n  %s — %s\n    install: %s\n    docs:    %s\n", t.Name, t.Why, install, t.URL)
	}
	b.WriteString("\nRun `gor doctor --fix` to install the missing tools in one go.")
	if goInstall {
		b.WriteString("\nNote: `go install` puts binaries in $(go env GOPATH)/bin — make sure it is on your PATH.")
	}
	return fmt.Errorf("%s", b.String())
}

// Known returns the tool metadata for `gor doctor`.
func Known(name string) (Tool, bool) {
	t, ok := tools[name]
	return t, ok
}
