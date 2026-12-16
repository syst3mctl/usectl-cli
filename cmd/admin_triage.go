package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/giorgi/usectl/api"
	"github.com/giorgi/usectl/output"
)

// usectl admin triage — the training set collected from failed-deploy triage.

var adminTriageCmd = &cobra.Command{
	Use:   "triage",
	Short: "Training set collected from failed-deploy triage",
	Long: `Every failed deploy the triage model diagnoses is kept as a training
example: the masked facts the model read, its diagnosis, and whether the app
recovered afterwards.

  usectl admin triage stats                     rows per category
  usectl admin triage export -o triage.jsonl    download everything as JSON Lines
  usectl admin triage export --after 2026-12-01T00:00:00Z -o new.jsonl`,
}

var adminTriageStatsCmd = &cobra.Command{
	Use:   "stats",
	Short: "Rows in the training set, per diagnosed category",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		client, err := api.NewClient(apiURL)
		if err != nil {
			return err
		}
		s, err := client.AdminTriageDatasetStats()
		if err != nil {
			return err
		}
		if jsonOutput {
			return output.JSON(s)
		}
		if s.Total == 0 {
			fmt.Println("No rows yet — they are stored as deploys fail and get diagnosed.")
			return nil
		}
		rows := make([][]string, 0, len(s.Categories))
		for _, c := range s.Categories {
			rows = append(rows, []string{c.Category, fmt.Sprint(c.Rows), fmt.Sprint(c.Fixed), fmt.Sprint(c.Unresolved), fmt.Sprint(c.Pending)})
		}
		output.Table([]string{"CATEGORY", "ROWS", "FIXED", "UNRESOLVED", "PENDING"}, rows)
		fmt.Printf("\nTotal: %d\n", s.Total)
		return nil
	},
}

var adminTriageExportCmd = &cobra.Command{
	Use:   "export",
	Short: "Download the training set as JSON Lines",
	Long: `Writes one JSON object per line: facts (masked), label and outcome.
The facts are customer build and crash logs — keep the file private.`,
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		client, err := api.NewClient(apiURL)
		if err != nil {
			return err
		}
		after, _ := cmd.Flags().GetString("after")
		path, _ := cmd.Flags().GetString("output")
		out := os.Stdout
		if path != "" && path != "-" {
			f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
			if err != nil {
				return err
			}
			defer f.Close()
			out = f
		}
		n, err := client.AdminExportTriageDataset(out, after)
		if err != nil {
			return err
		}
		if out != os.Stdout {
			fmt.Printf("Wrote %d row(s) to %s\n", n, path)
		}
		return nil
	},
}

func init() {
	adminTriageExportCmd.Flags().StringP("output", "o", "", "File to write (default: standard output)")
	adminTriageExportCmd.Flags().String("after", "", "Only rows created after this RFC 3339 time")
	adminTriageCmd.AddCommand(adminTriageStatsCmd, adminTriageExportCmd)
	adminCmd.AddCommand(adminTriageCmd)
}
