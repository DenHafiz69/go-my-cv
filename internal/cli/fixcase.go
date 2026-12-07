package cli

import (
	"fmt"
	"os"
	"strconv"

	"github.com/spf13/cobra"

	"github.com/DenHafiz69/go-my-cv/internal/api"
	"github.com/DenHafiz69/go-my-cv/internal/casepolice"
	"github.com/DenHafiz69/go-my-cv/internal/store"
)

func newFixCaseCmd() *cobra.Command {
	var (
		write  bool
		ignore []string
	)

	cmd := &cobra.Command{
		Use:   "fix-case <file.md|id>",
		Short: "Correct casing of tech/brand names (e.g. Github -> GitHub) using case-police",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			target := args[0]

			isFile := false
			var id int64
			var content string

			if info, err := os.Stat(target); err == nil && !info.IsDir() {
				b, err := os.ReadFile(target)
				if err != nil {
					return err
				}
				content = string(b)
				isFile = true
			} else if parsedID, err := strconv.ParseInt(target, 10, 64); err == nil {
				res, err := fetchResume(parsedID)
				if err != nil {
					return err
				}
				id = parsedID
				content = res.Markdown
			} else {
				return fmt.Errorf("input %q is neither an existing file nor a valid resume ID", target)
			}

			var result casepolice.Result
			var err error
			if useRemoteAPI() {
				result, err = apiClient().CasePolice(api.CasePoliceRequest{
					Code:   content,
					Ignore: ignore,
				})
				if err != nil {
					return err
				}
			} else {
				result = casepolice.Replace(content, casepolice.Options{
					Ignore: ignore,
				})
			}

			if len(result.Changed) == 0 {
				fmt.Println("No casing issues found.")
				return nil
			}

			for _, ch := range result.Changed {
				fmt.Printf("  %s -> %s\n", ch.From, ch.To)
			}

			if !write {
				fmt.Printf("\nFound %d issue(s). Re-run with --write (-w) to apply changes.\n", len(result.Changed))
				return nil
			}

			if isFile {
				if err := os.WriteFile(target, []byte(result.Code), 0o644); err != nil {
					return err
				}
				fmt.Printf("\nApplied %d fix(es) to %s\n", len(result.Changed), target)
			} else {
				if _, err := updateResume(id, store.UpdateInput{Markdown: &result.Code}); err != nil {
					return err
				}
				fmt.Printf("\nApplied %d fix(es) to resume #%d\n", len(result.Changed), id)
			}
			return nil
		},
	}

	cmd.Flags().BoolVarP(&write, "write", "w", false, "Apply fixes in-place")
	cmd.Flags().StringSliceVar(&ignore, "ignore", nil, "Words to ignore (comma-separated or repeated)")
	return cmd
}
