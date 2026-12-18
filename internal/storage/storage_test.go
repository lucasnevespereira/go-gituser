package storage

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/lucasnevespereira/go-gituser/internal/models"
)

func TestLegacyAccountsFileKeepsCustomModesOnSave(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	configDir := filepath.Join(home, ".config", "gituser")
	if err := os.MkdirAll(configDir, 0700); err != nil {
		t.Fatal(err)
	}
	legacy := []byte(`{"personal":{"username":"alice","email":"alice@example.com"},"work":{"username":"bob","email":"bob@example.com"},"school":{}}`)
	if err := os.WriteFile(filepath.Join(configDir, AccountsStorageFile), legacy, 0600); err != nil {
		t.Fatal(err)
	}
	storage := NewAccountJSONStorage(AccountsStorageFile)
	accounts, err := storage.GetAccounts()
	if err != nil {
		t.Fatal(err)
	}
	accounts.Set("freelance", models.Account{Username: "carol", Email: "carol@example.com"})
	if err := storage.SaveAccounts(accounts); err != nil {
		t.Fatal(err)
	}
	got, err := storage.GetAccounts()
	if err != nil {
		t.Fatal(err)
	}
	if got.Personal.Username != "alice" || got.Work.Username != "bob" {
		t.Fatalf("built-in accounts were lost: %+v", got)
	}
	if account, ok := got.Get("freelance"); !ok || account.Username != "carol" {
		t.Fatalf("custom account was lost: %+v", got.Custom)
	}
	account, err := storage.GetAccountByUsername("carol")
	if err != nil || account.Email != "carol@example.com" {
		t.Fatalf("lookup by custom username = %+v, %v", account, err)
	}
}

func TestGetAccountByUsernameKeepsBuiltInPriority(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	storage := NewAccountJSONStorage(AccountsStorageFile)
	accounts := &models.Accounts{
		Work:   models.Account{Username: "shared", Email: "work@example.com"},
		School: models.Account{Username: "shared", Email: "school@example.com"},
	}
	accounts.Set("freelance", models.Account{Username: "shared", Email: "freelance@example.com"})
	if err := storage.SaveAccounts(accounts); err != nil {
		t.Fatal(err)
	}
	account, err := storage.GetAccountByUsername("shared")
	if err != nil {
		t.Fatal(err)
	}
	if account.Email != "work@example.com" {
		t.Fatalf("lookup returned %q, want work account", account.Email)
	}
}

func TestAccountsFileIsPrivate(t *testing.T) {
	assertModes := func(t *testing.T, home string) {
		t.Helper()
		configDir := filepath.Join(home, ".config", "gituser")
		for path, want := range map[string]os.FileMode{
			configDir: 0700,
			filepath.Join(configDir, AccountsStorageFile): 0600,
		} {
			info, err := os.Stat(path)
			if err != nil {
				t.Fatal(err)
			}
			if got := info.Mode().Perm(); got != want {
				t.Errorf("%s mode = %o, want %o", path, got, want)
			}
		}
	}

	t.Run("new install", func(t *testing.T) {
		home := t.TempDir()
		t.Setenv("HOME", home)
		if err := NewAccountJSONStorage(AccountsStorageFile).SaveAccounts(&models.Accounts{}); err != nil {
			t.Fatal(err)
		}
		assertModes(t, home)
	})

	t.Run("existing install is tightened", func(t *testing.T) {
		home := t.TempDir()
		t.Setenv("HOME", home)
		configDir := filepath.Join(home, ".config", "gituser")
		if err := os.MkdirAll(configDir, 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(configDir, AccountsStorageFile), []byte("{}"), 0644); err != nil {
			t.Fatal(err)
		}
		if _, err := NewAccountJSONStorage(AccountsStorageFile).GetAccounts(); err != nil {
			t.Fatal(err)
		}
		assertModes(t, home)
	})
}
