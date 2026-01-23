package config

import (
	"flag"
	"os"
	"reflect"
	"testing"
)

// resetFlags resets global flag state for each test
func resetFlags(args []string) func() {
	origArgs := os.Args
	origCommandLine := flag.CommandLine

	flag.CommandLine = flag.NewFlagSet(os.Args[0], flag.ContinueOnError)
	os.Args = args

	return func() {
		flag.CommandLine = origCommandLine
		os.Args = origArgs
	}
}

// helper to set env vars temporarily
func withEnv(env map[string]string) func() {
	orig := make(map[string]*string)

	for k, v := range env {
		if val, ok := os.LookupEnv(k); ok {
			tmp := val
			orig[k] = &tmp
		} else {
			orig[k] = nil
		}
		_ = os.Setenv(k, v)
	}

	return func() {
		for k, v := range orig {
			if v == nil {
				_ = os.Unsetenv(k)
			} else {
				_ = os.Setenv(k, *v)
			}
		}
	}
}

func TestInitConfig_Defaults(t *testing.T) {
	cleanup := resetFlags([]string{"cmd"})
	defer cleanup()

	cfg, err := InitConfig()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	want := &Config{
		Host:                   "localhost",
		User:                   "root",
		Pass:                   "taosdata",
		Port:                   6041,
		DB:                     "",
		DSN:                    "",
		SchemaOverviewFilePath: "",
	}

	if !reflect.DeepEqual(cfg, want) {
		t.Fatalf("config mismatch\nwant: %+v\ngot:  %+v", want, cfg)
	}
}

func TestInitConfig_FromEnv(t *testing.T) {
	envCleanup := withEnv(map[string]string{
		"TDENGINE_HOST":                 "env-host",
		"TDENGINE_USER":                 "env-user",
		"TDENGINE_PASS":                 "env-pass",
		"TDENGINE_PORT":                 "6030",
		"TDENGINE_DB":                   "env-db",
		"TDENGINE_DSN":                  "env-dsn",
		"TDENGINE_SCHEMA_OVERVIEW_FILE": "/tmp/schema.json",
	})
	defer envCleanup()

	cleanup := resetFlags([]string{"cmd"})
	defer cleanup()

	cfg, err := InitConfig()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if cfg.Host != "env-host" ||
		cfg.User != "env-user" ||
		cfg.Pass != "env-pass" ||
		cfg.Port != 6030 ||
		cfg.DB != "env-db" ||
		cfg.DSN != "env-dsn" ||
		cfg.SchemaOverviewFilePath != "/tmp/schema.json" {
		t.Fatalf("env config not applied correctly: %+v", cfg)
	}
}

func TestInitConfig_FlagOverridesEnv(t *testing.T) {
	envCleanup := withEnv(map[string]string{
		"TDENGINE_HOST": "env-host",
		"TDENGINE_PORT": "6030",
	})
	defer envCleanup()

	cleanup := resetFlags([]string{
		"cmd",
		"-host=flag-host",
		"-port=6049",
	})
	defer cleanup()

	cfg, err := InitConfig()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if cfg.Host != "flag-host" {
		t.Fatalf("flag should override env, got host=%s", cfg.Host)
	}
	if cfg.Port != 6049 {
		t.Fatalf("flag should override env, got port=%d", cfg.Port)
	}
}

func TestInitConfig_InvalidPortEnv(t *testing.T) {
	envCleanup := withEnv(map[string]string{
		"TDENGINE_PORT": "not-a-number",
	})
	defer envCleanup()

	cleanup := resetFlags([]string{"cmd"})
	defer cleanup()

	_, err := InitConfig()
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}
