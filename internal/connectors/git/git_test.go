package git

import (
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/lucasnevespereira/go-gituser/internal/models"
)

func useTempGlobalConfig(t *testing.T) {
	t.Helper()
	t.Setenv("GIT_CONFIG_GLOBAL", filepath.Join(t.TempDir(), "gitconfig"))
}

func getAll(t *testing.T, key string) []string {
	t.Helper()
	out, _ := exec.Command("git", "config", "--global", "--get-all", key).Output()
	if s := strings.TrimSpace(string(out)); s != "" {
		return strings.Split(s, "\n")
	}
	return nil
}

func TestReadConfigOnEmptyConfig(t *testing.T) {
	useTempGlobalConfig(t)
	if got := NewGitConnector().ReadConfig(); *got != (models.Account{}) {
		t.Fatalf("ReadConfig = %+v, want empty", got)
	}
}

func TestSetConfigKeepsValuesLiteral(t *testing.T) {
	useTempGlobalConfig(t)
	c := NewGitConnector()
	account := &models.Account{Username: "Jane $(echo x) Doe", Email: "jane@example.com"}

	// Twice: the second switch used to add a value instead of replacing it.
	for range 2 {
		if err := c.SetConfig(account); err != nil {
			t.Fatal(err)
		}
	}
	if got := getAll(t, "user.name"); len(got) != 1 || got[0] != account.Username {
		t.Fatalf("user.name = %q, want [%q]", got, account.Username)
	}
}

func TestSetConfigRepairsMultiValuedName(t *testing.T) {
	useTempGlobalConfig(t)
	for _, v := range []string{"Jane", "Doe"} {
		if err := exec.Command("git", "config", "--global", "--add", "user.name", v).Run(); err != nil {
			t.Fatal(err)
		}
	}
	if err := NewGitConnector().SetConfig(&models.Account{Username: "Jane Doe", Email: "jane@example.com"}); err != nil {
		t.Fatal(err)
	}
	if got := getAll(t, "user.name"); len(got) != 1 || got[0] != "Jane Doe" {
		t.Fatalf("user.name = %q, want [\"Jane Doe\"]", got)
	}
}

func TestSetConfigErrorsReadForHumans(t *testing.T) {
	account := &models.Account{Username: "Jane Doe", Email: "jane@example.com"}

	t.Setenv("GIT_CONFIG_GLOBAL", filepath.Join(t.TempDir(), "missing-dir", "gitconfig"))
	err := NewGitConnector().SetConfig(account)
	if err == nil || !strings.HasPrefix(err.Error(), "couldn't set your Git username: could not lock config file") {
		t.Fatalf("unwritable config error = %v", err)
	}

	t.Setenv("PATH", "")
	err = NewGitConnector().SetConfig(account)
	if err == nil || err.Error() != "couldn't set your Git username: git is not installed or not in PATH" {
		t.Fatalf("missing git error = %v", err)
	}
}

func TestSetConfigWithoutSigningKeyClearsPreviousKey(t *testing.T) {
	useTempGlobalConfig(t)
	c := NewGitConnector()
	if err := c.SetConfig(&models.Account{Username: "work", Email: "work@example.com", SigningKeyID: "ABC123"}); err != nil {
		t.Fatal(err)
	}
	if err := c.SetConfig(&models.Account{Username: "me", Email: "me@example.com"}); err != nil {
		t.Fatal(err)
	}
	if got := c.ReadConfig().SigningKeyID; got != "" {
		t.Fatalf("user.signingkey = %q, want unset", got)
	}
	if got := getAll(t, "commit.gpgsign"); len(got) != 1 || got[0] != "false" {
		t.Fatalf("commit.gpgsign = %q, want [false]", got)
	}
}
