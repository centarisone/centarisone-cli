package main

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/pelletier/go-toml/v2"
)

const (
	localIssuer = "http://127.0.0.1:20010"

	issuerVariable       = "CENTARISONE_ISSUER"
	clientIDVariable     = "CENTARISONE_CLIENT_ID"
	clientSecretVariable = "CENTARISONE_CLIENT_SECRET"

	maxSecret = 4 << 10
)

type profile struct {
	Issuer       string `toml:"issuer,omitempty"`
	ClientID     string `toml:"client_id,omitempty"`
	ClientSecret string `toml:"client_secret,omitempty"`
	APIKey       string `toml:"api_key,omitempty"`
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

// resolve takes all three settings from the environment or all three from the profile.
// Mixing them could send the secret of one instance to another.
func resolve(name string) (profile, error) {
	fromEnvironment := profile{
		Issuer:       os.Getenv(issuerVariable),
		ClientID:     os.Getenv(clientIDVariable),
		ClientSecret: os.Getenv(clientSecretVariable),
	}
	if fromEnvironment != (profile{}) {
		if !fromEnvironment.complete() {
			return profile{}, fmt.Errorf("set all of %s, %s and %s, or none to use a profile", issuerVariable, clientIDVariable, clientSecretVariable)
		}
		return fromEnvironment, nil
	}
	file, err := loadAll()
	if err != nil {
		return profile{}, err
	}
	stored := file[name]
	switch {
	case stored.complete():
		return stored, nil
	case stored.APIKey != "":
		return profile{}, fmt.Errorf("profile %s has an API key, which CentarisOne no longer accepts; run centarisone login --profile %s with a client ID and secret", name, name)
	default:
		return profile{}, fmt.Errorf("profile %s has no sign-in; run centarisone login --profile %s", name, name)
	}
}

func (p profile) complete() bool {
	return p.Issuer != "" && p.ClientID != "" && p.ClientSecret != ""
}
