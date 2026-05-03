package cli

import (
	"github.com/spf13/cobra"
)

var RootCommand = &cobra.Command{
	Use:   "cspeak",
	Short: "cspeak -- speech synthsis server",
}

func init() {
	RootCommand.PersistentFlags().BoolP("debug", "d", false, "print debug messages")
}
