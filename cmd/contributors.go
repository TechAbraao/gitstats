package cmd

import (
	"encoding/json"
	"github.com/spf13/cobra"
	"gitstats/internal/github"
	"gitstats/internal/output"
	"fmt"
)

var contributorsCmd = &cobra.Command{
	Use:   "contributors [owner/repository]",
	Short: "Exibe os contribuidores do repositório.",
	Args:  cobra.ExactArgs(1),

	RunE: func(cmd *cobra.Command, args []string) error {
		repository := args[0]

		client := github.NewClient()
		body, err, statusCode := github.GetContributorsInRepository(client, repository)
		if err != nil {
			return err
		}

		if statusCode == 404 {
			fmt.Println()
			fmt.Println("[X] Repository Not Found.")
			fmt.Println()
			return nil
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
