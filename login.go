package main

import "github.com/spf13/cobra"

func newLoginCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "login",
		Short: "Store an API key, webhook secret, and base URL in a profile",
		RunE:  runSaveProfile,
	}
	addCredentialFlags(cmd)
	return cmd
}

func newConfigCmd() *cobra.Command {
	config := &cobra.Command{
		Use:   "config",
		Short: "Write CLI profile settings",
	}
	set := &cobra.Command{
		Use:   "set",
		Short: "Write an API key, webhook secret, and base URL in a profile",
		RunE:  runSaveProfile,
	}
	addCredentialFlags(set)
	config.AddCommand(set)
	return config
}
