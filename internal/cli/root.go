package cli

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

func NewRootCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:           "foundry",
		Short:         "foundry-memory CLI",
		SilenceUsage:  true,
		SilenceErrors: true,
	}

	cmd.AddCommand(newSyncCommand())
	return cmd
}

func printError(err error) {
	fmt.Fprintln(os.Stderr, "Error:", err)
}
