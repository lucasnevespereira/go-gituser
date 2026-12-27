package cmd

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestAccountsFileErrors(t *testing.T) {
	if os.Getenv("GITUSER_TEST_SUBPROCESS") == "1" {
		os.Args = append(os.Args[:1], os.Args[3:]...)
		Execute()
		return
	}

	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("GITUSER_TEST_SUBPROCESS", "1")
	configDir := filepath.Join(home, ".config", "gituser")
	if err := os.MkdirAll(configDir, 0700); err != nil {
		t.Fatal(err)
	}
	accountsFile := filepath.Join(configDir, "accounts.json")
	if err := os.WriteFile(accountsFile, []byte("{"), 0600); err != nil {
		t.Fatal(err)
	}

	for _, tc := range []struct {
		command string
		want    string
		fails   bool
	}{
		{command: "work", fails: true},
		{command: "personal", fails: true},
		{command: "school", fails: true},
		{command: "setup", fails: true},
		{command: "setup remove freelance", fails: true},
		{command: "now", fails: true},
		{command: "info", fails: true},
		{command: "freelance", want: `unknown command "freelance"`, fails: true},
		{command: "version", want: "gituser version"},
		{command: "manual", want: "Quick Start"},
		{command: "--help", want: "Usage:"},
	} {
		t.Run(tc.command, func(t *testing.T) {
			args := append([]string{"-test.run=^TestAccountsFileErrors$", "--"}, strings.Fields(tc.command)...)
			output, err := exec.Command(os.Args[0], args...).CombinedOutput()
			got := string(output)
			if tc.fails {
				exitErr, ok := err.(*exec.ExitError)
				if !ok || exitErr.ExitCode() != 1 {
					t.Fatalf("expected exit status 1, got %v\n%s", err, got)
				}
				if !strings.Contains(filepath.ToSlash(got), filepath.ToSlash(accountsFile)) ||
					!strings.Contains(got, "unexpected end of JSON input") {
					t.Fatalf("missing accounts file diagnostic in %q", got)
				}
			} else if err != nil || strings.Contains(got, "accounts.json") {
				t.Fatalf("expected the command to succeed without a configuration error, got %v\n%s", err, got)
			}
			if !strings.Contains(got, tc.want) {
				t.Fatalf("output %q does not contain %q", got, tc.want)
			}
		})
	}
}
