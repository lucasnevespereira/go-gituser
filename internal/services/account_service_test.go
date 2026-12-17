package services

import (
	"errors"
	"testing"

	"github.com/lucasnevespereira/go-gituser/internal/models"
)

type testStorage struct{ accounts *models.Accounts }

func (s *testStorage) GetAccounts() (*models.Accounts, error) { return s.accounts, nil }
func (s *testStorage) GetAccountByUsername(username string) (*models.Account, error) {
	return nil, errors.New("not found")
}
func (s *testStorage) SaveAccounts(accounts *models.Accounts) error {
	s.accounts = accounts
	return nil
}

type testGit struct {
	configured *models.Account
	current    models.Account
	err        error
}

func (g *testGit) ReadConfig() *models.Account {
	copy := g.current
	return &copy
}
func (g *testGit) SetConfig(account *models.Account) error {
	if g.err != nil {
		return g.err
	}
	copy := *account
	g.configured = &copy
	return nil
}

type testSSH struct {
	cleared int
	added   string
	removed []string
	loaded  map[string]bool // keyed by .pub path, like IsKeyLoaded
}

func (s *testSSH) AddKeyToAgent(path string) error { s.added = path; return nil }
func (s *testSSH) RemoveKeyFromAgent(path string) error {
	s.removed = append(s.removed, path)
	delete(s.loaded, path+".pub")
	return nil
}
func (s *testSSH) ListKeysInAgent() ([]string, error)         { return nil, nil }
func (s *testSSH) ClearAgent() error                          { s.cleared++; return nil }
func (s *testSSH) IsKeyLoaded(path string) bool               { return s.loaded[path] }
func (s *testSSH) ValidateKeyPath(string) error               { return nil }
func (s *testSSH) GetDefaultKeyPath() string                  { return "" }
func (s *testSSH) StartSSHAgent() error                       { return nil }
func (s *testSSH) GetPublicKeyContent(string) (string, error) { return "", nil }

func TestSwitchCustomMode(t *testing.T) {
	accounts := &models.Accounts{Work: models.Account{Username: "worker", Email: "work@example.com"}}
	accounts.Set("freelance", models.Account{Username: "freelancer", Email: "freelance@example.com", SSHKeyPath: "/tmp/freelance-key"})
	git := &testGit{}
	ssh := &testSSH{}
	service := NewAccountService(&testStorage{accounts}, git, ssh)

	if err := service.Switch("missing"); !errors.Is(err, models.ErrNoAccountFound) {
		t.Fatalf("missing mode error = %v", err)
	}
	if git.configured != nil || ssh.added != "" {
		t.Fatal("missing mode changed Git config or SSH agent")
	}
	if err := service.Switch("freelance"); err != nil {
		t.Fatal(err)
	}
	if git.configured == nil || git.configured.Username != "freelancer" || ssh.added != "/tmp/freelance-key" {
		t.Fatalf("switch did not use custom account: Git=%+v SSH=%+v", git.configured, ssh)
	}
	if saved, err := service.CheckSavedAccount(&models.Account{Username: "freelancer", Email: "freelance@example.com"}); err != nil || !saved {
		t.Fatalf("custom account not recognized as saved: saved=%v err=%v", saved, err)
	}
}

func TestSwitchStopsWhenGitConfigFails(t *testing.T) {
	accounts := &models.Accounts{Work: models.Account{Username: "worker", Email: "work@example.com", SSHKeyPath: "/tmp/work-key"}}
	gitErr := errors.New("git config failed")
	ssh := &testSSH{}
	service := NewAccountService(&testStorage{accounts}, &testGit{err: gitErr}, ssh)

	if err := service.Switch(models.WorkMode); !errors.Is(err, gitErr) {
		t.Fatalf("Switch error = %v, want %v", err, gitErr)
	}
	if ssh.cleared != 0 || ssh.added != "" {
		t.Fatalf("SSH agent changed after Git failure: %+v", ssh)
	}
}

func TestSwitchOnlyTouchesSavedAccountKeys(t *testing.T) {
	accounts := &models.Accounts{
		Work:     models.Account{Username: "me", Email: "work@example.com", SSHKeyPath: "/k/work"},
		Personal: models.Account{Username: "me", Email: "me@example.com", SSHKeyPath: "/k/personal"},
	}
	ssh := &testSSH{loaded: map[string]bool{"/k/work.pub": true, "/k/mine.pub": true}}
	service := NewAccountService(&testStorage{accounts}, &testGit{}, ssh)

	if err := service.Switch(models.PersonalMode); err != nil {
		t.Fatal(err)
	}
	if ssh.cleared != 0 || len(ssh.removed) != 1 || ssh.removed[0] != "/k/work" || ssh.added != "/k/personal" {
		t.Fatalf("switch to personal: %+v", ssh)
	}
	if !ssh.loaded["/k/mine.pub"] {
		t.Fatal("switch removed a key gituser doesn't manage")
	}

	// Already loaded: don't add it again, that would re-prompt for the passphrase.
	ssh.added = ""
	ssh.loaded["/k/personal.pub"] = true
	if err := service.Switch(models.PersonalMode); err != nil {
		t.Fatal(err)
	}
	if ssh.added != "" {
		t.Fatalf("re-added loaded key %q", ssh.added)
	}
}

func TestCurrentGitAccountUsesMatchingIdentityAndLoadedSSHKey(t *testing.T) {
	accounts := &models.Accounts{Work: models.Account{
		Username: "shared", Email: "work@example.com", SSHKeyPath: "/tmp/work-key",
	}}
	accounts.Set("freelance", models.Account{
		Username: "shared", Email: "freelance@example.com", SSHKeyPath: "/tmp/freelance-key",
	})
	git := &testGit{current: models.Account{Username: "shared", Email: "freelance@example.com"}}
	ssh := &testSSH{loaded: map[string]bool{"/tmp/freelance-key.pub": true}}
	service := NewAccountService(&testStorage{accounts}, git, ssh)

	current := service.GetCurrentGitAccount()
	if current.SSHKeyPath != "/tmp/freelance-key" {
		t.Fatalf("current SSH key = %q, want freelance key", current.SSHKeyPath)
	}
}
