package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"

	"github.com/karurosux/go-on-rails/internal/deps"
	"github.com/karurosux/go-on-rails/internal/project"
	"github.com/karurosux/go-on-rails/internal/render"
	"github.com/karurosux/go-on-rails/internal/run"
)

func init() {
	setupCmd := &cobra.Command{
		Use:   "setup",
		Short: "Prepare the development environment (.env, packages, database)",
		Long: "Prepare the development environment so `gor dev` just works — on a fresh\n" +
			"clone or after dependencies changed. Idempotent: every step checks before\n" +
			"acting, so re-running is always safe.\n\n" +
			"Steps: required tools present, .env (copied from .env.example when\n" +
			"missing), go mod download, npm install (when web/node_modules is\n" +
			"missing), then the database — Docker Postgres up and migrations applied.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			root, err := project.Root()
			if err != nil {
				return err
			}
			if err := deps.Check("go", "node", "npm", "sqlc", "goose", "air"); err != nil {
				return err
			}

			// .env: copy the committed example when missing.
			envPath := filepath.Join(root, ".env")
			if render.Exists(envPath) {
				fmt.Println("  ok      .env")
			} else {
				raw, err := os.ReadFile(filepath.Join(root, ".env.example"))
				if err != nil {
					return fmt.Errorf(".env is missing and .env.example is not readable: %w", err)
				}
				if err := os.WriteFile(envPath, raw, 0o644); err != nil {
					return err
				}
				fmt.Println("  create  .env (copied from .env.example)")
			}

			// Backend modules.
			fmt.Println("  fetch   Go modules (go mod download)")
			if err := run.CommandQuiet(root, "go", "mod", "download"); err != nil {
				return fmt.Errorf("go mod download failed: %w", err)
			}

			// Frontend packages.
			if render.Exists(filepath.Join(root, "web", "node_modules")) {
				fmt.Println("  ok      web/node_modules")
			} else {
				fmt.Println("  install frontend packages (npm install)")
				if err := run.CommandQuiet(filepath.Join(root, "web"), "npm", "install", "--no-fund", "--no-audit"); err != nil {
					return fmt.Errorf("npm install failed: %w", err)
				}
			}

			// Database: Docker Postgres up (when available) + migrations.
			if err := dbSetup(root); err != nil {
				return err
			}

			fmt.Println("\nEnvironment ready — run `gor dev`.")
			return nil
		},
	}
	rootCmd.AddCommand(setupCmd)
}
