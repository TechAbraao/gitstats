package cmd

import (
	"gitstats/internal/github"
	"gitstats/internal/output"
	"github.com/spf13/cobra"
	"encoding/json"
)

var languagesCmd = &cobra.Command{
    Use:   "languages [owner/repository]",
    Short:"Exibe as linguagens utilizadas em um repositório.",
    Args:  cobra.ExactArgs(1),

    RunE: func(cmd *cobra.Command, args []string) error {
        repository := args[0]
        client := github.NewClient()
		
		body, err, statusCode := github.GetLanguagesForRepository(client, repository)
		if err != nil {
			return err
		}

		if statusCode == 404 {
			output.PrintLanguagesInfoNotFound()
			return nil
		}

		var bodyMap map[string]int
		if err := json.Unmarshal(body, &bodyMap); err != nil {
			return err
		}

		output.PrintLanguagesInfo(bodyMap)
		
        return nil
    },
}

func init() {
    rootCmd.AddCommand(languagesCmd)
} 