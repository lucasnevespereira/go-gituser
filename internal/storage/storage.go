package storage

import (
	"encoding/json"
	"fmt"
	"github.com/lucasnevespereira/go-gituser/internal/logger"
	"github.com/lucasnevespereira/go-gituser/internal/models"
	"os"
)

const (
	AccountsStorageFile = "accounts.json"
	gituserConfigPath   = "/.config/gituser/"
)

type IAccountJSONStorage interface {
	GetAccounts() (*models.Accounts, error)
	SaveAccounts(accounts *models.Accounts) error
}

type AccountJSONStorage struct {
	file string
}

func NewAccountJSONStorage(file string) IAccountJSONStorage {
	return &AccountJSONStorage{file: file}
}

func (s *AccountJSONStorage) GetAccounts() (*models.Accounts, error) {
	accountsFile, err := s.readAccountsFile()
	if err != nil {
		return nil, err
	}

	data, err := readFileData(accountsFile)
	if err != nil {
		return nil, err
	}

	var accounts models.Accounts
	err = json.Unmarshal(data, &accounts)
	if err != nil {
		return nil, err
	}

	return &accounts, nil
}

func (s *AccountJSONStorage) SaveAccounts(accounts *models.Accounts) error {
	accountsFile, err := s.readAccountsFile()
	if err != nil {
		return fmt.Errorf("storage.WriteAccountsData.GetAccountsDataFile: %w", err)
	}

	file, err := json.MarshalIndent(accounts, "", " ")
	if err != nil {
		logger.PrintErrorWithMessage(err, "json.MarshalIndent")
		return fmt.Errorf("storage.WriteAccountsData.json.MarshalIndent: %w", err)
	}

	err = os.WriteFile(accountsFile, file, 0600)
	if err != nil {
		return fmt.Errorf("storage.WriteAccountsData.writeFile: %w", err)
	}

	return nil
}

func (s *AccountJSONStorage) readAccountsFile() (string, error) {
	dataFile, err := getLocalFile(s.file)
	if err != nil {
		return "", fmt.Errorf("storage.readAccountsFile.getLocalFile: %w", err)
	}

	return dataFile, nil
}

func ensureLocalConfigDir() (string, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("storage.ensureLocalConfigDir.UserHomeDir: %w", err)
	}
	configDir := homeDir + gituserConfigPath
	if err := os.MkdirAll(configDir, 0700); err != nil {
		return "", fmt.Errorf("storage.ensureLocalConfigDir.MkdirAll: %w", err)
	}

	return configDir, nil
}

func getLocalFile(filename string) (string, error) {
	localConfigDir, err := ensureLocalConfigDir()
	if err != nil {
		return "", fmt.Errorf("storage.getLocalFile.ensureLocalConfigDir: %w", err)
	}

	localDataFile := localConfigDir + filename
	_, err = os.Stat(localDataFile)
	if os.IsNotExist(err) {
		if err := os.WriteFile(localDataFile, []byte("{}"), 0600); err != nil {
			return "", fmt.Errorf("storage.getLocalFile.create: %w", err)
		}
	}
	// Versions before 1.9.1 created these readable by other users. Best effort: not worth failing over.
	_ = os.Chmod(localConfigDir, 0700)
	_ = os.Chmod(localDataFile, 0600)
	return localDataFile, nil
}

func readFileData(filename string) ([]byte, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return []byte{}, fmt.Errorf("storage.ReadFileData: %w", err)
	}
	return data, nil
}
