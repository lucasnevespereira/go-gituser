package services

import (
	"fmt"
	"github.com/lucasnevespereira/go-gituser/internal/connectors/git"
	"github.com/lucasnevespereira/go-gituser/internal/connectors/ssh"
	"github.com/lucasnevespereira/go-gituser/internal/logger"
	"github.com/lucasnevespereira/go-gituser/internal/models"
	"github.com/lucasnevespereira/go-gituser/internal/storage"
	"path/filepath"
)

type IAccountService interface {
	Switch(mode string) error
	GetSavedAccounts() (*models.Accounts, error)
	GetCurrentGitAccount() *models.Account
	CheckSavedAccount(account *models.Account) (bool, error)
	SaveAccounts(accounts *models.Accounts) error
	SwitchSSHKey(account *models.Account) error
}

type AccountService struct {
	storage storage.IAccountJSONStorage
	git     git.IConnector
	ssh     ssh.ISSHConnector
}

func NewAccountService(accountStorage storage.IAccountJSONStorage, gitConnector git.IConnector, sshConnector ssh.ISSHConnector) IAccountService {
	return &AccountService{storage: accountStorage, git: gitConnector, ssh: sshConnector}
}

func (s *AccountService) Switch(mode string) error {
	savedAccounts, err := s.GetSavedAccounts()
	if err != nil {
		return models.ErrNoAccountFound
	}
	targetAccount, ok := savedAccounts.Get(mode)
	if !ok {
		return models.ErrNoAccountFound
	}

	if err := s.git.SetConfig(&targetAccount); err != nil {
		return err
	}

	// Don't fail the switch over the SSH agent: Git config is already set.
	s.unloadOtherAccountKeys(savedAccounts, targetAccount.SSHKeyPath)
	if err := s.SwitchSSHKey(&targetAccount); err != nil {
		fmt.Printf("⚠️  Warning: %v\n", err)
	}

	logger.PrintSwitched(mode)
	return nil
}

func (s *AccountService) GetSavedAccounts() (*models.Accounts, error) {
	savedAccounts, err := s.storage.GetAccounts()
	if err != nil {
		return nil, err
	}

	return savedAccounts, nil
}

func (s *AccountService) GetCurrentGitAccount() *models.Account {
	currGitAccount := s.git.ReadConfig()

	savedAccounts, err := s.GetSavedAccounts()
	if err == nil {
		savedAccounts.ForEachConfigured(func(_ string, saved models.Account) bool {
			if saved.Username == currGitAccount.Username &&
				saved.Email == currGitAccount.Email &&
				saved.SSHKeyPath != "" &&
				s.ssh.IsKeyLoaded(saved.SSHKeyPath+".pub") {
				currGitAccount.SSHKeyPath = saved.SSHKeyPath
				return false
			}
			return true
		})
	}

	return currGitAccount
}

func (s *AccountService) CheckSavedAccount(account *models.Account) (bool, error) {
	savedAccounts, err := s.GetSavedAccounts()
	if err != nil {
		fmt.Println("Error getting saved accounts:", err)
		return false, err
	}

	found := false
	savedAccounts.ForEachConfigured(func(_ string, saved models.Account) bool {
		if saved.Username == account.Username && saved.Email == account.Email {
			found = true
			return false
		}
		return true
	})
	return found, nil
}

func (s *AccountService) SaveAccounts(accounts *models.Accounts) error {
	err := s.storage.SaveAccounts(accounts)
	if err != nil {
		return err
	}

	return nil
}

func (s *AccountService) SwitchSSHKey(account *models.Account) error {
	if account.SSHKeyPath == "" {
		fmt.Println("ℹ️ No SSH key configured for this account")
		return nil
	}

	// Adding a loaded key again would ask for its passphrase for nothing.
	if s.ssh.IsKeyLoaded(account.SSHKeyPath + ".pub") {
		fmt.Printf("🔑 SSH key %s already in agent\n", filepath.Base(account.SSHKeyPath))
		return nil
	}
	return s.ssh.AddKeyToAgent(account.SSHKeyPath)
}

// unloadOtherAccountKeys removes the SSH keys of other saved accounts so Git
// hosts see only the target account's key. Keys gituser doesn't know about stay loaded.
func (s *AccountService) unloadOtherAccountKeys(accounts *models.Accounts, keep string) {
	accounts.ForEachConfigured(func(_ string, account models.Account) bool {
		path := account.SSHKeyPath
		if path == "" || path == keep || !s.ssh.IsKeyLoaded(path+".pub") {
			return true
		}
		if err := s.ssh.RemoveKeyFromAgent(path); err != nil {
			fmt.Printf("⚠️  Warning: %v\n", err)
		}
		return true
	})
}
