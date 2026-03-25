package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/spf13/pflag"
)

func writeConfig(t *testing.T, body string) string {
	t.Helper()

	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatalf("write config: %v", err)
	}

	return dir
}

func TestConfigFileWinsWhenFlagNotExplicitlySet(t *testing.T) {
	dir := writeConfig(t, "priority: 4\n")
	v := New()
	v.AddConfigPath(dir)

	flags := pflag.NewFlagSet("test", pflag.ContinueOnError)
	flags.Int("priority", 0, "test priority")
	if err := v.BindPFlag("priority", flags.Lookup("priority")); err != nil {
		t.Fatalf("bind flag: %v", err)
	}
	v.SetDefault("priority", 6)

	if err := Init(v); err != nil {
		t.Fatalf("init config: %v", err)
	}

	if got := v.GetInt("priority"); got != 4 {
		t.Fatalf("priority = %d, want 4", got)
	}
}

func TestEnvOverridesConfigFile(t *testing.T) {
	dir := writeConfig(t, "priority: 4\n")
	v := New()
	v.AddConfigPath(dir)
	t.Setenv("PRIORITY", "3")

	if err := v.BindEnv("priority", "PRIORITY"); err != nil {
		t.Fatalf("bind env: %v", err)
	}
	v.SetDefault("priority", 6)

	if err := Init(v); err != nil {
		t.Fatalf("init config: %v", err)
	}

	if got := v.GetInt("priority"); got != 3 {
		t.Fatalf("priority = %d, want 3", got)
	}
}

func TestExplicitFlagOverridesEnvAndConfig(t *testing.T) {
	dir := writeConfig(t, "priority: 4\n")
	v := New()
	v.AddConfigPath(dir)
	t.Setenv("PRIORITY", "3")

	flags := pflag.NewFlagSet("test", pflag.ContinueOnError)
	flags.Int("priority", 0, "test priority")
	if err := flags.Set("priority", "2"); err != nil {
		t.Fatalf("set flag: %v", err)
	}

	if err := v.BindEnv("priority", "PRIORITY"); err != nil {
		t.Fatalf("bind env: %v", err)
	}
	if err := v.BindPFlag("priority", flags.Lookup("priority")); err != nil {
		t.Fatalf("bind flag: %v", err)
	}
	v.SetDefault("priority", 6)

	if err := Init(v); err != nil {
		t.Fatalf("init config: %v", err)
	}

	if got := v.GetInt("priority"); got != 2 {
		t.Fatalf("priority = %d, want 2", got)
	}
}

func TestSetOverridesEverything(t *testing.T) {
	dir := writeConfig(t, "priority: 4\n")
	v := New()
	v.AddConfigPath(dir)
	t.Setenv("PRIORITY", "3")

	flags := pflag.NewFlagSet("test", pflag.ContinueOnError)
	flags.Int("priority", 0, "test priority")
	if err := flags.Set("priority", "2"); err != nil {
		t.Fatalf("set flag: %v", err)
	}

	if err := v.BindEnv("priority", "PRIORITY"); err != nil {
		t.Fatalf("bind env: %v", err)
	}
	if err := v.BindPFlag("priority", flags.Lookup("priority")); err != nil {
		t.Fatalf("bind flag: %v", err)
	}
	v.SetDefault("priority", 6)

	if err := Init(v); err != nil {
		t.Fatalf("init config: %v", err)
	}

	v.Set("priority", 1)

	if got := v.GetInt("priority"); got != 1 {
		t.Fatalf("priority = %d, want 1", got)
	}
}
