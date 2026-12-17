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
	if err := run("--replace-all", "user.name", account.Username); err != nil {
		return err
	}
	fmt.Println("👤 " + account.Username + " was set as username")

	if err := run("--replace-all", "user.email", account.Email); err != nil {
		return err
	}
	fmt.Println("📧 " + account.Email + " was set as email")

	if account.SigningKeyID == "" {
		// A leftover key from the previous account would make `gituser now` miss this one.
		if err := run("--unset-all", "user.signingkey"); err != nil && exitCode(err) != 5 {
			return err
		}
		return run("--replace-all", "commit.gpgsign", "false")
	}

	if err := run("--replace-all", "user.signingkey", account.SigningKeyID); err != nil {
		return err
	}
	fmt.Println("🔑 " + account.SigningKeyID + " was set as gpg signing key")

	if err := run("--replace-all", "commit.gpgsign", "true"); err != nil {
		return err
	}
	fmt.Println("✅ Commit signing enabled")
	return nil
}

func get(key string) string {
	out, _ := exec.Command("git", "config", "--global", "--get", key).Output()
	return strings.TrimSpace(string(out))
}

func run(args ...string) error {
	out, err := exec.Command("git", append([]string{"config", "--global"}, args...)...).CombinedOutput()
	if err != nil {
		return fmt.Errorf("git config %s: %w: %s", strings.Join(args, " "), err, strings.TrimSpace(string(out)))
	}
	return nil
}

func exitCode(err error) int {
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		return exitErr.ExitCode()
	}
	return -1
}
