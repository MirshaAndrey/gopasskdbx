package gen_test

import (
	"strings"
	"testing"
	"unicode"

	"gopasskdbx/internal/gen"
)

func TestGenerate_CorrectLength(t *testing.T) {
	for _, length := range []int{1, 8, 20, 64, 128} {
		opts := gen.Options{Length: length, UseUpper: true, UseDigits: true, UseSpecial: true}
		pass, err := gen.Generate(opts)
		if err != nil {
			t.Fatalf("length=%d: %v", length, err)
		}
		if len(pass) != length {
			t.Errorf("length=%d: got len %d", length, len(pass))
		}
	}
}

func TestGenerate_ZeroLengthError(t *testing.T) {
	opts := gen.Options{Length: 0}
	_, err := gen.Generate(opts)
	if err == nil {
		t.Fatal("expected error for length=0")
	}
}

func TestGenerate_NoUppercase(t *testing.T) {
	opts := gen.Options{Length: 200, UseUpper: false, UseDigits: true, UseSpecial: false}
	for i := 0; i < 10; i++ {
		pass, _ := gen.Generate(opts)
		if strings.ToLower(pass) != pass {
			t.Error("found uppercase char when UseUpper=false")
		}
	}
}

func TestGenerate_NoDigits(t *testing.T) {
	opts := gen.Options{Length: 200, UseUpper: false, UseDigits: false, UseSpecial: false}
	for i := 0; i < 10; i++ {
		pass, _ := gen.Generate(opts)
		for _, c := range pass {
			if unicode.IsDigit(c) {
				t.Errorf("found digit %q when UseDigits=false", c)
			}
		}
	}
}

func TestGenerate_NoSpecial(t *testing.T) {
	opts := gen.Options{Length: 200, UseUpper: true, UseDigits: true, UseSpecial: false}
	for i := 0; i < 10; i++ {
		pass, _ := gen.Generate(opts)
		for _, c := range pass {
			if !unicode.IsLetter(c) && !unicode.IsDigit(c) {
				t.Errorf("found special char %q when UseSpecial=false", c)
			}
		}
	}
}

func TestGenerate_ContainsUppercase(t *testing.T) {
	opts := gen.Options{Length: 200, UseUpper: true, UseDigits: false, UseSpecial: false}
	pass, _ := gen.Generate(opts)
	hasUpper := false
	for _, c := range pass {
		if unicode.IsUpper(c) {
			hasUpper = true
			break
		}
	}
	if !hasUpper {
		t.Error("expected at least one uppercase char in 200-char password")
	}
}

func TestGenerate_Uniqueness(t *testing.T) {
	opts := gen.Options{Length: 20, UseUpper: true, UseDigits: true, UseSpecial: true}
	seen := make(map[string]bool)
	for i := 0; i < 100; i++ {
		pass, err := gen.Generate(opts)
		if err != nil {
			t.Fatalf("Generate: %v", err)
		}
		if seen[pass] {
			t.Errorf("duplicate password generated: %q", pass)
		}
		seen[pass] = true
	}
}

func TestGenerate_OnlyLower(t *testing.T) {
	opts := gen.Options{Length: 50, UseUpper: false, UseDigits: false, UseSpecial: false}
	pass, err := gen.Generate(opts)
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	for _, c := range pass {
		if !unicode.IsLower(c) {
			t.Errorf("unexpected char %q in lowercase-only password", c)
		}
	}
}
