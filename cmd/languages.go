package cmd

import (
	"gitstats/internal/github"
	// "gitstats/internal/output"
	"github.com/spf13/cobra"
	"fmt"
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

        fmt.Println(string(body))
		fmt.Println(statusCode)
        return nil
    },
}

func init() {
    rootCmd.AddCommand(languagesCmd)
} 