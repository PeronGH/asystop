package main

import "github.com/spf13/cobra"

func newRootCommand() *cobra.Command {
	root := &cobra.Command{
		Use:           "asystop",
		Short:         "Inspect Android and Linux system performance",
		Args:          cobra.NoArgs,
		SilenceErrors: true,
		SilenceUsage:  true,
	}
	root.AddCommand(newCPUCommand(), newBatteryCommand(), newChargerCommand(), newUFSCommand(), newPanelCommand(), newMemoryCommand())
	return root
}
