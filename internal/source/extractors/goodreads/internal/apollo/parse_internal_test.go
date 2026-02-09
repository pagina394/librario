// SPDX-FileCopyrightText: 2026 The Página 394 Team <hello@pagina394.com>
//
// SPDX-License-Identifier: AGPL-3.0-only

package apollo

import (
	"encoding/json"
	"errors"
	"testing"
)

func TestParseState_Errors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		give    []byte
		wantErr error
	}{
		{
			name:    "empty HTML",
			give:    []byte(""),
			wantErr: ErrNoState,
		},
		{
			name:    "HTML without script tag",
			give:    []byte("<html><body><h1>Hello</h1></body></html>"),
			wantErr: ErrNoState,
		},
		{
			name:    "script tag with wrong ID",
			give:    []byte(`<html><script id="wrong">{"foo":"bar"}</script></html>`),
			wantErr: ErrNoState,
		},
		{
			name:    "malformed JSON in script",
			give:    []byte(`<html><script id="__NEXT_DATA__">{not valid json}</script></html>`),
			wantErr: ErrParseJSON,
		},
		{
			name:    "valid JSON but missing book",
			give:    []byte(`<html><script id="__NEXT_DATA__">{"props":{"pageProps":{"apolloState":{}}}}</script></html>`),
			wantErr: ErrNoBook,
		},
		{
			name:    "valid JSON with non-matching keys",
			give:    []byte(`<html><script id="__NEXT_DATA__">{"props":{"pageProps":{"apolloState":{"SomeOther:123":{"title":"Test"}}}}}</script></html>`),
			wantErr: ErrNoBook,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			_, err := ParseState(tt.give)

			if !errors.Is(err, tt.wantErr) {
				t.Errorf("ParseState() error = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func TestResolveContributorName(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		state map[string]json.RawMessage
		ref   string
		want  string
	}{
		{
			name: "valid reference",
			state: map[string]json.RawMessage{
				"Contributor:123": json.RawMessage(`{"name":"John Doe"}`),
			},
			ref:  "Contributor:123",
			want: "John Doe",
		},
		{
			name:  "reference not found",
			state: make(map[string]json.RawMessage),
			ref:   "Contributor:999",
			want:  "",
		},
		{
			name: "malformed JSON returns empty",
			state: map[string]json.RawMessage{
				"Contributor:123": json.RawMessage(`{not valid}`),
			},
			ref:  "Contributor:123",
			want: "",
		},
		{
			name: "missing name field returns empty",
			state: map[string]json.RawMessage{
				"Contributor:123": json.RawMessage(`{"other":"field"}`),
			},
			ref:  "Contributor:123",
			want: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := resolveContributorName(tt.state, tt.ref)
			if got != tt.want {
				t.Errorf("resolveContributorName() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestResolveSeriesTitle(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		state map[string]json.RawMessage
		ref   string
		want  string
	}{
		{
			name: "valid reference",
			state: map[string]json.RawMessage{
				"Series:456": json.RawMessage(`{"title":"The Lord of the Rings"}`),
			},
			ref:  "Series:456",
			want: "The Lord of the Rings",
		},
		{
			name:  "reference not found",
			state: make(map[string]json.RawMessage),
			ref:   "Series:999",
			want:  "",
		},
		{
			name: "malformed JSON returns empty",
			state: map[string]json.RawMessage{
				"Series:456": json.RawMessage(`{invalid}`),
			},
			ref:  "Series:456",
			want: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := resolveSeriesTitle(tt.state, tt.ref)
			if got != tt.want {
				t.Errorf("resolveSeriesTitle() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestResolveWorkStats(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		state   map[string]json.RawMessage
		workRaw json.RawMessage
		want    Stats
	}{
		{
			name: "valid work reference",
			state: map[string]json.RawMessage{
				"Work:789": json.RawMessage(`{"stats":{"averageRating":4.5,"ratingsCount":1000,"textReviewsCount":50}}`),
			},
			workRaw: json.RawMessage(`{"__ref":"Work:789"}`),
			want: Stats{
				AverageRating:    4.5,
				RatingsCount:     1000,
				TextReviewsCount: 50,
			},
		},
		{
			name:    "empty work raw",
			state:   make(map[string]json.RawMessage),
			workRaw: json.RawMessage(``),
			want:    Stats{},
		},
		{
			name:    "nil work raw",
			state:   make(map[string]json.RawMessage),
			workRaw: nil,
			want:    Stats{},
		},
		{
			name:    "reference not found",
			state:   make(map[string]json.RawMessage),
			workRaw: json.RawMessage(`{"__ref":"Work:999"}`),
			want:    Stats{},
		},
		{
			name:    "malformed reference JSON",
			state:   make(map[string]json.RawMessage),
			workRaw: json.RawMessage(`{invalid}`),
			want:    Stats{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := resolveWorkStats(tt.state, tt.workRaw)
			if got != tt.want {
				t.Errorf("resolveWorkStats() = %+v, want %+v", got, tt.want)
			}
		})
	}
}
