package main

import (
	"bytes"
	"errors"
	"fmt"
	"os"

	"golang.org/x/term"
)

// passwordEnv supplies the password without a prompt, for scripts. Unlike a
// flag value, it does not show up in the process list or the shell history.
const passwordEnv = "FRILLDORA_PASSWORD"

// readPassword takes the password from passwordEnv or asks for it on the
// terminal without echo. With confirm it asks twice, so a typo cannot lock
// the secret away for good.
func readPassword(confirm bool) ([]byte, error) {
	if pass, ok := os.LookupEnv(passwordEnv); ok {
		if pass == "" {
			return nil, fmt.Errorf("%s is set but empty", passwordEnv)
		}
		return []byte(pass), nil
	}

	fd := int(os.Stdin.Fd())
	if !term.IsTerminal(fd) {
		return nil, fmt.Errorf("no terminal to ask for the password: set %s", passwordEnv)
	}
	pass, err := promptPassword(fd, "Password: ")
	if err != nil {
		return nil, err
	}
	if len(pass) == 0 {
		return nil, errors.New("empty password")
	}
	if confirm {
		again, err := promptPassword(fd, "Repeat password: ")
		if err != nil {
			clear(pass)
			return nil, err
		}
		defer clear(again)
		if !bytes.Equal(pass, again) {
			clear(pass)
			return nil, errors.New("passwords do not match")
		}
	}
	return pass, nil
}

func promptPassword(fd int, prompt string) ([]byte, error) {
	// The prompt goes to stderr, so it stays out of redirected output.
	fmt.Fprint(os.Stderr, prompt)
	pass, err := term.ReadPassword(fd)
	fmt.Fprintln(os.Stderr)
	return pass, err
}
