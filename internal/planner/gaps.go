package planner

import (
	"choircarry/internal/carry"
	"choircarry/internal/eligibility"
	"choircarry/internal/model"
)

func describeGaps(p model.Program, plan model.Plan, singers []model.Singer, byID map[string]model.Singer) []model.Gap {
	gaps := make([]model.Gap, 0)
	voices := make([]map[string]model.Placement, len(plan.Lineups))
	for i, lineup := range plan.Lineups {
		voices[i] = lineup.BySinger()
	}
	themeOf := make(map[model.Seat]string, 0)
	for _, theme := range p.Themes {
		for _, seat := range theme.Seats {
			themeOf[seat] = theme.ID
		}
	}
	// The singer a theme is bound to in this plan, taken from its occupied
	// return seats. An unbound theme left every return seat open.
	bound := make(map[string]string, len(p.Themes))
	for _, lineup := range plan.Lineups {
		for _, place := range lineup.Placements {
			if place.SingerID == "" {
				continue
			}
			seat := model.Seat{SongID: lineup.SongID, ChairID: place.ChairID}
			if theme, marked := themeOf[seat]; marked {
				bound[theme] = place.SingerID
			}
		}
	}
	for i, song := range p.Songs {
		for j, chair := range song.Chairs {
			place := plan.Lineups[i].Placements[j]
			if place.SingerID != "" {
				continue
			}
			seat := model.Seat{SongID: song.ID, ChairID: chair.ID}
			candidates := eligibility.ForChair(singers, chair)
			// A return seat of an already voiced theme may only be taken by the
			// theme's singer, so the count and reason consider that singer alone.
			if singer, held := bound[themeOf[seat]]; held {
				candidates = themeCandidate(singers, singer, chair)
			}
			reason := "no_eligible_singer"
			if len(candidates) > 0 {
				reason = "all_eligible_singers_assigned"
			}
			for _, singer := range candidates {
				if _, assigned := voices[i][singer.ID]; assigned {
					continue
				}
				reason = "adjacent_transition_conflict"
				hypothetical := map[string]model.Placement{singer.ID: place}
				if i > 0 {
					if _, possible := carry.Changes(byID, voices[i-1], hypothetical, song.GapBefore); !possible {
						continue
					}
				}
				if i+1 < len(p.Songs) {
					if _, possible := carry.Changes(byID, hypothetical, voices[i+1], p.Songs[i+1].GapBefore); !possible {
						continue
					}
				}
				reason = "unfilled"
				break
			}
			gaps = append(gaps, model.Gap{
				Seat: seat, Voice: chair.Voice,
				Reason: reason, Eligible: len(candidates), ThemeID: themeOf[seat],
			})
		}
	}
	return gaps
}

// themeCandidate lists the theme's singer when they are individually
// qualified for the chair, and nothing otherwise.
func themeCandidate(singers []model.Singer, id string, chair model.Chair) []model.Singer {
	for _, singer := range singers {
		if singer.ID != id {
			continue
		}
		if kind := eligibility.Classify(singer, chair); kind == eligibility.Home || kind == eligibility.Cover {
			return []model.Singer{singer}
		}
		return nil
	}
	return nil
}
