// SPDX-FileCopyrightText: 2025 The Página 394 Team <hello@pagina394.com>
//
// SPDX-License-Identifier: AGPL-3.0-only

package book_test

import (
	"strings"
	"testing"

	"go.pagina394.com/librario/internal/book"
	"pgregory.net/rapid"
)

func TestCanonicalGenre(t *testing.T) {
	t.Parallel()

	t.Run("Idempotence", func(t *testing.T) {
		t.Parallel()

		rapid.Check(t, func(t *rapid.T) {
			var (
				input          = rapid.String().Draw(t, "input")
				canonical      = book.CanonicalGenre(input)
				canonicalTwice = book.CanonicalGenre(canonical)
			)

			if canonical != canonicalTwice {
				t.Fatalf("CanonicalGenre is not idempotent: CanonicalGenre(%q) = %q, but CanonicalGenre(CanonicalGenre(%q)) = %q",
					input, canonical, input, canonicalTwice)
			}
		})
	})

	t.Run("CaseInsensitivity", func(t *testing.T) {
		t.Parallel()

		rapid.Check(t, func(t *rapid.T) {
			var (
				input    = rapid.String().Draw(t, "input")
				lower    = book.CanonicalGenre(strings.ToLower(input))
				upper    = book.CanonicalGenre(strings.ToUpper(input))
				original = book.CanonicalGenre(input)
			)

			if lower != upper || lower != original {
				t.Fatalf("CanonicalGenre is not case-insensitive:\n"+
					"  lower(%q) = %q\n"+
					"  upper(%q) = %q\n"+
					"  original(%q) = %q",
					input, lower, input, upper, input, original)
			}
		})
	})

	t.Run("WhitespaceHandling", func(t *testing.T) {
		t.Parallel()

		rapid.Check(t, func(t *rapid.T) {
			var (
				input      = rapid.String().Draw(t, "input")
				trimmed    = book.CanonicalGenre(strings.TrimSpace(input))
				withSpaces = book.CanonicalGenre(" " + input + " ")
				withTabs   = book.CanonicalGenre("\t" + input + "\t")
			)

			if trimmed != withSpaces || trimmed != withTabs {
				t.Fatalf("CanonicalGenre whitespace handling inconsistent:\n"+
					"  trimmed(%q) = %q\n"+
					"  withSpaces(%q) = %q\n"+
					"  withTabs(%q) = %q",
					input, trimmed, " "+input+" ", withSpaces, "\t"+input+"\t", withTabs)
			}
		})
	})

	t.Run("EmptyInput", func(t *testing.T) {
		t.Parallel()

		if result := book.CanonicalGenre(""); result != "" {
			t.Fatalf("CanonicalGenre(\"\") = %q, want \"\"", result)
		}

		if result := book.CanonicalGenre("   "); result != "" {
			t.Fatalf("CanonicalGenre(\"   \") = %q, want \"\"", result)
		}
	})
}

func TestCanonicalGenre_ValidGenres(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		give string
		want string
	}{
		{
			name: "science fiction in lowercase",
			give: "science fiction",
			want: "Science Fiction",
		},
		{
			name: "fantasy in lowercase",
			give: "fantasy",
			want: "Fantasy",
		},
		{
			name: "mystery in lowercase",
			give: "mystery",
			want: "Mystery",
		},
		{
			name: "young adult in lowercase",
			give: "young adult",
			want: "Young Adult",
		},
		{
			name: "biography in lowercase",
			give: "biography",
			want: "Biography",
		},
		{
			name: "genre with ampersand",
			give: "action & adventure",
			want: "Action & Adventure",
		},
		{
			name: "genre with plus sign",
			give: "lgbtq+ romance",
			want: "LGBTQ+ Romance",
		},
		{
			name: "genre with slash",
			give: "spy/espionage",
			want: "Spy/Espionage",
		},
		{
			name: "genre with hyphen",
			give: "hard-boiled mystery",
			want: "Hard-Boiled Mystery",
		},
		{
			name: "nonfiction science",
			give: "science",
			want: "Science",
		},
		{
			name: "self-help with hyphen",
			give: "self-help",
			want: "Self-Help",
		},
		{
			name: "health & fitness",
			give: "health & fitness",
			want: "Health & Fitness",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := book.CanonicalGenre(tt.give)

			if got != tt.want {
				t.Errorf("CanonicalGenre(%q) = %q, want %q", tt.give, got, tt.want)
			}
		})
	}
}

