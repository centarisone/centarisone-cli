package main

import (
	"fmt"

	"github.com/spf13/cobra"
)

func newListenCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "listen",
		Short: "Forward live events",
		RunE:  runListen,
	}
	cmd.Flags().String("forward-to", "", "URL that would receive live events")
	return cmd
}

func runListen(cmd *cobra.Command, _ []string) error {
	// Accept --forward-to so the flag exists. Do not open a tunnel or dial it.
	if _, err := cmd.Flags().GetString("forward-to"); err != nil {
		return err
	}
	return fmt.Errorf("the OpenAPI hub has no event stream")
}
