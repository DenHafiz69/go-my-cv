package cli

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/spf13/cobra"

	"github.com/DenHafiz69/go-my-cv/internal/api"
	"github.com/DenHafiz69/go-my-cv/internal/model"
	"github.com/DenHafiz69/go-my-cv/internal/render"
)

func newBuildCmd() *cobra.Command {
	var (
		outputPath     string
		format         string
		cssFile        string
		paper          string
		theme          string
		fontEN         string
		fontCJK        string
		fontSize       int
		marginV        int
		marginH        int
		lineHeight     float64
		paragraphSpace int
	)

	cmd := &cobra.Command{
		Use:     "build <file.md|id>",
		Aliases: []string{"export"},
		Short:   "Render a Markdown resume file or stored resume ID to PDF or HTML",
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			target := args[0]

			var (
				title  string
				md     string
				css    string
				styles = model.DefaultStyles()
			)

			// Check if target is a file on disk first, otherwise treat as numeric resume ID.
			if info, err := os.Stat(target); err == nil && !info.IsDir() {
				b, err := os.ReadFile(target)
				if err != nil {
					return err
				}
				md = string(b)
				base := strings.TrimSuffix(filepath.Base(target), filepath.Ext(target))
				title = base
			} else if id, err := strconv.ParseInt(target, 10, 64); err == nil {
				res, err := fetchResume(id)
				if err != nil {
					return err
				}
				title = res.Name
				md = res.Markdown
				css = res.CSS
				styles = res.Styles
			} else {
				return fmt.Errorf("input %q is neither an existing file nor a valid resume ID", target)
			}

			if cssFile != "" {
				b, err := os.ReadFile(cssFile)
				if err != nil {
					return fmt.Errorf("read css file: %w", err)
				}
				css = string(b)
			}

			// Apply style flag overrides
			if cmd.Flags().Changed("paper") {
				styles.Paper = paper
			}
			if cmd.Flags().Changed("theme") {
				styles.ThemeColor = theme
			}
			if cmd.Flags().Changed("font-en") {
				styles.FontEN = model.Font{Name: fontEN}
			}
			if cmd.Flags().Changed("font-cjk") {
				styles.FontCJK = model.Font{Name: fontCJK}
			}
			if cmd.Flags().Changed("font-size") {
				styles.FontSize = fontSize
			}
			if cmd.Flags().Changed("margin-v") {
				styles.MarginV = marginV
			}
			if cmd.Flags().Changed("margin-h") {
				styles.MarginH = marginH
			}
			if cmd.Flags().Changed("line-height") {
				styles.LineHeight = lineHeight
			}
			if cmd.Flags().Changed("paragraph-space") {
				styles.ParagraphSpace = paragraphSpace
			}
			styles = styles.Normalize()

			// Determine output format from --format or output extension.
			fmtLower := strings.ToLower(strings.TrimSpace(format))
			if fmtLower == "" {
				switch strings.ToLower(filepath.Ext(outputPath)) {
				case ".html", ".htm":
					fmtLower = "html"
				default:
					fmtLower = "pdf"
				}
			}
			if fmtLower != "pdf" && fmtLower != "html" {
				return fmt.Errorf("unsupported format %q (expected pdf or html)", fmtLower)
			}

			if outputPath == "" {
				safeName := strings.ReplaceAll(strings.TrimSpace(title), " ", "_")
				if safeName == "" {
					safeName = "resume"
				}
				outputPath = safeName + "." + fmtLower
			}

			var outBytes []byte
			var err error
			if useRemoteAPI() {
				req := api.RenderRequest{
					Title:    title,
					Markdown: md,
					CSS:      css,
					Styles:   styles,
				}
				if fmtLower == "html" {
					outBytes, err = apiClient().RenderHTML(req)
				} else {
					outBytes, err = apiClient().RenderPDF(req)
				}
			} else {
				opts := render.HTMLOptions{
					Title:    title,
					Markdown: md,
					CSS:      css,
					Styles:   styles,
				}
				if fmtLower == "html" {
					var doc string
					doc, err = render.RenderHTML(opts)
					outBytes = []byte(doc)
				} else {
					outBytes, err = render.ExportPDF(context.Background(), opts, resolveFontsDir())
				}
			}
			if err != nil {
				return err
			}

			if err := os.WriteFile(outputPath, outBytes, 0o644); err != nil {
				return err
			}
			fmt.Printf("Exported %s (%d bytes)\n", outputPath, len(outBytes))
			return nil
		},
	}

	cmd.Flags().StringVarP(&outputPath, "output", "o", "", "Output file path (default: <name>.pdf or <name>.html)")
	cmd.Flags().StringVar(&format, "format", "", "Output format: pdf or html (inferred from -o extension, default: pdf)")
	cmd.Flags().StringVar(&cssFile, "css", "", "Custom CSS file path")
	cmd.Flags().StringVar(&paper, "paper", "A4", "Paper size: A4 or letter")
	cmd.Flags().StringVar(&theme, "theme", "#377bb5", "Theme color hex")
	cmd.Flags().StringVar(&fontEN, "font-en", "", "English font family")
	cmd.Flags().StringVar(&fontCJK, "font-cjk", "", "CJK font family")
	cmd.Flags().IntVar(&fontSize, "font-size", 15, "Base font size in px")
	cmd.Flags().IntVar(&marginV, "margin-v", 50, "Vertical page margin in px")
	cmd.Flags().IntVar(&marginH, "margin-h", 45, "Horizontal page margin in px")
	cmd.Flags().Float64Var(&lineHeight, "line-height", 1.3, "Line height multiplier")
	cmd.Flags().IntVar(&paragraphSpace, "paragraph-space", 5, "Heading top margin in px")

	return cmd
}
