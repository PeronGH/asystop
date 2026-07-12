package main

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"
)

func newRootCommand() *cobra.Command {
	sections := []struct {
		title   string
		command *cobra.Command
	}{
		{"CPU", newCPUCommand()},
		{"Memory", newMemoryCommand()},
		{"Battery", newBatteryCommand()},
		{"Charger", newChargerCommand()},
		{"UFS", newUFSCommand()},
		{"Panel", newPanelCommand()},
	}
	root := &cobra.Command{
		Use:           "asystop",
		Short:         "Inspect Android and Linux system performance",
		Args:          cobra.NoArgs,
		SilenceErrors: true,
		SilenceUsage:  true,
		RunE: func(command *cobra.Command, _ []string) error {
			out := command.OutOrStdout()
			for index, section := range sections {
				if index > 0 {
					if _, err := fmt.Fprintln(out); err != nil {
						return err
					}
				}
				if _, err := fmt.Fprintf(out, "[%s]\n", strings.ToUpper(section.title)); err != nil {
					return err
				}
				section.command.SetOut(out)
				if err := section.command.RunE(section.command, nil); err != nil {
					if _, writeErr := fmt.Fprintf(out, "Error: %v\n", err); writeErr != nil {
						return writeErr
					}
				}
			}
			return nil
		},
	}
	for _, section := range sections {
		root.AddCommand(section.command)
	}
	return root
}
