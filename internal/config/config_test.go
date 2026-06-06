package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMask(t *testing.T) {
	tests := map[string]string{
		"":                      "********",
		"short":                 "********",
		"cf_abcd1234567890wxyz": "cf_a…wxyz",
	}
	for in, want := range tests {
		if got := Mask(in); got != want {
			t.Errorf("Mask(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestSaveAndResolveToken(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	// Make sure env-var sources don't shadow the file under test.
	t.Setenv("CF_API_TOKEN", "")
	t.Setenv("CLOUDFLARE_API_TOKEN", "")

	path, err := SaveToken("cf_secrettoken_value")
	if err != nil {
		t.Fatalf("SaveToken: %v", err)
	}
	if !strings.HasPrefix(path, dir) {
		t.Errorf("config written to %q, expected under %q", path, dir)
	}

	// File must be owner-only (0600).
	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("stat: %v", err)
	}
	if perm := info.Mode().Perm(); perm != 0o600 {
		t.Errorf("config perm = %o, want 600", perm)
	}

	got, err := ResolveToken("")
	if err != nil {
		t.Fatalf("ResolveToken: %v", err)
	}
	if got != "cf_secrettoken_value" {
		t.Errorf("ResolveToken = %q, want saved token", got)
	}
}

func TestResolvePrecedence(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("CF_API_TOKEN", "env_token")
	t.Setenv("CLOUDFLARE_API_TOKEN", "")

	// Flag beats env.
	if got, _ := ResolveToken("flag_token"); got != "flag_token" {
		t.Errorf("flag precedence: got %q", got)
	}
	// Env beats file (no file written here).
	if got, _ := ResolveToken(""); got != "env_token" {
		t.Errorf("env precedence: got %q", got)
	}
}

func TestResolveMissing(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(t.TempDir(), "empty"))
	t.Setenv("CF_API_TOKEN", "")
	t.Setenv("CLOUDFLARE_API_TOKEN", "")
	if _, err := ResolveToken(""); err == nil {
		t.Error("expected ErrNoToken, got nil")
	}
}
