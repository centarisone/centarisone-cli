package main

import (
	"fmt"

	"github.com/spf13/cobra"
)

func newSSOCmd() *cobra.Command {
	sso := &cobra.Command{
		Use:   "sso",
		Short: "SSO helpers",
	}
	verify := &cobra.Command{
		Use:   "verify-token [token]",
		Short: "Verify an SSO access token",
		Args:  cobra.MaximumNArgs(1),
		RunE:  runVerifyToken,
	}
	sso.AddCommand(verify)
	return sso
}

func runVerifyToken(_ *cobra.Command, _ []string) error {
	// The token argument is ignored. Do not decode a JWT without verification.
	return fmt.Errorf("the Go SDK and hub have no SSO JWT verify")
}
