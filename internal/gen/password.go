// Package gen provides cryptographically secure password generation.
package gen

import (
	"crypto/rand"
	"fmt"
	"math/big"
)

const (
	lowerChars   = "abcdefghijklmnopqrstuvwxyz"
	upperChars   = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	digitChars   = "0123456789"
	specialChars = "!@#$%^&*()-_=+[]{}|;:,.<>?"
)

// Options controls which character classes appear in the generated password.
type Options struct {
	Length     int
	UseUpper   bool
	UseDigits  bool
	UseSpecial bool
}

// DefaultOptions returns a sensible default: 20 chars, all classes enabled.
func DefaultOptions() Options {
	return Options{Length: 20, UseUpper: true, UseDigits: true, UseSpecial: true}
}

// Generate creates a random password according to the given Options.
// Uses crypto/rand so each character is uniformly distributed.
func Generate(opts Options) (string, error) {
	if opts.Length <= 0 {
		return "", fmt.Errorf("длина пароля должна быть > 0")
	}

	charset := lowerChars
	if opts.UseUpper {
		charset += upperChars
	}
	if opts.UseDigits {
		charset += digitChars
	}
	if opts.UseSpecial {
		charset += specialChars
	}

	n := big.NewInt(int64(len(charset)))
	buf := make([]byte, opts.Length)
	for i := range buf {
		idx, err := rand.Int(rand.Reader, n)
		if err != nil {
			return "", fmt.Errorf("ошибка генератора случайных чисел: %w", err)
		}
		buf[i] = charset[idx.Int64()]
	}

	result := string(buf)

	// Zero the buffer so the raw bytes don't linger in memory
	for i := range buf {
		buf[i] = 0
	}

	return result, nil
}
