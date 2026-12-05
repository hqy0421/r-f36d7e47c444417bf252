package recovery

import (
	"context"
	"testing"

	"choircarry/internal/model"
	"choircarry/internal/planner"
)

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

func TestWithdrawalMovesThemeSeatsToOneReplacement(t *testing.T) {
	wide := model.Range{Low: 50, High: 75}
	program := model.Program{
		Title: "Returning melody",
		Singers: []model.Singer{
			{ID: "aria", Name: "Aria", Home: "S", Range: wide, SwitchSeconds: 5},
			{ID: "beth", Name: "Beth", Home: "S", Range: wide, SwitchSeconds: 5},
			{ID: "ten", Name: "Ten", Home: "T", Range: model.Range{Low: 45, High: 65}},
		},
		Songs: []model.Song{
			{ID: "opening", Title: "Opening", Chairs: []model.Chair{
				{ID: "lead", Voice: "S", Range: model.Range{Low: 60, High: 70}}}},
			{ID: "middle", Title: "Middle", GapBefore: 10, Chairs: []model.Chair{
				{ID: "free", Voice: "T", Range: model.Range{Low: 50, High: 60}}}},
			{ID: "finale", Title: "Finale", GapBefore: 10, Chairs: []model.Chair{
				{ID: "lead", Voice: "S", Range: model.Range{Low: 60, High: 70}}}},
		},
		Themes: []model.Theme{{
			ID: "motif", Title: "Opening motif",
			Seats: []model.Seat{
				{SongID: "opening", ChairID: "lead"},
				{SongID: "finale", ChairID: "lead"},
			},
		}},
	}
	issued, err := planner.Solve(context.Background(), program, planner.Options{})
	if err != nil {
		t.Fatal(err)
	}
	if singerAt(t, issued, "opening", "lead") != "aria" || singerAt(t, issued, "finale", "lead") != "aria" {
		t.Fatalf("the issued plan should voice the theme with one singer: %+v", issued)
	}

	report, err := Withdraw(context.Background(), program, issued, nil, nil, "aria")
	if err != nil {
		t.Fatal(err)
	}
	replacement := singerAt(t, report.Plan, "opening", "lead")
	if replacement != "beth" || singerAt(t, report.Plan, "finale", "lead") != "beth" {
		t.Fatalf("the theme should move to a single legal replacement, got %+v", report.Plan)
	}
	if len(report.NewGaps) != 0 {
		t.Fatalf("both return seats have a legal replacement, expected no new gaps: %+v", report.NewGaps)
	}
	if len(report.Changes) != 2 {
		t.Fatalf("exactly the two return seats should change singer: %+v", report.Changes)
	}
	for _, change := range report.Changes {
		if change.From != "aria" || change.To != "beth" {
			t.Fatalf("unexpected seat change: %+v", change)
		}
	}
	if got := singerAt(t, report.Plan, "middle", "free"); got != "ten" {
		t.Fatalf("the unmarked song between the return seats should stay as cast, got %q", got)
	}
}
