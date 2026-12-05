package model

import (
	"strings"
	"testing"
)

func themeFixture() Program {
	band := Range{Low: 50, High: 70}
	songs := make([]Song, 0, 4)
	for _, id := range []string{"one", "two", "three", "four"} {
		songs = append(songs, Song{ID: id, Title: "Song " + id, Chairs: []Chair{
			{ID: "lead", Voice: "S", Range: band},
			{ID: "echo", Voice: "A", Range: band},
		}})
	}
	return Program{
		Title:   "Theme validation",
		Singers: []Singer{{ID: "sop", Name: "Sop", Home: "S", Range: band}},
		Songs:   songs,
	}
}

func seats(pairs ...[2]string) []Seat {
	result := make([]Seat, 0, len(pairs))
	for _, pair := range pairs {
		result = append(result, Seat{SongID: pair[0], ChairID: pair[1]})
	}
	return result
}

func TestThemeValidation(t *testing.T) {
	valid := Theme{ID: "motif", Title: "Motif", Seats: seats([2]string{"one", "lead"}, [2]string{"four", "lead"})}
	cases := []struct {
		name  string
		theme Theme
		want  string
	}{
		{"valid two seats", valid, ""},
		{"valid three seats", Theme{ID: "motif", Title: "Motif", Seats: seats(
			[2]string{"one", "lead"}, [2]string{"two", "echo"}, [2]string{"four", "lead"})}, ""},
		{"single seat", Theme{ID: "motif", Title: "Motif", Seats: seats([2]string{"one", "lead"})}, "two or three"},
		{"four seats", Theme{ID: "motif", Title: "Motif", Seats: seats(
			[2]string{"one", "lead"}, [2]string{"two", "lead"}, [2]string{"three", "lead"}, [2]string{"four", "lead"})}, "two or three"},
		{"same song twice", Theme{ID: "motif", Title: "Motif", Seats: seats(
			[2]string{"one", "lead"}, [2]string{"one", "echo"})}, "different songs"},
		{"repeated seat", Theme{ID: "motif", Title: "Motif", Seats: seats(
			[2]string{"one", "lead"}, [2]string{"two", "echo"}, [2]string{"one", "lead"})}, "repeats"},
		{"unknown chair", Theme{ID: "motif", Title: "Motif", Seats: seats(
			[2]string{"one", "lead"}, [2]string{"four", "missing"})}, "unknown chair"},
		{"unknown song", Theme{ID: "motif", Title: "Motif", Seats: seats(
			[2]string{"one", "lead"}, [2]string{"missing", "lead"})}, "unknown chair"},
		{"blank title", Theme{ID: "motif", Seats: seats(
			[2]string{"one", "lead"}, [2]string{"four", "lead"})}, "invalid or repeated theme"},
		{"bad identifier", Theme{ID: "not an id", Title: "Motif", Seats: seats(
			[2]string{"one", "lead"}, [2]string{"four", "lead"})}, "invalid or repeated theme"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			program := themeFixture()
			program.Themes = []Theme{tc.theme}
			err := program.Validate()
			if tc.want == "" {
				if err != nil {
					t.Fatalf("expected a valid program, got %v", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("expected an error containing %q, got %v", tc.want, err)
			}
		})
	}
}

func TestThemesCannotShareAChairOrIdentifier(t *testing.T) {
	program := themeFixture()
	first := Theme{ID: "motif", Title: "Motif", Seats: seats([2]string{"one", "lead"}, [2]string{"four", "lead"})}
	overlap := Theme{ID: "chorale", Title: "Chorale", Seats: seats([2]string{"two", "lead"}, [2]string{"four", "lead"})}
	program.Themes = []Theme{first, overlap}
	if err := program.Validate(); err == nil || !strings.Contains(err.Error(), "marked by both") {
		t.Fatalf("a chair should belong to one theme, got %v", err)
	}
	program.Themes = []Theme{first, {ID: "motif", Title: "Again", Seats: seats([2]string{"two", "lead"}, [2]string{"three", "lead"})}}
	if err := program.Validate(); err == nil || !strings.Contains(err.Error(), "invalid or repeated theme") {
		t.Fatalf("theme identifiers should be unique, got %v", err)
	}
}

func TestProgramAllowsAtMostEightThemes(t *testing.T) {
	program := themeFixture()
	pairs := [][][2]string{
		{{"one", "lead"}, {"two", "lead"}},
		{{"one", "echo"}, {"two", "echo"}},
		{{"three", "lead"}, {"four", "lead"}},
		{{"three", "echo"}, {"four", "echo"}},
	}
	for i, pair := range pairs {
		program.Themes = append(program.Themes, Theme{
			ID: "theme-" + string(rune('a'+i)), Title: "Theme",
			Seats: seats(pair[0], pair[1]),
		})
	}
	if err := program.Validate(); err != nil {
		t.Fatalf("four disjoint themes should be valid, got %v", err)
	}
	nine := themeFixture()
	for i := 0; i < 9; i++ {
		nine.Themes = append(nine.Themes, Theme{ID: "theme-" + string(rune('a'+i)), Title: "Theme",
			Seats: seats([2]string{"one", "lead"}, [2]string{"four", "lead"})})
	}
	if err := nine.Validate(); err == nil || !strings.Contains(err.Error(), "at most 8 themes") {
		t.Fatalf("expected the theme limit to be enforced, got %v", err)
	}
}
