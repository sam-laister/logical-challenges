package cmd

import (
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "aoc2026",
	Short: "Runs each aoc day",
	Long:  "Runs each aoc day",
}

func Execute() error {
	return rootCmd.Execute()
}
