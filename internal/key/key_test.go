// SPDX-FileCopyrightText: 2025 The Página 394 Team <hello@pagina394.com>
//
// SPDX-License-Identifier: AGPL-3.0-only

package key_test

import (
	"slices"
	"strings"
	"testing"

	"go.pagina394.com/librario/internal/key"
)

const (
	expectedPrefix      = "librario_"
	expectedTotalLength = 64
	expectedRandomLen   = 55
)

func TestGenerate(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		validate func(t *testing.T, generated string)
	}{
		{
			name: "returns non-empty string",
			validate: func(t *testing.T, generated string) {
				t.Helper()

				if generated == "" {
					t.Error("Generate() returned empty string")
				}
			},
		},
		{
			name: "has correct prefix",
			validate: func(t *testing.T, generated string) {
				t.Helper()

				if !strings.HasPrefix(generated, expectedPrefix) {
					t.Errorf("Generate() = %q, want prefix %q", generated, expectedPrefix)
				}
			},
		},
		{
			name: "has exactly one separator",
			validate: func(t *testing.T, generated string) {
				t.Helper()

				count := strings.Count(generated, "_")
				if count != 1 {
					t.Errorf("Generate() = %q contains %d underscores, want exactly 1", generated, count)
				}
			},
		},
		{
			name: "has correct total length",
			validate: func(t *testing.T, generated string) {
				t.Helper()

				if len(generated) != expectedTotalLength {
					t.Errorf("Generate() = %q has length %d, want %d", generated, len(generated), expectedTotalLength)
				}
			},
		},
		{
			name: "random part has correct length",
			validate: func(t *testing.T, generated string) {
				t.Helper()

				parts := strings.Split(generated, "_")
				if len(parts) != 2 {
					t.Errorf("Generate() = %q should split into 2 parts, got %d", generated, len(parts))

					return
				}

				randomPart := parts[1]
				if len(randomPart) != expectedRandomLen {
					t.Errorf("Generate() random part = %q has length %d, want %d", randomPart, len(randomPart), expectedRandomLen)
				}
			},
		},
		{
			name: "random part uses only allowed characters",
			validate: func(t *testing.T, generated string) {
				t.Helper()

				parts := strings.Split(generated, "_")
				if len(parts) != 2 {
					t.Errorf("Generate() = %q should split into 2 parts, got %d", generated, len(parts))

					return
				}

				randomPart := parts[1]
				for _, char := range randomPart {
					if !isAllowedChar(char) {
						t.Errorf("Generate() random part = %q contains disallowed character %q", randomPart, char)

						return
					}
				}
			},
		},
		{
			name: "random part excludes confusing characters",
			validate: func(t *testing.T, generated string) {
				t.Helper()

				parts := strings.Split(generated, "_")
				if len(parts) != 2 {
					t.Errorf("Generate() = %q should split into 2 parts, got %d", generated, len(parts))

					return
				}

				var (
					randomPart     = parts[1]
					confusingChars = []rune{
						'i',
						'I',
						'l',
						'L',
						'o',
						'O',
					}
				)

				for _, char := range randomPart {
					if slices.Contains(confusingChars, char) {
						t.Errorf("Generate() random part = %q contains confusing character %q", randomPart, char)

						return
					}
				}
			},
		},
		{
			name: "random part contains mixed character types",
			validate: func(t *testing.T, generated string) {
				t.Helper()

				parts := strings.Split(generated, "_")
				if len(parts) != 2 {
					t.Errorf("Generate() = %q should split into 2 parts, got %d", generated, len(parts))

					return
				}

				var (
					randomPart = parts[1]
					hasLower   bool
					hasUpper   bool
					hasDigit   bool
				)

				for _, char := range randomPart {
					switch {
					case char >= 'a' && char <= 'z':
						hasLower = true
					case char >= 'A' && char <= 'Z':
						hasUpper = true
					case char >= '0' && char <= '9':
						hasDigit = true
					}
				}

				if !hasLower || !hasUpper || !hasDigit {
					t.Errorf("Generate() random part = %q missing character types (hasLower=%v, hasUpper=%v, hasDigit=%v)",
						randomPart, hasLower, hasUpper, hasDigit)
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			generated := key.Generate()
			tt.validate(t, generated)
		})
	}
}

func TestGenerateUniqueness(t *testing.T) {
	t.Parallel()

	const iterations = 100

	keys := make(map[string]bool, iterations)

	for i := range iterations {
		generated := key.Generate()
		if keys[generated] {
			t.Fatalf("Generate() produced duplicate key %q after %d iterations", generated, i+1)
		}

		keys[generated] = true
	}

	if len(keys) != iterations {
		t.Fatalf("Generate() produced %d unique keys out of %d iterations", len(keys), iterations)
	}
}

// isAllowedChar returns true if the character is alphanumeric.
func isAllowedChar(char rune) bool {
	return (char >= 'a' && char <= 'z') ||
		(char >= 'A' && char <= 'Z') ||
		(char >= '0' && char <= '9')
}
