package cmd

import (
	"errors"
	"os"

	"github.com/lucasnevespereira/go-gituser/internal/connectors/git"
	"github.com/lucasnevespereira/go-gituser/internal/connectors/ssh"
	"github.com/lucasnevespereira/go-gituser/internal/logger"
	"github.com/lucasnevespereira/go-gituser/internal/models"
	"github.com/lucasnevespereira/go-gituser/internal/services"
	"github.com/lucasnevespereira/go-gituser/internal/storage"
	"github.com/spf13/cobra"
)

func newSwitchCmd(mode string) *cobra.Command {
	return &cobra.Command{
		Use:   mode,
		Short: "Switch to the " + mode + " account",
		Long:  "Switch from your current account to the " + mode + " account",
		Run: func(cmd *cobra.Command, args []string) {
			accountStorage := storage.NewAccountJSONStorage(storage.AccountsStorageFile)
			accountService := services.NewAccountService(accountStorage, git.NewGitConnector(), ssh.NewSSHConnector())
			if err := accountService.Switch(mode); err != nil {
				if errors.Is(err, models.ErrNoAccountFound) {
					logger.PrintWarningReadingAccount(mode)
				} else {
					logger.PrintError(err)
				}
				os.Exit(1)
			}
		},
	}
}

func registerCustomModes(accounts *models.Accounts) {
	for mode, account := range accounts.Custom {
		if account.Username == "" || models.ValidateCustomMode(mode) != nil {
			continue
		}
		reserved := false
		for _, command := range rootCmd.Commands() {
			if command.Name() == mode {
				reserved = true
				break
			}
		}
		if reserved {
			continue
		}

		command := newSwitchCmd(mode)
		command.Args = cobra.NoArgs
		rootCmd.AddCommand(command)
	}
}

func init() {
	rootCmd.AddCommand(
		newSwitchCmd(models.WorkMode),
		newSwitchCmd(models.PersonalMode),
		newSwitchCmd(models.SchoolMode),
	)
}
