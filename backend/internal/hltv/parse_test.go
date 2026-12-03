package hltv

import (
	"os"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"
)

// The files in testdata are trimmed copies of real HLTV responses.

func openFixture(t *testing.T, name string) *os.File {
	t.Helper()
	f, err := os.Open("testdata/" + name)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { f.Close() })
	return f
}

func date(y int, m time.Month, d int) time.Time {
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

func TestParseSearch(t *testing.T) {
	teams, err := ParseSearch(openFixture(t, "search.json"))
	if err != nil {
		t.Fatal(err)
	}

	var names []string
	for _, team := range teams {
		names = append(names, team.Name)
	}
	if want := []string{"Vitality", "Vita", "Gravitas Gaming", "ViTAlity"}; !reflect.DeepEqual(names, want) {
		t.Fatalf("names = %q, want %q", names, want)
	}

	first := teams[0]
	if first.ID != 9565 || first.Country != "Europe" {
		t.Errorf("first team = %+v", first)
	}
}

func TestParseSearchNoTeams(t *testing.T) {
	teams, err := ParseSearch(strings.NewReader(`[{"players":[],"teams":[]}]`))
	if err != nil {
		t.Fatal(err)
	}
	if teams == nil || len(teams) != 0 {
		t.Fatalf("teams = %#v, want an empty, non-nil slice", teams)
	}
}

func TestParseResults(t *testing.T) {
	days, err := ParseResults(openFixture(t, "results.html"))
	if err != nil {
		t.Fatal(err)
	}

	// The featured block at the top of the page repeats the newest match
	// without a date; it must not show up as a day of its own.
	wantDates := []time.Time{
		date(2026, time.December, 2),
		date(2026, time.November, 13),
		date(2026, time.November, 12),
		date(2026, time.November, 11),
		date(2026, time.October, 31),
		date(2026, time.October, 30),
	}
	var gotDates []time.Time
	for _, d := range days {
		gotDates = append(gotDates, d.Date)
		if len(d.Matches) != 1 {
			t.Errorf("%s: got %d matches, want 1", d.Date.Format(time.DateOnly), len(d.Matches))
		}
	}
	if !reflect.DeepEqual(gotDates, wantDates) {
		t.Fatalf("dates = %v, want %v", gotDates, wantDates)
	}

	want := Match{
		ID:     2400760,
		Team1:  "Vitality",
		Team2:  "G2",
		Event:  "PGL Major Singapore 2026",
		Format: "bo3",
		Slug:   "vitality-vs-g2-pgl-major-singapore-2026",
		Path:   "/matches/2400760/vitality-vs-g2-pgl-major-singapore-2026",
	}
	if got := days[0].Matches[0]; got != want {
		t.Errorf("first match = %+v\nwant %+v", got, want)
	}
	// On a team's results page HLTV puts that team first, whatever the
	// match slug says.
	if got := days[2].Matches[0]; got.Team1 != "Vitality" || got.Team2 != "FURIA" {
		t.Errorf("teams = %q vs %q, want Vitality vs FURIA", got.Team1, got.Team2)
	}
}

// resultRow builds a .result-con row the way HLTV renders it, score and
// winner marker included, so tests can check those are not picked up.
func resultRow(id int, team1, team2 string) string {
	return `<div class="result-con"><a href="/matches/` + strconv.Itoa(id) + `/a-vs-b" class="a-reset"><div class="result"><table><tr>` +
		`<td class="team-cell"><div class="line-align team1"><div class="team ">` + team1 + `</div><img class="team-logo"></div></td>` +
		`<td class="result-score"><span class="score-won">2</span> - <span class="score-lost">1</span></td>` +
		`<td class="team-cell"><div class="line-align team2"><img class="team-logo"><div class="team team-won">` + team2 + `</div></div></td>` +
		`<td class="event"><span class="event-name">Some Cup</span></td>` +
		`<td class="star-cell"><div class="map-and-stars"><div class="map map-text">bo3</div></div></td>` +
		`</tr></table></div></a></div>`
}

func resultsPage(sublists ...string) string {
	return `<div class="results-holder allres"><div class="results-all">` + strings.Join(sublists, "") + `</div></div>`
}

func TestParseResultsOrdersDayOldestFirst(t *testing.T) {
	// HLTV lists the day's latest match first.
	page := resultsPage(`<div class="results-sublist"><span class="standard-headline">Results for March 1st 2025</span>` +
		resultRow(3, "C", "D") + resultRow(2, "A", "B") + resultRow(1, "E", "F") + `</div>`)

	days, err := ParseResults(strings.NewReader(page))
	if err != nil {
		t.Fatal(err)
	}
	if len(days) != 1 || !days[0].Date.Equal(date(2025, time.March, 1)) {
		t.Fatalf("days = %+v", days)
	}
	var ids []int
	for _, m := range days[0].Matches {
		ids = append(ids, m.ID)
	}
	if want := []int{1, 2, 3}; !reflect.DeepEqual(ids, want) {
		t.Errorf("ids = %v, want %v", ids, want)
	}
}

func TestParseResultsErrors(t *testing.T) {
	tests := map[string]string{
		"bad headline": `<div class="results-sublist"><span class="standard-headline">Featured</span>` + resultRow(1, "A", "B") + `</div>`,
		"no match link": `<div class="results-sublist"><span class="standard-headline">Results for May 3rd 2025</span>` +
			`<div class="result-con"><div class="team1"><div class="team">A</div></div></div></div>`,
		"missing team": `<div class="results-sublist"><span class="standard-headline">Results for May 3rd 2025</span>` +
			resultRow(1, "A", "") + `</div>`,
	}
	for name, sublist := range tests {
		t.Run(name, func(t *testing.T) {
			if _, err := ParseResults(strings.NewReader(resultsPage(sublist))); err == nil {
				t.Fatal("want an error")
			}
		})
	}
}

func TestParseResultsEmptyPage(t *testing.T) {
	days, err := ParseResults(strings.NewReader("<html><body></body></html>"))
	if err != nil {
		t.Fatal(err)
	}
	if days == nil || len(days) != 0 {
		t.Fatalf("days = %#v, want an empty, non-nil slice", days)
	}
}

func TestParseHeadlineDate(t *testing.T) {
	tests := map[string]time.Time{
		"Results for January 1st 2025":    date(2025, time.January, 1),
		"Results for February 22nd 2024":  date(2024, time.February, 22),
		"Results for March 3rd 2023":      date(2023, time.March, 3),
		"Results for September 30th 2026": date(2026, time.September, 30),
	}
	for headline, want := range tests {
		got, err := parseHeadlineDate(headline)
		if err != nil || !got.Equal(want) {
			t.Errorf("parseHeadlineDate(%q) = %v, %v; want %v", headline, got, err, want)
		}
	}

	for _, bad := range []string{"", "Results for Smarch 1st 2025", "Results for May 32nd 2025", "December 2nd 2026"} {
		if _, err := parseHeadlineDate(bad); err == nil {
			t.Errorf("parseHeadlineDate(%q): want an error", bad)
		}
	}
}

func TestParseVODs(t *testing.T) {
	tests := []struct {
		fixture string
		want    []VOD
	}{
		{
			fixture: "match_twitch.html",
			want: []VOD{
				{Title: "PGL (Map 1 - Mirage)", URL: "https://www.twitch.tv/videos/2946789467?t=6h17m15s"},
				{Title: "PGL (Map 2 - Dust 2)", URL: "https://www.twitch.tv/videos/2946789467?t=7h14m54s"},
				{Title: "PGL (Map 3 - Inferno)", URL: "https://www.twitch.tv/videos/2946789467?t=8h22m59s"},
			},
		},
		{
			fixture: "match_youtube.html",
			want: []VOD{
				{Title: "BLAST Premier (Map 1 - Mirage)", URL: "https://www.youtube.com/watch?t=4485s&v=OdiUTh1YHuM"},
				{Title: "BLAST Premier (Map 2 - Cache)", URL: "https://www.youtube.com/watch?t=8256s&v=OdiUTh1YHuM"},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.fixture, func(t *testing.T) {
			got, err := ParseVODs(openFixture(t, tt.fixture))
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got  %+v\nwant %+v", got, tt.want)
			}
		})
	}
}

func TestParseVODsNone(t *testing.T) {
	vods, err := ParseVODs(strings.NewReader(`<div class="match-page"><span class="headline">Rewatch</span></div>`))
	if err != nil {
		t.Fatal(err)
	}
	if vods == nil || len(vods) != 0 {
		t.Fatalf("vods = %#v, want an empty, non-nil slice", vods)
	}
}

func TestWatchURL(t *testing.T) {
	tests := map[string]string{
		"https://player.twitch.tv/?video=v123&autoplay=true&t=1h2m3s&parent=www.hltv.org": "https://www.twitch.tv/videos/123?t=1h2m3s",
		"https://player.twitch.tv/?video=v123":                                            "https://www.twitch.tv/videos/123",
		"https://player.twitch.tv/?channel=esl_csgo":                                      "https://player.twitch.tv/?channel=esl_csgo",
		"https://www.youtube.com/embed/abc?autoplay=1&start=60":                           "https://www.youtube.com/watch?t=60s&v=abc",
		"https://www.youtube.com/embed/abc":                                               "https://www.youtube.com/watch?v=abc",
		"https://example.com/some/vod":                                                    "https://example.com/some/vod",
	}
	for in, want := range tests {
		if got := watchURL(in); got != want {
			t.Errorf("watchURL(%q) = %q, want %q", in, got, want)
		}
	}
}
