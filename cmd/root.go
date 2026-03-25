package cmd

import (
	"fmt"
	"main/config"

	"github.com/spf13/cobra"
)

var appViper = config.New()

var rootCmd = &cobra.Command{
	Use: "root",
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		return config.Init(appViper)
	},
	Run: func(cmd *cobra.Command, args []string) {
		priority := appViper.GetInt("priority")
		fmt.Printf("priority: %d\n", priority)
	},
}

func Execute() error {
	return rootCmd.Execute()
}

func init() {
	rootCmd.Flags().IntP("priority", "p", 0, "priority, 1 is highest, 6 is lowest")
	_ = appViper.BindEnv("priority", "PRIORITY")
	_ = appViper.BindPFlag("priority", rootCmd.Flags().Lookup("priority"))
	appViper.SetDefault("priority", 6)
}
