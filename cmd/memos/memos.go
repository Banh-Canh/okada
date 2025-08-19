/*
Copyright © 2025 NAME HERE <EMAIL ADDRESS>
*/
package memos

import (
	"github.com/spf13/cobra"

	"github.com/Banh-Canh/okada/cmd"
)

// memosCmd represents the base command when called without any subcommands.
// It groups all the memo-related functionality.
var memosCmd = &cobra.Command{
	Use:   "memos",
	Short: "Create, edit, delete, or print memos",
	Long:  `A command to manage your memos. Use one of the available subcommands (create, edit, delete, print).`,
}

func init() {
	// Add the parent 'memos' command to the root command of your application.
	cmd.RootCmd.AddCommand(memosCmd)
}
