package cmd

import (
	"encoding/json"
	"github.com/spf13/cobra"
	"gitstats/internal/github"
	"gitstats/internal/output"
)

var contributorsCmd = &cobra.Command{
	Use:   "contributors [owner/repository]",
	Short: "Exibe os contribuidores do repositório.",
	Args:  cobra.ExactArgs(1),

	RunE: func(cmd *cobra.Command, args []string) error {
		repository := args[0]

		client := github.NewClient()
		body, err := github.GetContributorsInRepository(client, repository)
		if err != nil {
			return err
		}

		var contributors []output.ContributorsOutput
		if err := json.Unmarshal(body, &contributors); err != nil {
			return err
		}

		output.PrintContributorsInfo(contributors)

		return nil
	},
}

func init() {
	rootCmd.AddCommand(contributorsCmd)
}