func TestCanonicalGenre_Synonyms(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		give string
		want string
	}{
		{
			name: "sci-fi maps to Science Fiction",
			give: "sci-fi",
			want: "Science Fiction",
		},
		{
			name: "sf abbreviation maps to Science Fiction",
			give: "sf",
			want: "Science Fiction",
		},
		{
			name: "scifi maps to Science Fiction",
			give: "scifi",
			want: "Science Fiction",
		},
		{
			name: "ya abbreviation maps to Young Adult",
			give: "ya",
			want: "Young Adult",
		},
		{
			name: "rom-com maps to Romantic Comedy",
			give: "rom-com",
			want: "Romantic Comedy",
		},
		{
			name: "romcom maps to Romantic Comedy",
			give: "romcom",
			want: "Romantic Comedy",
		},
		{
			name: "detective maps to Mystery",
			give: "detective",
			want: "Mystery",
		},
		{
			name: "whodunit maps to Mystery",
			give: "whodunit",
			want: "Mystery",
		},
		{
			name: "erotica maps to Erotic Romance",
			give: "erotica",
			want: "Erotic Romance",
		},
		{
			name: "self help without hyphen maps to Self-Help",
			give: "self help",
			want: "Self-Help",
		},
		{
			name: "selfhelp maps to Self-Help",
			give: "selfhelp",
			want: "Self-Help",
		},
		{
			name: "historical maps to Historical Fiction",
			give: "historical",
			want: "Historical Fiction",
		},
		{
			name: "fiction maps to Contemporary Fiction",
			give: "fiction",
			want: "Contemporary Fiction",
		},
		{
			name: "comedy maps to Humor",
			give: "comedy",
			want: "Humor",
		},
		{
			name: "adventure maps to Action & Adventure",
			give: "adventure",
			want: "Action & Adventure",
		},
		{
			name: "classic singular maps to Classics",
			give: "classic",
			want: "Classics",
		},
		{
			name: "lgbt maps to LGBTQ+ Romance",
			give: "lgbt",
			want: "LGBTQ+ Romance",
		},
		{
			name: "spy maps to Spy/Espionage",
			give: "spy",
			want: "Spy/Espionage",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := book.CanonicalGenre(tt.give)

			if got != tt.want {
				t.Errorf("CanonicalGenre(%q) = %q, want %q", tt.give, got, tt.want)
			}
		})
	}
}

func TestCanonicalGenre_CaseVariations(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		give string
		want string
	}{
		{
			name: "MYSTERY all uppercase",
			give: "MYSTERY",
			want: "Mystery",
		},
		{
			name: "SCI-FI all uppercase",
			give: "SCI-FI",
			want: "Science Fiction",
		},
		{
			name: "YoUnG AdUlT mixed case",
			give: "YoUnG AdUlT",
			want: "Young Adult",
		},
		{
			name: "Detective title case",
			give: "Detective",
			want: "Mystery",
		},
		{
			name: "FANTASY all uppercase",
			give: "FANTASY",
			want: "Fantasy",
		},
		{
			name: "BiOgRaPhY alternating case",
			give: "BiOgRaPhY",
			want: "Biography",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := book.CanonicalGenre(tt.give)

			if got != tt.want {
				t.Errorf("CanonicalGenre(%q) = %q, want %q", tt.give, got, tt.want)
			}
		})
	}
}

func TestCanonicalGenre_WhitespaceVariations(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		give string
		want string
	}{
		{
			name: "leading spaces with fantasy",
			give: "  fantasy",
			want: "Fantasy",
		},
		{
			name: "trailing spaces with mystery",
			give: "mystery  ",
			want: "Mystery",
		},
		{
			name: "leading and trailing spaces with science fiction",
			give: "  science fiction  ",
			want: "Science Fiction",
		},
		{
			name: "tab characters with thriller",
			give: "\tthriller\t",
			want: "Thriller",
		},
		{
			name: "multiple spaces around young adult",
			give: "   young adult   ",
			want: "Young Adult",
		},
		{
			name: "tabs and spaces with detective",
			give: " \t detective \t ",
			want: "Mystery",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := book.CanonicalGenre(tt.give)

			if got != tt.want {
				t.Errorf("CanonicalGenre(%q) = %q, want %q", tt.give, got, tt.want)
			}
		})
	}
}

func TestCanonicalGenre_InvalidInputs(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		give string
		want string
	}{
		{
			name: "completely unrecognized genre",
			give: "underwater basket weaving",
			want: "",
		},
		{
			name: "partial match prefix",
			give: "fant",
			want: "",
		},
		{
			name: "random gibberish",
			give: "asdfghjkl",
			want: "",
		},
		{
			name: "close but wrong synonym",
			give: "science fic",
			want: "",
		},
		{
			name: "empty string",
			give: "",
			want: "",
		},
		{
			name: "only whitespace",
			give: "   ",
			want: "",
		},
		{
			name: "only tabs",
			give: "\t\t",
			want: "",
		},
		{
			name: "mixed whitespace",
			give: " \t \n ",
			want: "",
		},
		{
			name: "genre with typo",
			give: "mysteree",
			want: "",
		},
		{
			name: "numeric input",
			give: "12345",
			want: "",
		},
		{
			name: "special characters only",
			give: "@#$%",
			want: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := book.CanonicalGenre(tt.give)

			if got != tt.want {
				t.Errorf("CanonicalGenre(%q) = %q, want %q", tt.give, got, tt.want)
			}
		})
	}
}

func TestCanonicalGenre_IdempotentOutput(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		give string
		want string
	}{
		{
			name: "Science Fiction already canonical",
			give: "Science Fiction",
			want: "Science Fiction",
		},
		{
			name: "Young Adult already canonical",
			give: "Young Adult",
			want: "Young Adult",
		},
		{
			name: "Action & Adventure already canonical",
			give: "Action & Adventure",
			want: "Action & Adventure",
		},
		{
			name: "Mystery already canonical",
			give: "Mystery",
			want: "Mystery",
		},
		{
			name: "LGBTQ+ Romance already canonical",
			give: "LGBTQ+ Romance",
			want: "LGBTQ+ Romance",
		},
		{
			name: "Spy/Espionage already canonical",
			give: "Spy/Espionage",
			want: "Spy/Espionage",
		},
		{
			name: "Self-Help already canonical",
			give: "Self-Help",
			want: "Self-Help",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := book.CanonicalGenre(tt.give)

			if got != tt.want {
				t.Errorf("CanonicalGenre(%q) = %q, want %q", tt.give, got, tt.want)
			}
		})
	}
}
