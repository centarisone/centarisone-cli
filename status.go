package main

import (
	"errors"
	"fmt"

	"github.com/centarisone/centarisone-go"
	"github.com/spf13/cobra"
)

func newStatusCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "status",
		Short: "Print the session for the current API key",
		Long: `Call GET /v1/auth/session and print the session id and email.

A local core on port 20010 can answer 404 until that path exists. The command
prints the API error fields in that case.`,
		RunE: runStatus,
	}
}

func runStatus(cmd *cobra.Command, _ []string) error {
	settings, err := resolve(profileName(cmd))
	if err != nil {
		return err
	}
	if settings.APIKey == "" {
		return fmt.Errorf("api key is missing; set it with centaris login or CENTARIS_API_KEY")
	}

	client := centarisone.NewClient(settings.APIKey, centarisone.WithBaseURL(settings.BaseURL))
	session, err := client.Auth.GetSession(cmd.Context())
	if err != nil {
		var apiErr *centarisone.Error
		if errors.As(err, &apiErr) {
			param := ""
			if apiErr.Param != nil {
				param = *apiErr.Param
			}
			return fmt.Errorf("type=%s code=%s message=%s param=%s request_id=%s status=%d",
				apiErr.Type, apiErr.Code, apiErr.Message, param, apiErr.RequestID, apiErr.HTTPStatusCode)
		}
		return err
	}
	fmt.Fprintf(cmd.OutOrStdout(), "%s %s\n", session.ID, session.Email)
	return nil
}
