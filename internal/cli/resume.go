package cli

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"text/tabwriter"

	"github.com/spf13/cobra"

	"github.com/DenHafiz69/go-my-cv/internal/model"
	"github.com/DenHafiz69/go-my-cv/internal/store"
)

func newInitCmd() *cobra.Command {
	var force bool
	cmd := &cobra.Command{
		Use:   "init [file]",
		Short: "Create a starter Oh My CV Markdown resume file (default: resume.md)",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			target := "resume.md"
			if len(args) == 1 {
				target = args[0]
			}
			if !force {
				if _, err := os.Stat(target); err == nil {
					return fmt.Errorf("%s already exists (use --force to overwrite)", target)
				}
			}
			if err := os.WriteFile(target, []byte(model.DefaultMarkdown), 0o644); err != nil {
				return err
			}
			fmt.Printf("Created %s\n", target)
			return nil
		},
	}
	cmd.Flags().BoolVarP(&force, "force", "f", false, "Overwrite file if it already exists")
	return cmd
}

func newNewCmd() *cobra.Command {
	var (
		mdFile  string
		cssFile string
		paper   string
		theme   string
	)
	cmd := &cobra.Command{
		Use:   "new [name]",
		Short: "Create a new resume in the store (or remote Go API)",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			name := "New Resume"
			if len(args) == 1 {
				name = args[0]
			}
			var md, css string
			if mdFile != "" {
				b, err := os.ReadFile(mdFile)
				if err != nil {
					return fmt.Errorf("read markdown file: %w", err)
				}
				md = string(b)
			}
			if cssFile != "" {
				b, err := os.ReadFile(cssFile)
				if err != nil {
					return fmt.Errorf("read css file: %w", err)
				}
				css = string(b)
			}

			styles := model.DefaultStyles()
			if paper != "" {
				styles.Paper = paper
			}
			if theme != "" {
				styles.ThemeColor = theme
			}
			in := store.CreateInput{
				Name:     name,
				Markdown: md,
				CSS:      css,
				Styles:   &styles,
			}

			var res model.Resume
			var err error
			if useRemoteAPI() {
				res, err = apiClient().CreateResume(in)
			} else {
				st, sErr := openLocalStore()
				if sErr != nil {
					return sErr
				}
				res, err = st.Create(in)
			}
			if err != nil {
				return err
			}
			fmt.Printf("Created resume #%d: %s\n", res.ID, res.Name)
			return nil
		},
	}
	cmd.Flags().StringVarP(&mdFile, "file", "f", "", "Load initial Markdown from file")
	cmd.Flags().StringVar(&cssFile, "css", "", "Load custom CSS from file")
	cmd.Flags().StringVar(&paper, "paper", "", "Paper size (A4 or letter)")
	cmd.Flags().StringVar(&theme, "theme", "", "Theme color hex (e.g. #377bb5)")
	return cmd
}

func newListCmd() *cobra.Command {
	var asJSON bool
	cmd := &cobra.Command{
		Use:     "list",
		Aliases: []string{"ls"},
		Short:   "List stored resumes",
		RunE: func(cmd *cobra.Command, args []string) error {
			var list []model.Resume
			var err error
			if useRemoteAPI() {
				list, err = apiClient().ListResumes()
			} else {
				st, sErr := openLocalStore()
				if sErr != nil {
					return sErr
				}
				list = st.List()
			}
			if err != nil {
				return err
			}

			if asJSON {
				enc := json.NewEncoder(os.Stdout)
				enc.SetIndent("", "  ")
				return enc.Encode(list)
			}

			if len(list) == 0 {
				fmt.Println("No resumes found. Run `go-my-cv new \"My Resume\"` to create one.")
				return nil
			}
			tw := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
			fmt.Fprintln(tw, "ID\tNAME\tPAPER\tTHEME\tFONT")
			for _, r := range list {
				fmt.Fprintf(tw, "%d\t%s\t%s\t%s\t%s\n",
					r.ID, r.Name, r.Styles.Paper, r.Styles.ThemeColor, r.Styles.FontEN.EffectiveFamily())
			}
			return tw.Flush()
		},
	}
	cmd.Flags().BoolVar(&asJSON, "json", false, "Output as JSON")
	return cmd
}

