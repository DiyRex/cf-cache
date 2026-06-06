// Package config handles persistent storage and resolution of the
// Cloudflare API token. Resolution order (highest priority first):
//
//  1. an explicit --token flag passed on the command line
//  2. the CF_API_TOKEN / CLOUDFLARE_API_TOKEN environment variables
//  3. the on-disk config file (~/.config/cf-cache/config.json)
//
// The config file is always written with 0600 permissions so the token is
// only readable by the owning user.
package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// Config is the on-disk representation of persisted settings.
type Config struct {
	Token string `json:"token"`
}

// ErrNoToken is returned when no token can be resolved from any source.
var ErrNoToken = errors.New(
	"no API token found: run `cf-cache --token <token>` first, " +
		"or set CF_API_TOKEN / CLOUDFLARE_API_TOKEN",
)

// Dir returns the directory that holds the config file, honouring
// XDG_CONFIG_HOME when set and falling back to ~/.config.
func Dir() (string, error) {
	if xdg := os.Getenv("XDG_CONFIG_HOME"); xdg != "" {
		return filepath.Join(xdg, "cf-cache"), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("resolve home directory: %w", err)
	}
	return filepath.Join(home, ".config", "cf-cache"), nil
}

// Path returns the full path to the config file.
func Path() (string, error) {
	dir, err := Dir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "config.json"), nil
}

// Load reads the persisted config. A missing file is not an error; it
// returns an empty Config so callers can fall back to other token sources.
func Load() (Config, error) {
	var cfg Config
	path, err := Path()
	if err != nil {
		return cfg, err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return cfg, nil
		}
		return cfg, fmt.Errorf("read config: %w", err)
	}
	if err := json.Unmarshal(data, &cfg); err != nil {
		return cfg, fmt.Errorf("parse config %s: %w", path, err)
	}
	return cfg, nil
}

// SaveToken persists the token to disk with 0600 permissions, creating the
// config directory if needed. It returns the path written for user feedback.
func SaveToken(token string) (string, error) {
	dir, err := Dir()
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", fmt.Errorf("create config dir: %w", err)
	}
	path := filepath.Join(dir, "config.json")
	data, err := json.MarshalIndent(Config{Token: token}, "", "  ")
	if err != nil {
		return "", fmt.Errorf("encode config: %w", err)
	}
	data = append(data, '\n')

	// Write atomically: a temp file (created 0600) is renamed into place so a
	// reader never observes a partial write and a pre-existing config file
	// can't retain looser permissions. The temp file lives in the same dir to
	// keep the rename on one filesystem.
	tmp, err := os.CreateTemp(dir, ".config-*.json.tmp")
	if err != nil {
		return "", fmt.Errorf("create temp config: %w", err)
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName) // no-op once the rename succeeds
	if err := tmp.Chmod(0o600); err != nil {
		tmp.Close()
		return "", fmt.Errorf("chmod temp config: %w", err)
	}
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return "", fmt.Errorf("write temp config: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return "", fmt.Errorf("close temp config: %w", err)
	}
	if err := os.Rename(tmpName, path); err != nil {
		return "", fmt.Errorf("install config: %w", err)
	}
	return path, nil
}

// ResolveToken applies the documented precedence and returns the first token
// it finds, or ErrNoToken if none is available.
func ResolveToken(flagToken string) (string, error) {
	if flagToken != "" {
		return flagToken, nil
	}
	for _, env := range []string{"CF_API_TOKEN", "CLOUDFLARE_API_TOKEN"} {
		if v := os.Getenv(env); v != "" {
			return v, nil
		}
	}
	cfg, err := Load()
	if err != nil {
		return "", err
	}
	if cfg.Token != "" {
		return cfg.Token, nil
	}
	return "", ErrNoToken
}

// Mask returns a redacted form of a token suitable for printing in logs,
// e.g. "abcd…wxyz". Short tokens are fully masked.
func Mask(token string) string {
	if len(token) <= 8 {
		return "********"
	}
	return token[:4] + "…" + token[len(token)-4:]
}
