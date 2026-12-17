package git

import (
	"errors"
	"fmt"
	"os/exec"
	"strings"

	"github.com/lucasnevespereira/go-gituser/internal/models"
)

type IConnector interface {
	ReadConfig() *models.Account
	SetConfig(account *models.Account) error
}

type Connector struct{}

func NewGitConnector() IConnector {
	return &Connector{}
}

// ReadConfig returns the global Git identity. Unset keys come back empty.
func (c *Connector) ReadConfig() *models.Account {
	return &models.Account{
		Username:     get("user.name"),
		Email:        get("user.email"),
		SigningKeyID: get("user.signingkey"),
	}
}

func (c *Connector) SetConfig(account *models.Account) error {
	// --replace-all also repairs keys that older versions left with several values.
	if err := run("set your Git username", "--replace-all", "user.name", account.Username); err != nil {
		return err
	}
	fmt.Println("👤 " + account.Username + " was set as username")

	if err := run("set your Git email", "--replace-all", "user.email", account.Email); err != nil {
		return err
	}
	fmt.Println("📧 " + account.Email + " was set as email")

	if account.SigningKeyID == "" {
		return disableSigning()
	}

	if err := run("set your GPG signing key", "--replace-all", "user.signingkey", account.SigningKeyID); err != nil {
		return err
	}
	fmt.Println("🔑 " + account.SigningKeyID + " was set as gpg signing key")

	if err := run("enable commit signing", "--replace-all", "commit.gpgsign", "true"); err != nil {
		return err
	}
	fmt.Println("🔏 Commit signing enabled")
	return nil
}

func disableSigning() error {
	wasSigning := get("commit.gpgsign") == "true"

	// A leftover key from the previous account would make `gituser now` miss this one.
	if get("user.signingkey") != "" {
		if err := run("remove the previous GPG signing key", "--unset-all", "user.signingkey"); err != nil {
			return err
		}
	}
	if err := run("disable commit signing", "--replace-all", "commit.gpgsign", "false"); err != nil {
		return err
	}
	if wasSigning {
		fmt.Println("🔓 Commit signing disabled")
	}
	return nil
}

func get(key string) string {
	out, _ := exec.Command("git", "config", "--global", "--get", key).Output()
	return strings.TrimSpace(string(out))
}

// run returns an error that says what failed in plain words, followed by
// git's own reason without its "error:" prefix.
func run(what string, args ...string) error {
	out, err := exec.Command("git", append([]string{"config", "--global"}, args...)...).CombinedOutput()
	if err == nil {
		return nil
	}
	if errors.Is(err, exec.ErrNotFound) {
		return fmt.Errorf("couldn't %s: git is not installed or not in PATH", what)
	}
	reason := err.Error()
	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	if last := lines[len(lines)-1]; last != "" {
		reason = strings.TrimPrefix(strings.TrimPrefix(last, "error: "), "fatal: ")
	}
	return fmt.Errorf("couldn't %s: %s", what, reason)
}