func newGetCmd() *cobra.Command {
	var (
		asJSON     bool
		asMarkdown bool
		asCSS      bool
	)
	cmd := &cobra.Command{
		Use:   "get <id>",
		Short: "Inspect a stored resume",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := strconv.ParseInt(args[0], 10, 64)
			if err != nil {
				return fmt.Errorf("invalid id %q", args[0])
			}
			res, err := fetchResume(id)
			if err != nil {
				return err
			}
			switch {
			case asJSON:
				enc := json.NewEncoder(os.Stdout)
				enc.SetIndent("", "  ")
				return enc.Encode(res)
			case asCSS:
				fmt.Print(res.CSS)
			case asMarkdown:
				fmt.Print(res.Markdown)
			default:
				fmt.Printf("ID:     %d\nName:   %s\nPaper:  %s\nTheme:  %s\nFont:   %s / %s\n",
					res.ID, res.Name, res.Styles.Paper, res.Styles.ThemeColor,
					res.Styles.FontEN.EffectiveFamily(), res.Styles.FontCJK.EffectiveFamily())
			}
			return nil
		},
	}
	cmd.Flags().BoolVar(&asJSON, "json", false, "Output full resume as JSON")
	cmd.Flags().BoolVar(&asMarkdown, "markdown", false, "Output raw Markdown")
	cmd.Flags().BoolVar(&asCSS, "css", false, "Output raw CSS")
	return cmd
}

func newEditCmd() *cobra.Command {
	var editCSS bool
	cmd := &cobra.Command{
		Use:   "edit <id>",
		Short: "Edit a stored resume's Markdown (or CSS) in $EDITOR",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := strconv.ParseInt(args[0], 10, 64)
			if err != nil {
				return fmt.Errorf("invalid id %q", args[0])
			}
			res, err := fetchResume(id)
			if err != nil {
				return err
			}

			ext := ".md"
			initial := res.Markdown
			if editCSS {
				ext = ".css"
				initial = res.CSS
			}

			tmpFile, err := os.CreateTemp("", "go-my-cv-*"+ext)
			if err != nil {
				return err
			}
			tmpPath := tmpFile.Name()
			defer os.Remove(tmpPath)

			if _, err := tmpFile.WriteString(initial); err != nil {
				tmpFile.Close()
				return err
			}
			tmpFile.Close()

			editor := os.Getenv("EDITOR")
			if editor == "" {
				editor = os.Getenv("VISUAL")
			}
			if editor == "" {
				editor = "vi"
			}

			parts := strings.Fields(editor)
			c := exec.Command(parts[0], append(parts[1:], tmpPath)...)
			c.Stdin = os.Stdin
			c.Stdout = os.Stdout
			c.Stderr = os.Stderr
			if err := c.Run(); err != nil {
				return fmt.Errorf("editor exited with error: %w", err)
			}

			updatedBytes, err := os.ReadFile(tmpPath)
			if err != nil {
				return err
			}
			updated := string(updatedBytes)
			if updated == initial {
				fmt.Println("No changes made.")
				return nil
			}

			var in store.UpdateInput
			if editCSS {
				in.CSS = &updated
			} else {
				in.Markdown = &updated
			}
			if _, err := updateResume(id, in); err != nil {
				return err
			}
			fmt.Printf("Updated resume #%d\n", id)
			return nil
		},
	}
	cmd.Flags().BoolVar(&editCSS, "css", false, "Edit CSS instead of Markdown")
	return cmd
}

