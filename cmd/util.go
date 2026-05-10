package cmd

import (
	"fmt"
	"syscall"

	"golang.org/x/term"
)

// readSecureInput prints prompt and reads a password without echoing characters.
// The caller is responsible for zeroing the returned slice after use.
func readSecureInput(prompt string) ([]byte, error) {
	fmt.Print(prompt)
	pass, err := term.ReadPassword(int(syscall.Stdin))
	fmt.Println()
	if err != nil {
		return nil, fmt.Errorf("ошибка ввода пароля: %w", err)
	}
	return pass, nil
}

// zeroBytes overwrites a sensitive byte slice with zeros.
func zeroBytes(b []byte) {
	for i := range b {
		b[i] = 0
	}
}
