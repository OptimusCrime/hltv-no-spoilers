// Package hltv fetches pages from HLTV.org and extracts the parts of them
// that do not give away who won a match.
//
// Every value this package returns is deliberately free of spoilers: no
// scores, no winners, nothing derived from either. Anything that would be
// is left out at parse time, so callers cannot leak it by accident.
package hltv

import "time"

// Team is a team as found by searching HLTV.
type Team struct {
	ID      int    `json:"id"`
	Name    string `json:"name"`
	Country string `json:"country,omitempty"`
}

// Match is one finished match from a team's results page.
type Match struct {
	ID    int    `json:"id"`
	Team1 string `json:"team1"`
	Team2 string `json:"team2"`
	Event string `json:"eventName"`
	// Format is HLTV's short format label: "bo1", "bo3", a map name for a
	// single-map match, and so on.
	Format string `json:"type"`
	// Slug is the last path segment of the match page, e.g.
	// "vitality-vs-g2-pgl-major-singapore-2026".
	Slug string `json:"uri"`
	// Path is the match page's path on hltv.org, e.g. "/matches/1/slug".
	Path string `json:"url"`
}

// MatchDay groups the matches played on one day.
type MatchDay struct {
	// Date is midnight UTC on the day HLTV lists the matches under.
	Date time.Time `json:"date"`
	// Matches are in the order they were played: oldest first.
	Matches []Match `json:"matches"`
}

// VOD is a recording of one map of a match.
type VOD struct {
	Title string `json:"title"`
	URL   string `json:"url"`
}
