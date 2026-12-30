package main

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/pelletier/go-toml/v2"
	"github.com/spf13/cobra"
)

const (
	productionBaseURL = "https://api.centarisone.com"
	localBaseURL      = "http://127.0.0.1:20010"
)

type profile struct {
	APIKey        string `toml:"api_key"`
	WebhookSecret string `toml:"webhook_secret"`
	BaseURL       string `toml:"base_url"`
}

func defaultBaseURL(name string) string {
	if name == "local" {
		return localBaseURL
	}
	return productionBaseURL
}

func configPath() (string, error) {
	if dir := os.Getenv("XDG_CONFIG_HOME"); dir != "" {
		return filepath.Join(dir, "centarisone", "config.toml"), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("centarisone: home directory: %w", err)
	}
	return filepath.Join(home, ".config", "centarisone", "config.toml"), nil
}

func loadAll() (map[string]profile, error) {
	path, err := configPath()
	if err != nil {
		return nil, err
	}
	body, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return map[string]profile{}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("centarisone: read config: %w", err)
	}
	if len(bytes.TrimSpace(body)) == 0 {
		return map[string]profile{}, nil
	}
	file := map[string]profile{}
	if err := toml.Unmarshal(body, &file); err != nil {
		return nil, fmt.Errorf("centarisone: parse config: %w", err)
	}
	return file, nil
}

func writeAll(file map[string]profile) error {
	path, err := configPath()
	if err != nil {
		return err
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("centarisone: create config dir: %w", err)
	}
	body, err := toml.Marshal(file)
	if err != nil {
		return fmt.Errorf("centarisone: encode config: %w", err)
	}

	tmp, err := os.CreateTemp(dir, ".config.toml.*")
	if err != nil {
		return fmt.Errorf("centarisone: write config: %w", err)
	}
	tmpName := tmp.Name()
	ok := false
	defer func() {
		if !ok {
			_ = os.Remove(tmpName)
		}
	}()
	if _, err := tmp.Write(body); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("centarisone: write config: %w", err)
	}
	if err := tmp.Chmod(0o600); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("centarisone: write config: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("centarisone: write config: %w", err)
	}
	if err := os.Rename(tmpName, path); err != nil {
		return fmt.Errorf("centarisone: write config: %w", err)
	}
	ok = true
	if err := os.Chmod(path, 0o600); err != nil {
		return fmt.Errorf("centarisone: write config: %w", err)
	}
	return nil
}

func resolve(name string) (profile, error) {
	file, err := loadAll()
	if err != nil {
		return profile{}, err
	}
	stored := file[name]
	return profile{
		APIKey:        firstNonEmpty(os.Getenv("CENTARIS_API_KEY"), stored.APIKey),
		WebhookSecret: firstNonEmpty(os.Getenv("CENTARIS_WEBHOOK_SECRET"), stored.WebhookSecret),
		BaseURL:       firstNonEmpty(os.Getenv("CENTARIS_BASE_URL"), stored.BaseURL, defaultBaseURL(name)),
	}, nil
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return ""
}

func addCredentialFlags(cmd *cobra.Command) {
	cmd.Flags().String("api-key", "", "Secret API key (sk_test_ or sk_live_)")
	cmd.Flags().String("webhook-secret", "", "webhook signing secret (whsec_)")
	cmd.Flags().String("base-url", "", "API base URL")
}

func runSaveProfile(cmd *cobra.Command, _ []string) error {
	name := profileName(cmd)
	file, err := loadAll()
	if err != nil {
		return err
	}
	current := file[name]
	if cmd.Flags().Changed("api-key") {
		current.APIKey, _ = cmd.Flags().GetString("api-key")
	}
	if cmd.Flags().Changed("webhook-secret") {
		current.WebhookSecret, _ = cmd.Flags().GetString("webhook-secret")
	}
	if cmd.Flags().Changed("base-url") {
		current.BaseURL, _ = cmd.Flags().GetString("base-url")
	} else if current.BaseURL == "" {
		current.BaseURL = defaultBaseURL(name)
	}
	file[name] = current
	if err := writeAll(file); err != nil {
		return err
	}
	fmt.Fprintf(cmd.OutOrStdout(), "saved profile %s\n", name)
	return nil
}
