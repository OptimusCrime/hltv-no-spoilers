package hltv

import (
	"encoding/json"
	"fmt"
	"io"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
)

// ParseSearch reads the JSON HLTV's /search endpoint answers with and
// returns the teams in it.
func ParseSearch(r io.Reader) ([]Team, error) {
	// The response is a list of result sections, each holding players,
	// teams, events and so on. In practice there is exactly one section.
	var sections []struct {
		Teams []struct {
			ID          int    `json:"id"`
			Name        string `json:"name"`
			CountryName string `json:"countryName"`
		} `json:"teams"`
	}
	if err := json.NewDecoder(r).Decode(&sections); err != nil {
		return nil, fmt.Errorf("hltv: decode search response: %w", err)
	}

	teams := []Team{}
	for _, s := range sections {
		for _, t := range s.Teams {
			teams = append(teams, Team{ID: t.ID, Name: t.Name, Country: t.CountryName})
		}
	}
	return teams, nil
}

// ParseResults reads a team's results page (/results?team=ID) and returns
// its matches grouped by day, newest day first.
func ParseResults(r io.Reader) ([]MatchDay, error) {
	doc, err := goquery.NewDocumentFromReader(r)
	if err != nil {
		return nil, fmt.Errorf("hltv: parse results page: %w", err)
	}

	// The page opens with a "featured" block (.big-results) built from the
	// same markup but without dates. Scoping to .allres skips it.
	days := []MatchDay{}
	var parseErr error
	doc.Find(".results-holder.allres .results-sublist").EachWithBreak(func(_ int, sublist *goquery.Selection) bool {
		day, err := parseMatchDay(sublist)
		if err != nil {
			parseErr = err
			return false
		}
		days = append(days, day)
		return true
	})
	if parseErr != nil {
		return nil, parseErr
	}
	return days, nil
}

func parseMatchDay(sublist *goquery.Selection) (MatchDay, error) {
	headline := text(sublist.Find(".standard-headline"))
	date, err := parseHeadlineDate(headline)
	if err != nil {
		return MatchDay{}, err
	}

	day := MatchDay{Date: date}
	var matchErr error
	sublist.Find(".result-con").EachWithBreak(func(_ int, result *goquery.Selection) bool {
		m, err := parseMatch(result)
		if err != nil {
			matchErr = err
			return false
		}
		day.Matches = append(day.Matches, m)
		return true
	})
	if matchErr != nil {
		return MatchDay{}, fmt.Errorf("%w (in %q)", matchErr, headline)
	}

	// HLTV lists a day's matches newest first.
	slices.Reverse(day.Matches)
	return day, nil
}

// matchPathRe matches a match page path and captures its ID and slug.
var matchPathRe = regexp.MustCompile(`^/matches/(\d+)/([^/?#]+)`)

// parseMatch reads one .result-con row. The row also holds the score and
// marks the winner (.result-score, .team-won); neither is read.
func parseMatch(result *goquery.Selection) (Match, error) {
	path, _ := result.Find(`a[href^="/matches/"]`).Attr("href")
	parts := matchPathRe.FindStringSubmatch(path)
	if parts == nil {
		return Match{}, fmt.Errorf("hltv: result without a match link (href %q)", path)
	}
	id, err := strconv.Atoi(parts[1])
	if err != nil {
		return Match{}, fmt.Errorf("hltv: match id in %q: %w", path, err)
	}

	m := Match{
		ID:     id,
		Slug:   parts[2],
		Path:   path,
		Team1:  text(result.Find(".team1 .team")),
		Team2:  text(result.Find(".team2 .team")),
		Event:  text(result.Find(".event-name")),
		Format: text(result.Find(".map-text")),
	}
	if m.Team1 == "" || m.Team2 == "" {
		return Match{}, fmt.Errorf("hltv: match %d is missing a team name", id)
	}
	return m, nil
}

// headlineDateRe matches a day headline such as
// "Results for December 2nd 2026".
var headlineDateRe = regexp.MustCompile(`^Results for (\w+ \d{1,2})(?:st|nd|rd|th) (\d{4})$`)

func parseHeadlineDate(headline string) (time.Time, error) {
	parts := headlineDateRe.FindStringSubmatch(headline)
	if parts == nil {
		return time.Time{}, fmt.Errorf("hltv: unexpected day headline %q", headline)
	}
	date, err := time.Parse("January 2 2006", parts[1]+" "+parts[2])
	if err != nil {
		return time.Time{}, fmt.Errorf("hltv: day headline %q: %w", headline, err)
	}
	return date, nil
}

// ParseVODs reads a match page (/matches/ID/slug) and returns the VOD of
// each map, in map order. A match without VODs gives an empty list.
func ParseVODs(r io.Reader) ([]VOD, error) {
	doc, err := goquery.NewDocumentFromReader(r)
	if err != nil {
		return nil, fmt.Errorf("hltv: parse match page: %w", err)
	}

	// The "Rewatch" box (.streams) lists the VODs twice: once inside a
	// .spoiler wrapper with every map shown, and once inside a .no-spoiler
	// wrapper that HLTV's own page reveals one map at a time. The first is
	// all we need. The demo download link next to them carries no
	// data-stream-embed, so the selector leaves it out.
	vods := []VOD{}
	doc.Find(".streams > .spoiler .stream-box[data-stream-embed]").Each(func(_ int, box *goquery.Selection) {
		embed, _ := box.Attr("data-stream-embed")
		title := text(box.Find(".spoiler"))
		if title == "" {
			title = text(box)
		}
		vods = append(vods, VOD{Title: title, URL: watchURL(embed)})
	})
	return vods, nil
}

// watchURL turns the embedded-player URL HLTV uses for a VOD into a link
// to the video on its own site. Unknown URLs are returned unchanged.
func watchURL(embed string) string {
	u, err := url.Parse(embed)
	if err != nil {
		return embed
	}
	q := u.Query()

	switch u.Host {
	case "player.twitch.tv":
		// https://player.twitch.tv/?video=v123&t=1h2m3s&...
		video, ok := strings.CutPrefix(q.Get("video"), "v")
		if !ok || video == "" {
			return embed
		}
		out := "https://www.twitch.tv/videos/" + video
		if t := q.Get("t"); t != "" {
			out += "?t=" + url.QueryEscape(t)
		}
		return out

	case "www.youtube.com", "youtube.com":
		// https://www.youtube.com/embed/ID?start=4485&...
		video, ok := strings.CutPrefix(u.Path, "/embed/")
		if !ok || video == "" {
			return embed
		}
		watch := url.Values{"v": {video}}
		if start := q.Get("start"); start != "" {
			watch.Set("t", start+"s")
		}
		return "https://www.youtube.com/watch?" + watch.Encode()
	}

	return embed
}

// text returns the trimmed text of the first element in s.
func text(s *goquery.Selection) string {
	return strings.TrimSpace(s.First().Text())
}
