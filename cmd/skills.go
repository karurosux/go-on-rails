package cmd

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"

	"github.com/karurosux/go-on-rails/templates"
)

func init() {
	var project bool

	installCmd := &cobra.Command{
		Use:   "install",
		Short: "Install the gor skills for AI coding agents (Claude Code)",
		Long: "Install the gor skills so AI coding agents know how to use gor's\n" +
			"generators (gor) and how to author generator plugins (gor-plugins).\n\n" +
			"By default they install user-wide (~/.claude/skills); --project installs\n" +
			"into the current project's .claude/skills instead, so they ship with the repo.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			var base string
			if project {
				base = filepath.Join(".claude", "skills")
			} else {
				home, err := os.UserHomeDir()
				if err != nil {
					return err
				}
				base = filepath.Join(home, ".claude", "skills")
			}

			// A source is either a single SKILL.md or a directory holding
			// SKILL.md plus support files (assets, references).
			skills := []struct{ source, name string }{
				{"skill/SKILL.md", "gor"},
				{"skill/PLUGIN_SKILL.md", "gor-plugins"},
				{"skill/DESIGN_SWISS_SKILL.md", "gor-design-swiss"},
				{"skill/LAYOUT_TABS_SKILL.md", "gor-layout-tabs"},
				{"skill/LAYOUT_DASHBOARD_SKILL.md", "gor-layout-dashboard"},
				{"skill/DEVCYCLE_SKILL.md", "gor-devcycle"},
				{"skill/ste-doc", "gor-ste-doc"},
			}
			for _, s := range skills {
				dir := filepath.Join(base, s.name)
				info, err := fs.Stat(templates.FS, s.source)
				if err != nil {
					return err
				}
				if info.IsDir() {
					err := fs.WalkDir(templates.FS, s.source, func(p string, d fs.DirEntry, err error) error {
						if err != nil || d.IsDir() {
							return err
						}
						content, err := templates.FS.ReadFile(p)
						if err != nil {
							return err
						}
						rel := strings.TrimPrefix(p, s.source+"/")
						dest := filepath.Join(dir, filepath.FromSlash(rel))
						if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
							return err
						}
						return os.WriteFile(dest, content, 0o644)
					})
					if err != nil {
						return err
					}
				} else {
					content, err := templates.FS.ReadFile(s.source)
					if err != nil {
						return err
					}
					if err := os.MkdirAll(dir, 0o755); err != nil {
						return err
					}
					if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), content, 0o644); err != nil {
						return err
					}
				}
				fmt.Printf("Installed skill %q at %s\n", s.name, filepath.Join(dir, "SKILL.md"))
			}
			fmt.Println("\nAI agents with skill support (e.g. Claude Code) can now use gor's")
			fmt.Println("generators and author gor plugins. Re-run after upgrading gor.")
			return nil
		},
	}
	installCmd.Flags().BoolVar(&project, "project", false, "install into ./.claude/skills (ships with the repo)")

	skillsCmd := &cobra.Command{
		Use:   "skills",
		Short: "AI agent integration (install the gor skills)",
	}
	skillsCmd.AddCommand(installCmd)
	rootCmd.AddCommand(skillsCmd)
}
