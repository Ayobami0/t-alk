package cli

import (
	"fmt"
	"os"
	"t-alk/internal/tui"

	"github.com/spf13/cobra"
)

var (
	host bool
	rejoin bool
)

var rootCmd = &cobra.Command{
	Use:   "talk <command>",
	Short: "A Video confrencing tool for the terminal",
	Run:   run,
}

func init() {
	rootCmd.Flags().BoolVar(&host, "host", false, "Host a talk session")
	rootCmd.Flags().BoolVar(&rejoin, "rejoin", false, "Rejoin a previously joined session")
}

func run(cmd *cobra.Command, args []string) {
	if host {
		// Start a tui with host
		tui.Run()
	}
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}
