/*
Copyright © 2025 NAME HERE <EMAIL ADDRESS>
*/
package memos

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"
)

// printCmd handles printing a memo's content.
var printCmd = &cobra.Command{
	Use:   "print",
	Short: "Select and print a memo's content",
	Run: func(cmd *cobra.Command, args []string) {
		selectedMemo, _, _ := selectMemo()
		if selectedMemo == nil {
			return
		}
		fmt.Println("\n--- Memo Content ---")
		fmt.Println(strings.TrimSpace(selectedMemo.Content))
		fmt.Println("--------------------")
	},
}

func init() {
	memosCmd.AddCommand(printCmd)
}
