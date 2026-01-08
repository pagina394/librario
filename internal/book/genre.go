// SPDX-FileCopyrightText: 2025 The Página 394 Team <hello@pagina394.com>
//
// SPDX-License-Identifier: AGPL-3.0-only

package book

import "strings"

// allowedGenres maps lowercase canonical genre names to their properly
// formatted versions.
//
// This represents the authoritative list of genres based on BISAC standards and
// industry consensus from major retailers and cataloging services.
var allowedGenres = map[string]string{ //nolint:gochecknoglobals // keeping them as globals for maintainability
	// Fiction, Core Genres.
	"science fiction":      "Science Fiction",
	"fantasy":              "Fantasy",
	"mystery":              "Mystery",
	"thriller":             "Thriller",
	"romance":              "Romance",
	"horror":               "Horror",
	"historical fiction":   "Historical Fiction",
	"contemporary fiction": "Contemporary Fiction",
	"literary fiction":     "Literary Fiction",
	"classics":             "Classics",
	"action & adventure":   "Action & Adventure",

	// Fiction, Popular Subgenres.
	"dystopian":         "Dystopian",
	"crime":             "Crime",
	"suspense":          "Suspense",
	"noir":              "Noir",
	"western":           "Western",
	"coming of age":     "Coming of Age",
	"magical realism":   "Magical Realism",
	"satire":            "Satire",
	"humor":             "Humor",
	"war & military":    "War & Military",
	"christian fiction": "Christian Fiction",
	"paranormal":        "Paranormal",
	"urban fantasy":     "Urban Fantasy",
	"space opera":       "Space Opera",
	"steampunk":         "Steampunk",
	"cyberpunk":         "Cyberpunk",
	"epic fantasy":      "Epic Fantasy",
	"gothic":            "Gothic",
	"family saga":       "Family Saga",

	// Mystery/Thriller Subgenres.
	"cozy mystery":           "Cozy Mystery",
	"hard-boiled mystery":    "Hard-Boiled Mystery",
	"police procedural":      "Police Procedural",
	"psychological thriller": "Psychological Thriller",
	"legal thriller":         "Legal Thriller",
	"medical thriller":       "Medical Thriller",
	"spy/espionage":          "Spy/Espionage",

	// Romance Subgenres.
	"contemporary romance": "Contemporary Romance",
	"historical romance":   "Historical Romance",
	"paranormal romance":   "Paranormal Romance",
	"romantic comedy":      "Romantic Comedy",
	"romantic suspense":    "Romantic Suspense",
	"erotic romance":       "Erotic Romance",
	"lgbtq+ romance":       "LGBTQ+ Romance",

	// Young Adult/Children's.
	"young adult":        "Young Adult",
	"middle grade":       "Middle Grade",
	"children's fiction": "Children's Fiction",

	// Nonfiction.
	"biography":               "Biography",
	"autobiography":           "Autobiography",
	"memoir":                  "Memoir",
	"history":                 "History",
	"science":                 "Science",
	"business":                "Business",
	"philosophy":              "Philosophy",
	"psychology":              "Psychology",
	"politics":                "Politics",
	"self-help":               "Self-Help",
	"cooking":                 "Cooking",
	"health & fitness":        "Health & Fitness",
	"travel":                  "Travel",
	"true crime":              "True Crime",
	"art":                     "Art",
	"music":                   "Music",
	"photography":             "Photography",
	"poetry":                  "Poetry",
	"religion & spirituality": "Religion & Spirituality",
	"sports":                  "Sports",
	"nature":                  "Nature",
	"parenting":               "Parenting",
}

// genreSynonyms maps alternative genre names and common variations to their
// canonical equivalents.
var genreSynonyms = map[string]string{ //nolint:gochecknoglobals // see above
	// Science Fiction variations.
	"sci-fi":                  "Science Fiction",
	"scifi":                   "Science Fiction",
	"sf":                      "Science Fiction",
	"science fiction fantasy": "Science Fiction",
	"aliens":                  "Science Fiction",
	"space":                   "Science Fiction",
	"alien contact":           "Science Fiction",
	"interplanetary voyages":  "Science Fiction",

	// Fantasy variations.
	"fantasy fiction": "Fantasy",
	"epic":            "Epic Fantasy",
	"urban":           "Urban Fantasy",
	"supernatural":    "Paranormal",

	// Mystery/Detective variations.
	"detective":           "Mystery",
	"mystery & detective": "Mystery",
	"cozy":                "Cozy Mystery",
	"procedural":          "Police Procedural",
	"hard-boiled":         "Hard-Boiled Mystery",
	"hardboiled":          "Hard-Boiled Mystery",
	"whodunit":            "Mystery",

	// Thriller variations.
	"psychological":   "Psychological Thriller",
	"spy":             "Spy/Espionage",
	"espionage":       "Spy/Espionage",
	"legal":           "Legal Thriller",
	"medical":         "Medical Thriller",
	"techno-thriller": "Thriller",
	"technothiller":   "Thriller",

	// Romance variations.
	"rom-com":         "Romantic Comedy",
	"romcom":          "Romantic Comedy",
	"rom com":         "Romantic Comedy",
	"erotica":         "Erotic Romance",
	"lgbt":            "LGBTQ+ Romance",
	"lgbtq":           "LGBTQ+ Romance",
	"gay romance":     "LGBTQ+ Romance",
	"lesbian romance": "LGBTQ+ Romance",

	// Horror variations.
	"ghost stories": "Horror",
	"occult":        "Horror",

	// Historical variations.
	"historical": "Historical Fiction",

	// Comedy/Humor variations.
	"comedy":           "Humor",
	"funny":            "Humor",
	"humorous":         "Humor",
	"humorous fiction": "Humor",
	"humorous stories": "Humor",

	// Adventure variations.
	"action":    "Action & Adventure",
	"adventure": "Action & Adventure",

	// General Fiction variations.
	"fiction":            "Contemporary Fiction",
	"contemporary":       "Contemporary Fiction",
	"literary":           "Literary Fiction",
	"general fiction":    "Contemporary Fiction",
	"fiction in english": "Contemporary Fiction",
	"american fiction":   "Contemporary Fiction",
	"english fiction":    "Contemporary Fiction",

	// Classic variations.
	"classic":   "Classics",
	"classique": "Classics",

	// YA/Children variations.
	"ya":                  "Young Adult",
	"young adult fiction": "Young Adult",
	"childrens stories":   "Children's Fiction",
	"children":            "Children's Fiction",
	"juvenile fiction":    "Children's Fiction",

	// Nonfiction variations.
	"self help":     "Self-Help",
	"selfhelp":      "Self-Help",
	"religion":      "Religion & Spirituality",
	"spirituality":  "Religion & Spirituality",
	"health":        "Health & Fitness",
	"fitness":       "Health & Fitness",
	"cookbooks":     "Cooking",
	"travel guides": "Travel",
}

// CanonicalGenre returns the canonical name for a genre, handling synonyms. It
// returns the canonical name if the genre is allowed (either as a canonical
// name or synonym), or an empty string otherwise.
//
// The input is normalized to lowercase for matching, but the canonical name is
// returned in proper title case as defined in the BISAC standards.
func CanonicalGenre(genre string) string {
	normalized := strings.ToLower(strings.TrimSpace(genre))
	if normalized == "" {
		return ""
	}

	if canonical, exists := allowedGenres[normalized]; exists {
		return canonical
	}

	if canonical, exists := genreSynonyms[normalized]; exists {
		return canonical
	}

	return ""
}
