package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var (
	sourcePath string
	targetPath string
	noColor    bool
)

var rootCmd = &cobra.Command{
	Use:   "env-sync",
	Short: "Detect and fix drift between .env and .env.example files",
	Long: `env-sync is a CLI tool that helps maintain consistency between your .env and .env.example files.
It detects when keys are missing, identifies empty values, and can automatically update
.env.example with smart placeholder values based on common patterns. Perfect for preventing
the "it works on my machine" problem by keeping environment variable documentation in sync.`,
}

func init() {
	rootCmd.PersistentFlags().StringVar(&sourcePath, "source", ".env", "Path to the source .env file")
	rootCmd.PersistentFlags().StringVar(&targetPath, "target", ".env.example", "Path to the target .env.example file")
	rootCmd.PersistentFlags().BoolVar(&noColor, "no-color", false, "Disable colored output")

	// Bind flags to viper
	viper.BindPFlag("source", rootCmd.PersistentFlags().Lookup("source"))
	viper.BindPFlag("target", rootCmd.PersistentFlags().Lookup("target"))
	viper.BindPFlag("no-color", rootCmd.PersistentFlags().Lookup("no-color"))

	// Set environment variable prefix
	viper.SetEnvPrefix("ENV_SYNC")
	viper.AutomaticEnv()

	// Override with environment variables if set
	if viper.IsSet("source") {
		sourcePath = viper.GetString("source")
	}
	if viper.IsSet("target") {
		targetPath = viper.GetString("target")
	}
	if viper.IsSet("no-color") {
		noColor = viper.GetBool("no-color")
	}
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
