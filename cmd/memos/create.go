/*
Copyright © 2025 NAME HERE <EMAIL ADDRESS>
*/
package memos

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

// createCmd handles the creation of new memos.
var createCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a new memo",
	Long:  `Opens your default editor to write and create a new memo.`,
	Run: func(cmd *cobra.Command, args []string) {
		host := viper.GetString("host")
		token := viper.GetString("token")
		if host == "" || token == "" {
			fmt.Println("❌ Configuration not found. Please run 'okada login' first.")
			return
		}

		content, saved, err := getContentFromEditor("")
		if err != nil {
			fmt.Println("Error getting content from editor:", err)
			return
		}

		if !saved {
			fmt.Println("👋 File not saved. Aborting create.")
			return
		}

		// This check is still useful in case the user saves an empty file.
		if strings.TrimSpace(content) == "" {
			fmt.Println("📝 Memo content is empty. Aborting.")
			return
		}

		visibility, _ := cmd.Flags().GetString("visibility")
		visibility = strings.ToUpper(visibility)
		allowedVisibilities := map[string]bool{"PRIVATE": true, "PROTECTED": true, "PUBLIC": true}
		if !allowedVisibilities[visibility] {
			fmt.Println("❌ Invalid visibility. Allowed values are: PRIVATE, PROTECTED, PUBLIC.")
			return
		}

		if err := createMemo(host, token, content, visibility); err != nil {
			fmt.Println("❌ Error creating memo:", err)
			return
		}
		fmt.Printf("\n✅ Memo created successfully with %s visibility!\n", visibility)
	},
}

func init() {
	memosCmd.AddCommand(createCmd)
	createCmd.Flags().StringP("visibility", "v", "PRIVATE", "Set memo visibility (PRIVATE, PROTECTED, PUBLIC)")
}
