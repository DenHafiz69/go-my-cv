package cli

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"

	"github.com/DenHafiz69/go-my-cv/internal/api"
	"github.com/DenHafiz69/go-my-cv/internal/store"
)

var (
	versionStr = "dev"
	commitStr  = "none"
	dateStr    = "unknown"

	flagAPIURL   string
	flagDataDir  string
	flagFontsDir string
)

// SetVersionInfo injects build-time version metadata.
func SetVersionInfo(version, commit, date string) {
	versionStr = version
	commitStr = commit
	dateStr = date
}

var rootCmd = &cobra.Command{
	Use:   "go-my-cv",
	Short: "Oh My CV! Go API & CLI — write, manage, and export Markdown resumes from anywhere",
	Long: `go-my-cv brings Oh My CV! to your terminal with a Go REST API and CLI.

Manage resumes locally or over HTTP, render Oh My CV Markdown (with YAML
frontmatter, definition lists, cross-references, LaTeX commands, KaTeX math,
and Iconify icons) to print-ready HTML/PDF, and run case-police from anywhere.`,
	SilenceUsage: true,
}

func init() {
	rootCmd.PersistentFlags().StringVar(&flagAPIURL, "api", os.Getenv("GOMYCV_API_URL"), "Go API server URL (e.g. http://127.0.0.1:8080); omit for local mode")
	rootCmd.PersistentFlags().StringVar(&flagDataDir, "data-dir", "", "Local data directory (default: ~/.local/share/go-my-cv)")
	rootCmd.PersistentFlags().StringVar(&flagFontsDir, "fonts-dir", "", "Optional directory containing Oh My CV fonts")

	rootCmd.AddCommand(
		newServeCmd(),
		newInitCmd(),
		newNewCmd(),
		newListCmd(),
		newGetCmd(),
		newEditCmd(),
		newDeleteCmd(),
		newDuplicateCmd(),
		newBuildCmd(),
		newFixCaseCmd(),
		newImportCmd(),
		newExportJSONCmd(),
		newVersionCmd(),
	)
}

// Execute runs the root CLI command.
func Execute() error {
	return rootCmd.Execute()
}

func newVersionCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Print version information",
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Printf("go-my-cv %s (commit: %s, built: %s)\n", versionStr, commitStr, dateStr)
		},
	}
}

func useRemoteAPI() bool {
	return flagAPIURL != ""
}

func apiClient() *api.Client {
	return api.NewClient(flagAPIURL)
}

func openLocalStore() (*store.Store, error) {
	return store.Open(flagDataDir)
}

func resolveFontsDir() string {
	if flagFontsDir != "" {
		return flagFontsDir
	}
	candidates := []string{
		filepath.Join("site", "src", "assets", "fonts"),
		filepath.Join(store.DefaultDataDir(), "fonts"),
	}
	for _, c := range candidates {
		if info, err := os.Stat(c); err == nil && info.IsDir() {
			return c
		}
	}
	return ""
}
