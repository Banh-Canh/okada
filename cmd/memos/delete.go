/*
Copyright © 2025 NAME HERE <EMAIL ADDRESS>
*/
package memos

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
)

// deleteCmd handles deleting existing memos.
var deleteCmd = &cobra.Command{
	Use:   "delete",
	Short: "Select and delete a memo",
	Run: func(cmd *cobra.Command, args []string) {
		selectedMemo, host, token := selectMemo()
		if selectedMemo == nil {
			return
		}

		fmt.Printf("Are you sure you want to delete memo '%s'? [y/N]: ", selectedMemo.Name)
		reader := bufio.NewReader(os.Stdin)
		input, _ := reader.ReadString('\n')
		if strings.ToLower(strings.TrimSpace(input)) != "y" {
			fmt.Println("Deletion cancelled.")
			return
		}

		if err := deleteMemo(host, token, selectedMemo.Name); err != nil {
			fmt.Println("❌ Error deleting memo:", err)
			return
		}
		fmt.Printf("\n✅ Memo '%s' deleted successfully!\n", selectedMemo.Name)
	},
}

func init() {
	memosCmd.AddCommand(deleteCmd)
}
