package main

import (
	"errors"
	"fmt"
	"time"

	"github.com/centarisone/centarisone-go"
	"github.com/spf13/cobra"
)

func newStatusCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "status",
		Short: "Check the sign-in of a profile",
		Long: `Get a token for the service account and check it. Prints the client ID, the
project number and when the token expires, never the token.`,
		Args: cobra.NoArgs,
		RunE: runStatus,
	}
}

func runStatus(cmd *cobra.Command, _ []string) error {
	account, err := resolve(profileName(cmd))
	if err != nil {
		return err
	}
	client, err := serviceClient(account)
	if err != nil {
		return err
	}
	tokens, err := client.ClientCredentials(cmd.Context())
	if errors.Is(err, centarisone.ErrInvalidClient) {
		return fmt.Errorf("CentarisOne refused the client ID or secret: %w", err)
	}
	if err != nil {
		return err
	}
	claims := tokens.AccessClaims
	fmt.Fprintf(cmd.OutOrStdout(), "client_id=%s\nproject_number=%s\nexpires_at=%s\n",
		claims.ClientID, claims.Audience, claims.ExpiresAt.UTC().Format(time.RFC3339))
	return nil
}
