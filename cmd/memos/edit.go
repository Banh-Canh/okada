/*
Copyright © 2025 NAME HERE <EMAIL ADDRESS>
*/
package memos

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"
)

// editCmd handles editing existing memos.
var editCmd = &cobra.Command{
	Use:   "edit",
	Short: "Select and edit an existing memo",
	Run: func(cmd *cobra.Command, args []string) {
		selectedMemo, host, token := selectMemo()
		if selectedMemo == nil {
			return
		}

		newContent, saved, err := getContentFromEditor(selectedMemo.Content)
		if err != nil {
			fmt.Println("❌ Error opening editor:", err)
			return
		}

		if !saved {
			fmt.Println("👋 File not saved. Aborting edit.")
			return
		}

		// harmless to keep as a secondary check for unchanged content.
		if strings.TrimSpace(newContent) == strings.TrimSpace(selectedMemo.Content) {
			fmt.Println("🤷 Content unchanged. Aborting.")
			return
		}

		if err := updateMemo(host, token, selectedMemo.Name, newContent); err != nil {
			fmt.Println("❌ Error updating memo:", err)
			return
		}
		fmt.Printf("\n✅ Memo '%s' updated successfully!\n", selectedMemo.Name)
	},
}

func init() {
	memosCmd.AddCommand(editCmd)
}
