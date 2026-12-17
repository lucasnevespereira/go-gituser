package models

import "errors"

var (
	ErrNoAccountFound = errors.New("no account found")
	ErrExecutingMode  = errors.New("could not execute this mode")
	ErrSetupCancelled = errors.New("setup cancelled")
	ErrSetupAccounts  = errors.New("could not setup accounts")
)
