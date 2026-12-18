package cmd

import (
	"github.com/heguangyu1989/celo/pkg/config"
	"github.com/heguangyu1989/celo/pkg/utils"
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "celo",
	Short: "Efficiency, at speed.",
	// Errors are printed once in main; cobra must not print them or usage.
	SilenceErrors: true,
	SilenceUsage:  true,
}

func init() {
	rootCmd.PersistentFlags().String("config", config.DefaultPath(), "config file path")

	rootCmd.PersistentPreRunE = func(cmd *cobra.Command, args []string) error {
		configFile, _ := cmd.Flags().GetString("config")
		if utils.FileExists(configFile) {
			return config.LoadConfig(configFile)
		}
		return nil
	}

	rootCmd.AddCommand(GetBuildInfoCmd())
	rootCmd.AddCommand(GetMD5Cmd())
	rootCmd.AddCommand(GetGenDefaultCmd())
	rootCmd.AddCommand(GetMergeCommand())
	rootCmd.AddCommand(GetMRCmd())
	rootCmd.AddCommand(GetEnvListCmd())
	rootCmd.AddCommand(GetVCCmd())
	rootCmd.AddCommand(GetDockerCmd())
	rootCmd.AddCommand(GetNetCmd())
	rootCmd.AddCommand(GetBenchCmd())
	rootCmd.AddCommand(GetSyncCmd())
}

func Execute() error {
	return rootCmd.Execute()
}
