package cli

import (
	"context"
	"fmt"
	"os"

	"foundry-memory/internal/filesystem"
	"foundry-memory/internal/providers"
	syncsvc "foundry-memory/internal/sync"

	"github.com/spf13/cobra"
)

func newSyncCommand() *cobra.Command {
	var memoryOnly bool
	var projectCapturePath string

	cmd := &cobra.Command{
		Use:   "sync",
		Short: "Sync capture files into structured memory",
		RunE: func(cmd *cobra.Command, args []string) error {
			if !memoryOnly {
				return fmt.Errorf("this command requires --memory")
			}

			homeDir, err := os.UserHomeDir()
			if err != nil {
				printError(fmt.Errorf("resolve home directory: %w", err))
				return err
			}

			provider, err := providers.NewOpenAIProviderFromEnv()
			if err != nil {
				printError(err)
				return err
			}

			discovery := filesystem.NewDiscovery(homeDir, mustGetwd())
			writer := filesystem.NewMemoryWriter()
			finalizer := filesystem.NewRenameFinalizer()
			service := syncsvc.NewService(discovery, provider, writer, finalizer)

			summary, err := service.Run(context.Background(), projectCapturePath)
			if err != nil {
				printError(err)
				return err
			}

			fmt.Fprintln(cmd.OutOrStdout(), "Foundry Memory Sync Complete")
			fmt.Fprintf(cmd.OutOrStdout(), "Agents processed: %d\n", summary.AgentsProcessed)
			fmt.Fprintf(cmd.OutOrStdout(), "Projects processed: %d\n", summary.ProjectsProcessed)
			fmt.Fprintf(cmd.OutOrStdout(), "Semantic entries: %d\n", summary.SemanticEntries)
			fmt.Fprintf(cmd.OutOrStdout(), "Episodic entries: %d\n", summary.EpisodicEntries)
			fmt.Fprintf(cmd.OutOrStdout(), "Procedural entries: %d\n", summary.ProceduralEntries)

			return nil
		},
	}

	cmd.Flags().BoolVar(&memoryOnly, "memory", false, "sync memory capture files")
	cmd.Flags().StringVar(&projectCapturePath, "project-capture", "", "optional explicit project capture file path")
	return cmd
}

func mustGetwd() string {
	wd, err := os.Getwd()
	if err != nil {
		return "."
	}
	return wd
}
