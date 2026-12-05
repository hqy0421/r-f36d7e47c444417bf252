package planner

import (
	"context"
	"reflect"
	"testing"

	"choircarry/internal/model"
)

func TestWholeProgramPlansAroundTightChange(t *testing.T) {
	band := model.Range{Low: 55, High: 67}
	program := model.Program{
		Title: "Two-song set",
		Singers: []model.Singer{
			{ID: "a-flex", Name: "Flex", Home: "A", Covers: []string{"T"}, Range: band, SwitchSeconds: 8},
			{ID: "z-alto", Name: "Alto", Home: "A", Range: band},
		},
		Songs: []model.Song{
			{ID: "opening", Title: "Opening", Chairs: []model.Chair{{ID: "inner", Voice: "A", Range: band}}},
			{ID: "response", Title: "Response", GapBefore: 2, Chairs: []model.Chair{{ID: "answer", Voice: "T", Range: band}}},
		},
	}
	plan, err := Solve(context.Background(), program, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if plan.Score.Gaps != 0 || plan.Lineups[0].Placements[0].SingerID != "z-alto" ||
		plan.Lineups[1].Placements[0].SingerID != "a-flex" {
		t.Fatalf("unnecessary gap or bad casting: %+v", plan)
	}
	program.Singers[0], program.Singers[1] = program.Singers[1], program.Singers[0]
	reordered, err := Solve(context.Background(), program, Options{})
	if err != nil || !reflect.DeepEqual(reordered, plan) {
		t.Fatalf("roster reorder changed plan: %+v, %v", reordered, err)
	}

	pin := model.Pin{Seat: model.Seat{SongID: "opening", ChairID: "inner"}, SingerID: "a-flex"}
	pinned, err := Solve(context.Background(), program, Options{Pins: []model.Pin{pin}})
	if err != nil {
		t.Fatal(err)
	}
	if len(pinned.Gaps) != 1 || pinned.Gaps[0].SongID != "response" ||
		pinned.Gaps[0].Reason != "adjacent_transition_conflict" || pinned.Gaps[0].Eligible != 1 {
		t.Fatalf("expected an explained gap after the pin, got %+v", pinned)
	}

	second := model.Pin{Seat: model.Seat{SongID: "response", ChairID: "answer"}, SingerID: "a-flex"}
	if _, err := Solve(context.Background(), program, Options{Pins: []model.Pin{pin, second}}); err == nil {
		t.Fatal("accepted an impossible pinned move")
	}
}

func TestSeparateChairsCannotShareSinger(t *testing.T) {
	band := model.Range{Low: 48, High: 67}
	p := model.Program{
		Title:   "Two inner lines",
		Singers: []model.Singer{{ID: "inner", Name: "Inner", Home: "A", Range: band}},
		Songs: []model.Song{{ID: "duet", Title: "Duet", Chairs: []model.Chair{
			{ID: "a1", Voice: "A", Range: band},
			{ID: "a2", Voice: "A", Range: band},
		}}},
	}
	result, err := Solve(context.Background(), p, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if result.Score.Gaps != 1 || len(result.Gaps) != 1 ||
		result.Gaps[0].Reason != "all_eligible_singers_assigned" {
		t.Fatalf("duplicate use of a singer or missing gap: %+v", result)
	}
}

func themeProgram(withTheme bool) model.Program {
	wide := model.Range{Low: 50, High: 75}
	program := model.Program{
		Title: "Returning melody",
		Singers: []model.Singer{
			{ID: "alt", Name: "Alt", Home: "A", Range: wide},
			{ID: "flex", Name: "Flex", Home: "S", Covers: []string{"A"}, Range: wide},
			{ID: "sop", Name: "Sop", Home: "S", Range: wide},
			{ID: "ten", Name: "Ten", Home: "T", Range: model.Range{Low: 45, High: 65}},
		},
		Songs: []model.Song{
			{ID: "opening", Title: "Opening", Chairs: []model.Chair{
				{ID: "lead", Voice: "S", Range: model.Range{Low: 60, High: 70}}}},
			{ID: "middle", Title: "Middle", GapBefore: 10, Chairs: []model.Chair{
				{ID: "free", Voice: "T", Range: model.Range{Low: 50, High: 60}}}},
			{ID: "finale", Title: "Finale", GapBefore: 10, Chairs: []model.Chair{
				{ID: "lead", Voice: "A", Range: model.Range{Low: 55, High: 68}}}},
		},
	}
	if withTheme {
		program.Themes = []model.Theme{{
			ID: "motif", Title: "Opening motif",
			Seats: []model.Seat{
				{SongID: "opening", ChairID: "lead"},
				{SongID: "finale", ChairID: "lead"},
			},
		}}
	}
	return program
}

func singerAt(t *testing.T, plan model.Plan, song, chair string) string {
	t.Helper()
	lineup, ok := plan.Lineup(song)
	if !ok {
		t.Fatalf("plan is missing song %q", song)
	}
	place, ok := lineup.Placement(chair)
	if !ok {
		t.Fatalf("plan is missing chair %q in song %q", chair, song)
	}
	return place.SingerID
}

func TestThemeReturnSeatsKeepOneVoice(t *testing.T) {
	free, err := Solve(context.Background(), themeProgram(false), Options{})
	if err != nil {
		t.Fatal(err)
	}
	if singerAt(t, free, "opening", "lead") == singerAt(t, free, "finale", "lead") {
		t.Fatalf("test setup no longer splits the melody without a theme: %+v", free)
	}

	plan, err := Solve(context.Background(), themeProgram(true), Options{})
	if err != nil {
		t.Fatal(err)
	}
	if plan.Score.Gaps != 0 {
		t.Fatalf("the melody can be sung by one voice, expected no gaps: %+v", plan)
	}
	if got := singerAt(t, plan, "opening", "lead"); got != "flex" {
		t.Fatalf("opening lead = %q, want the one singer qualified for both return seats", got)
	}
	if got := singerAt(t, plan, "finale", "lead"); got != "flex" {
		t.Fatalf("finale lead = %q, want the same voice as the opening", got)
	}
	if plan.Score.Covers != 1 {
		t.Fatalf("the unified voice covers the finale, expected one cover: %+v", plan.Score)
	}
	if got := singerAt(t, plan, "middle", "free"); got != "ten" {
		t.Fatalf("the unmarked song between the return seats should stay freely cast, got %q", got)
	}

	shuffled := themeProgram(true)
	shuffled.Singers[0], shuffled.Singers[3] = shuffled.Singers[3], shuffled.Singers[0]
	shuffled.Singers[1], shuffled.Singers[2] = shuffled.Singers[2], shuffled.Singers[1]
	reordered, err := Solve(context.Background(), shuffled, Options{})
	if err != nil || !reflect.DeepEqual(reordered, plan) {
		t.Fatalf("roster reorder changed the themed plan: %+v, %v", reordered, err)
	}
}

func TestThemeReturnSeatLeftOpenNamesTheTheme(t *testing.T) {
	program := model.Program{
		Title: "Melody nobody can carry alone",
		Singers: []model.Singer{
			{ID: "sop", Name: "Sop", Home: "S", Range: model.Range{Low: 60, High: 81}},
			{ID: "ten", Name: "Ten", Home: "T", Range: model.Range{Low: 45, High: 70}},
		},
		Songs: []model.Song{
			{ID: "opening", Title: "Opening", Chairs: []model.Chair{
				{ID: "lead", Voice: "S", Range: model.Range{Low: 64, High: 78}}}},
			{ID: "middle", Title: "Middle", GapBefore: 10, Chairs: []model.Chair{
				{ID: "free", Voice: "T", Range: model.Range{Low: 50, High: 60}}}},
			{ID: "finale", Title: "Finale", GapBefore: 10, Chairs: []model.Chair{
				{ID: "lead", Voice: "T", Range: model.Range{Low: 50, High: 66}}}},
		},
		Themes: []model.Theme{{
			ID: "motif", Title: "Opening motif",
			Seats: []model.Seat{
				{SongID: "opening", ChairID: "lead"},
				{SongID: "finale", ChairID: "lead"},
			},
		}},
	}
	plan, err := Solve(context.Background(), program, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if plan.Score.Gaps != 1 || len(plan.Gaps) != 1 {
		t.Fatalf("no singer covers both return seats, expected exactly one gap: %+v", plan)
	}
	gap := plan.Gaps[0]
	if gap.ThemeID != "motif" || gap.SongID != "opening" {
		t.Fatalf("the unsung return seat should name its theme and song: %+v", gap)
	}
	if gap.Eligible != 0 || gap.Reason != "no_eligible_singer" {
		t.Fatalf("the theme's singer cannot take the open seat: %+v", gap)
	}
	if got := singerAt(t, plan, "finale", "lead"); got != "ten" {
		t.Fatalf("the singable return seat should stay filled, got %q", got)
	}
}

func TestThemeRejectsPinsWithTwoVoices(t *testing.T) {
	program := themeProgram(true)
	seats := []model.Pin{
		{Seat: model.Seat{SongID: "opening", ChairID: "lead"}, SingerID: "sop"},
		{Seat: model.Seat{SongID: "finale", ChairID: "lead"}, SingerID: "flex"},
	}
	if _, err := Solve(context.Background(), program, Options{Pins: seats}); err == nil {
		t.Fatal("accepted pins that give one theme two voices")
	}
	unified := []model.Pin{
		{Seat: model.Seat{SongID: "opening", ChairID: "lead"}, SingerID: "flex"},
		{Seat: model.Seat{SongID: "finale", ChairID: "lead"}, SingerID: "flex"},
	}
	plan, err := Solve(context.Background(), program, Options{Pins: unified})
	if err != nil {
		t.Fatal(err)
	}
	if singerAt(t, plan, "opening", "lead") != "flex" || singerAt(t, plan, "finale", "lead") != "flex" {
		t.Fatalf("consistent pins should be honoured: %+v", plan)
	}
}
