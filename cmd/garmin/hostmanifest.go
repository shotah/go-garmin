package main

import (
	"os"

	"github.com/spf13/cobra"

	"github.com/shotah/go-garmin/garmin"
)

var hostManifestCmd = &cobra.Command{
	Use:   "host-manifest",
	Short: "Print host grant shape as JSON",
	Long:  "Machine-readable env keys and auth hop for gantree / ai-gantry. No login required.",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		return garmin.WriteHostManifest(os.Stdout)
	},
}

func init() {
	rootCmd.AddCommand(hostManifestCmd)
}
