package models

import "errors"

var (
	ErrNoAccountFound = errors.New("no account found")
	ErrSetupCancelled = errors.New("setup cancelled")
	ErrSetupAccounts  = errors.New("could not setup accounts")
)
