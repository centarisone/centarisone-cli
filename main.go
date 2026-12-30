package main

import (
	"os"

	"github.com/spf13/cobra"
)

func main() {
	if err := newRoot().Execute(); err != nil {
		os.Exit(1)
	}
}

func newRoot() *cobra.Command {
	root := &cobra.Command{
		Use:   "centarisone",
		Short: "CentarisOne command line",
		Long: `Work with CentarisOne from the terminal, as a service account.

Profiles are stored in $XDG_CONFIG_HOME/centarisone/config.toml when
XDG_CONFIG_HOME is set, otherwise in $HOME/.config/centarisone/config.toml.
The file mode is 0600. CENTARISONE_ISSUER, CENTARISONE_CLIENT_ID and
CENTARISONE_CLIENT_SECRET together replace the profile.`,
	}
	root.PersistentFlags().String("profile", "default", "profile name in the config file")
	root.AddCommand(
		newLoginCmd(),
		newStatusCmd(),
	)
	silence(root)
	return root
}

func silence(cmd *cobra.Command) {
	cmd.SilenceUsage = true
	for _, child := range cmd.Commands() {
		silence(child)
	}
}

func profileName(cmd *cobra.Command) string {
	name, _ := cmd.Flags().GetString("profile")
	if name == "" {
		return "default"
	}
	return name
}
