/*
Copyright © 2025 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

// loginCmd represents the command to configure the CLI
var loginCmd = &cobra.Command{
	Use:   "login",
	Short: "Configure the CLI with your Memos server URL and access token",
	Long: `Saves your Memos server URL and access token to a configuration file.
This allows the CLI to make authenticated requests on your behalf.

You can get your access token from your Memos server under Settings > My Account.

Example:
  okada login --host https://demo.usememos.com --access-token <YOUR_ACCESS_TOKEN>`,
	Run: func(cmd *cobra.Command, args []string) {
		host, _ := cmd.Flags().GetString("host")
		accessToken, _ := cmd.Flags().GetString("access-token")

		fmt.Println("Configuring CLI for host:", host)

		viper.Set("host", host)
		viper.Set("token", accessToken)

		configBaseDir, err := os.UserConfigDir()
		if err != nil {
			fmt.Println("Error finding user config directory:", err)
			return
		}

		configDir := filepath.Join(configBaseDir, "okada")
		configPath := filepath.Join(configDir, "config.yaml")

		if err := os.MkdirAll(configDir, 0755); err != nil {
			fmt.Println("Error creating config directory:", err)
			return
		}

		if err := viper.WriteConfigAs(configPath); err != nil {
			fmt.Println("Error saving configuration:", err)
			return
		}

		fmt.Println("\n✅ Configuration successful!")
		fmt.Printf("Configuration saved to %s\n", configPath)
	},
}

func init() {
	RootCmd.AddCommand(loginCmd)

	loginCmd.Flags().StringP("host", "H", "", "Memos server URL (e.g., https://demo.usememos.com)")
	loginCmd.Flags().StringP("access-token", "t", "", "Your Memos access token")
	loginCmd.MarkFlagRequired("host")         //nolint:all
	loginCmd.MarkFlagRequired("access-token") //nolint:all

	cobra.OnInitialize(initConfig)
}

// initConfig reads in config file and ENV variables if set.
func initConfig() {
	// Get the OS-specific user config directory.
	configBaseDir, err := os.UserConfigDir()
	cobra.CheckErr(err)
	// Define the full path for our application's config directory.
	configDir := filepath.Join(configBaseDir, "okada")
	// Set the configuration file name, type, and path for Viper to search.
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath(configDir)

	if err := viper.ReadInConfig(); err == nil { //nolint:all
		// fmt.Println("Using config file:", viper.ConfigFileUsed())
	}
}
