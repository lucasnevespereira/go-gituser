package cmd

import (
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/lucasnevespereira/go-gituser/internal/models"
)

func TestMatchingModesReportsAmbiguousIdentities(t *testing.T) {
	accounts := &models.Accounts{Work: models.Account{
		Username: "shared", Email: "shared@example.com", SSHKeyPath: "/tmp/work-key",
	}}
	accounts.Set("freelance", models.Account{
		Username: "shared", Email: "shared@example.com", SSHKeyPath: "/tmp/freelance-key",
	})

	current := &models.Account{Username: "shared", Email: "shared@example.com"}
	if got, want := matchingModes(accounts, current), []string{"work", "freelance"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("matching modes = %v, want %v", got, want)
	}

	current.SSHKeyPath = "/tmp/freelance-key"
	if got, want := matchingModes(accounts, current), []string{"freelance"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("matching modes with loaded SSH key = %v, want %v", got, want)
	}
}

func TestNowInRepoWithItsOwnIdentity(t *testing.T) {
	if os.Getenv("GITUSER_TEST_SUBPROCESS") == "1" {
		os.Args = []string{os.Args[0], "now"}
		Execute()
		return
	}

	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("GIT_CONFIG_GLOBAL", filepath.Join(home, "gitconfig"))
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	configDir := filepath.Join(home, ".config", "gituser")
	if err := os.MkdirAll(configDir, 0700); err != nil {
		t.Fatal(err)
	}
	accounts := `{"personal":{"username":"alice","email":"alice@home.com","signingkeyid":"HOMEKEY"},"work":{"username":"alice-work","email":"alice@work.com"}}`
	if err := os.WriteFile(filepath.Join(configDir, "accounts.json"), []byte(accounts), 0600); err != nil {
		t.Fatal(err)
	}
	repo := t.TempDir()
	for _, args := range [][]string{
		{"init", "-q"},
		{"config", "--global", "user.name", "alice"},
		{"config", "--global", "user.email", "alice@home.com"},
		{"config", "--global", "user.signingkey", "HOMEKEY"},
		{"config", "user.name", "alice-work"},
		{"config", "user.email", "alice@work.com"},
	} {
		if out, err := exec.Command("git", append([]string{"-C", repo}, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}

	now := func(dir string) string {
		t.Helper()
		cmd := exec.Command(os.Args[0], "-test.run=^TestNowInRepoWithItsOwnIdentity$")
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "GITUSER_TEST_SUBPROCESS=1")
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("now: %v\n%s", err, out)
		}
		return string(out)
	}
	if got := now(repo); !strings.Contains(got, "on the work account") || !strings.Contains(got, "This repo sets its own identity") {
		t.Fatalf("inside the repo: %s", got)
	}
	if got := now(home); !strings.Contains(got, "on the personal account") || strings.Contains(got, "This repo") {
		t.Fatalf("outside the repo: %s", got)
	}
}
