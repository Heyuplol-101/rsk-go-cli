package utils

import (
	"fmt"
	"strings"
	"syscall"

	"golang.org/x/term"
)

// ReadPassword securely reads a password from stdin.
func ReadPassword(prompt string) (string, error) {
	fmt.Print(prompt)
	bytePassword, err := term.ReadPassword(int(syscall.Stdin))
	fmt.Println()
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(bytePassword)), nil
}
