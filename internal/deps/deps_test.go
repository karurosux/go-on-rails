package deps

import (
	"strings"
	"testing"
)

func TestInstallCommandFor(t *testing.T) {
	cases := []struct {
		tool, pm, want string
	}{
		// go-install tools ignore the package manager entirely.
		{"sqlc", "apt-get", "go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest"},
		{"goose", "", "go install github.com/pressly/goose/v3/cmd/goose@latest"},
		{"air", "brew", "go install github.com/air-verse/air@latest"},
		// package-manager tools get the platform command.
		{"go", "brew", "brew install go"},
		{"go", "apt-get", "sudo apt-get install -y golang-go"},
		{"go", "dnf", "sudo dnf install -y golang"},
		{"go", "winget", "winget install --id GoLang.Go"},
		{"node", "apt-get", "sudo apt-get install -y nodejs npm"},
		{"git", "pacman", "sudo pacman -S --noconfirm git"},
		{"flutter", "brew", "brew install --cask flutter"},
		// no installer known -> empty, callers fall back to the URL.
		{"flutter", "apt-get", ""},
		{"go", "", ""},
		{"unknown-tool", "brew", ""},
	}
	for _, c := range cases {
		if got := installCommandFor(c.tool, c.pm); got != c.want {
			t.Errorf("installCommandFor(%q, %q) = %q, want %q", c.tool, c.pm, got, c.want)
		}
	}
}

func TestNodeAndNpmShareOneInstall(t *testing.T) {
	for _, pm := range []string{"brew", "apt-get", "dnf", "pacman", "apk", "winget"} {
		if installCommandFor("node", pm) != installCommandFor("npm", pm) {
			t.Errorf("node and npm must dedupe to one command under %s", pm)
		}
	}
}

func TestCheckMentionsDoctorFix(t *testing.T) {
	err := Check("definitely-not-a-real-tool")
	if err == nil {
		t.Fatal("expected an error for a missing tool")
	}
	if !strings.Contains(err.Error(), "gor doctor --fix") {
		t.Errorf("Check error should point at `gor doctor --fix`, got:\n%s", err)
	}
}
