package cmd

import "testing"

func TestSSHAuthSucceeded(t *testing.T) {
	cases := map[string]bool{
		"Hi octocat! You've successfully authenticated, but GitHub does not provide shell access.": true,
		"Welcome to GitLab, @octocat!":                   true,
		"git@github.com: Permission denied (publickey).": false,
		"": false,
	}
	for out, want := range cases {
		if got := sshAuthSucceeded(out); got != want {
			t.Errorf("sshAuthSucceeded(%q) = %v, want %v", out, got, want)
		}
	}
}
