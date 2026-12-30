package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/centarisone/centarisone-go"
	"github.com/spf13/cobra"
)

func newLoginCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "login",
		Short: "Store a service account in a profile",
		Long: `Store the issuer, client ID and client secret of a service account in a profile.

The secret comes from CENTARISONE_CLIENT_SECRET, or else from standard input.
There is no flag for it, because a flag stays in the history of the shell.`,
		Example: "  pbpaste | centarisone login --issuer https://auth.example.com --client-id 1234567890123456-abc.apps.example.com",
		Args:    cobra.NoArgs,
		RunE:    runLogin,
	}
	cmd.Flags().String("issuer", "", "address of CentarisOne (profile local: "+localIssuer+")")
	cmd.Flags().String("client-id", "", "client ID of the application with the service account")
	_ = cmd.MarkFlagRequired("client-id")
	return cmd
}

func runLogin(cmd *cobra.Command, _ []string) error {
	name := profileName(cmd)
	issuer, _ := cmd.Flags().GetString("issuer")
	clientID, _ := cmd.Flags().GetString("client-id")
	if issuer == "" && name == "local" {
		issuer = localIssuer
	}
	if issuer == "" {
		return errors.New("--issuer is missing")
	}
	secret, err := readSecret(cmd.InOrStdin())
	if err != nil {
		return err
	}
	account := profile{Issuer: issuer, ClientID: clientID, ClientSecret: secret}
	if _, err := serviceClient(account); err != nil {
		return err
	}
	file, err := loadAll()
	if err != nil {
		return err
	}
	file[name] = account
	if err := writeAll(file); err != nil {
		return err
	}
	fmt.Fprintf(cmd.OutOrStdout(), "saved profile %s; centarisone status checks it\n", name)
	return nil
}

func readSecret(input io.Reader) (string, error) {
	if secret := os.Getenv(clientSecretVariable); secret != "" {
		return secret, nil
	}
	missing := fmt.Errorf("the client secret is missing; set %s or pipe the secret to this command", clientSecretVariable)
	if file, ok := input.(*os.File); ok {
		if info, err := file.Stat(); err != nil || info.Mode()&os.ModeCharDevice != 0 {
			return "", missing
		}
	}
	raw, err := io.ReadAll(io.LimitReader(input, maxSecret+1))
	if err != nil {
		return "", errors.New("the client secret cannot be read from standard input")
	}
	if len(raw) > maxSecret {
		return "", errors.New("standard input is too long for a client secret")
	}
	secret := strings.TrimSpace(string(raw))
	if secret == "" {
		return "", missing
	}
	return secret, nil
}

// serviceClient takes the project number from the client ID, which starts with it.
func serviceClient(account profile) (*centarisone.ServiceClient, error) {
	project, _, found := strings.Cut(account.ClientID, "-")
	if !found {
		return nil, errors.New("the client ID must start with the 16-digit project number and a hyphen")
	}
	return centarisone.NewServiceClient(centarisone.ServiceClientConfig{
		Issuer:        account.Issuer,
		ClientID:      account.ClientID,
		ClientSecret:  centarisone.NewSecret(account.ClientSecret),
		ProjectNumber: project,
	})
}