func newDeleteCmd() *cobra.Command {
	return &cobra.Command{
		Use:     "delete <id>",
		Aliases: []string{"rm"},
		Short:   "Delete a stored resume",
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := strconv.ParseInt(args[0], 10, 64)
			if err != nil {
				return fmt.Errorf("invalid id %q", args[0])
			}
			var res model.Resume
			if useRemoteAPI() {
				res, err = apiClient().DeleteResume(id)
			} else {
				st, sErr := openLocalStore()
				if sErr != nil {
					return sErr
				}
				res, err = st.Delete(id)
			}
			if err != nil {
				return err
			}
			fmt.Printf("Deleted resume #%d: %s\n", res.ID, res.Name)
			return nil
		},
	}
}

func newDuplicateCmd() *cobra.Command {
	return &cobra.Command{
		Use:     "duplicate <id>",
		Aliases: []string{"dup"},
		Short:   "Duplicate a stored resume",
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := strconv.ParseInt(args[0], 10, 64)
			if err != nil {
				return fmt.Errorf("invalid id %q", args[0])
			}
			var res model.Resume
			if useRemoteAPI() {
				res, err = apiClient().DuplicateResume(id)
			} else {
				st, sErr := openLocalStore()
				if sErr != nil {
					return sErr
				}
				res, err = st.Duplicate(id)
			}
			if err != nil {
				return err
			}
			fmt.Printf("Duplicated resume #%d -> #%d (%s)\n", id, res.ID, res.Name)
			return nil
		},
	}
}

func newImportCmd() *cobra.Command {
	var replace bool
	cmd := &cobra.Command{
		Use:   "import <backup.json>",
		Short: "Import resumes from an Oh My CV JSON backup file",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			raw, err := os.ReadFile(args[0])
			if err != nil {
				return err
			}
			var payload model.StorageJSON
			if err := json.Unmarshal(raw, &payload); err != nil {
				return fmt.Errorf("parse backup json: %w", err)
			}
			var count int
			if useRemoteAPI() {
				count, err = apiClient().ImportBackup(payload, replace)
			} else {
				st, sErr := openLocalStore()
				if sErr != nil {
					return sErr
				}
				count, err = st.ImportJSON(payload, replace)
			}
			if err != nil {
				return err
			}
			fmt.Printf("Imported %d resume(s)\n", count)
			return nil
		},
	}
	cmd.Flags().BoolVar(&replace, "replace", false, "Replace existing resumes instead of merging")
	return cmd
}

func newExportJSONCmd() *cobra.Command {
	var outFile string
	cmd := &cobra.Command{
		Use:   "export-json",
		Short: "Export all stored resumes as an Oh My CV compatible JSON backup",
		RunE: func(cmd *cobra.Command, args []string) error {
			var payload model.StorageJSON
			var err error
			if useRemoteAPI() {
				payload, err = apiClient().ExportBackup()
			} else {
				st, sErr := openLocalStore()
				if sErr != nil {
					return sErr
				}
				payload = st.ExportJSON()
			}
			if err != nil {
				return err
			}
			raw, err := json.MarshalIndent(payload, "", "  ")
			if err != nil {
				return err
			}
			if outFile == "" {
				fmt.Println(string(raw))
				return nil
			}
			if err := os.WriteFile(outFile, raw, 0o644); err != nil {
				return err
			}
			fmt.Printf("Exported backup to %s\n", outFile)
			return nil
		},
	}
	cmd.Flags().StringVarP(&outFile, "output", "o", "", "Write JSON backup to file instead of stdout")
	return cmd
}

func fetchResume(id int64) (model.Resume, error) {
	if useRemoteAPI() {
		return apiClient().GetResume(id)
	}
	st, err := openLocalStore()
	if err != nil {
		return model.Resume{}, err
	}
	return st.Get(id)
}

func updateResume(id int64, in store.UpdateInput) (model.Resume, error) {
	if useRemoteAPI() {
		return apiClient().UpdateResume(id, in)
	}
	st, err := openLocalStore()
	if err != nil {
		return model.Resume{}, err
	}
	return st.Update(id, in)
}
