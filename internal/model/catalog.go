package model

func (p Program) Song(id string) (Song, bool) {
	for _, song := range p.Songs {
		if song.ID == id {
			return song, true
		}
	}
	return Song{}, false
}

func (s Song) Chair(id string) (Chair, bool) {
	for _, chair := range s.Chairs {
		if chair.ID == id {
			return chair, true
		}
	}
	return Chair{}, false
}

func (p Program) Chair(seat Seat) (Chair, bool) {
	song, exists := p.Song(seat.SongID)
	if !exists {
		return Chair{}, false
	}
	return song.Chair(seat.ChairID)
}

func (p Program) SingerLabel(id string) string {
	if singer, found := p.Singer(id); found {
		return singer.Name
	}
	return id
}

func (p Program) Theme(id string) (Theme, bool) {
	for _, theme := range p.Themes {
		if theme.ID == id {
			return theme, true
		}
	}
	return Theme{}, false
}

// ThemeSeat reports whether a chair is a marked return seat of a theme.
func (p Program) ThemeSeat(seat Seat) (Theme, bool) {
	for _, theme := range p.Themes {
		for _, marked := range theme.Seats {
			if marked == seat {
				return theme, true
			}
		}
	}
	return Theme{}, false
}

func (p Plan) Lineup(id string) (Lineup, bool) {
	for _, lineup := range p.Lineups {
		if lineup.SongID == id {
			return lineup, true
		}
	}
	return Lineup{}, false
}

func (l Lineup) Placement(id string) (Placement, bool) {
	for _, place := range l.Placements {
		if place.ChairID == id {
			return place, true
		}
	}
	return Placement{}, false
}
