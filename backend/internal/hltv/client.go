package hltv

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/RomainMichau/CycleTLS/cycletls"
	"github.com/RomainMichau/cloudscraper_go/cloudscraper"
)

const baseURL = "https://www.hltv.org"

// requestTimeout is how long a single request to HLTV may take, in seconds.
const requestTimeout = 10

// ErrNotFound is returned when HLTV answers 404.
var ErrNotFound = errors.New("hltv: not found")

// Client talks to HLTV.org. The zero value is ready to use.
type Client struct{}

// SearchTeams returns the teams whose name matches term.
func (c *Client) SearchTeams(ctx context.Context, term string) ([]Team, error) {
	body, err := c.get(ctx, "/search", url.Values{"term": {term}})
	if err != nil {
		return nil, err
	}
	return ParseSearch(strings.NewReader(body))
}

// TeamResults returns the most recent results for a team, newest day first.
func (c *Client) TeamResults(ctx context.Context, teamID int) ([]MatchDay, error) {
	body, err := c.get(ctx, "/results", url.Values{"team": {strconv.Itoa(teamID)}})
	if err != nil {
		return nil, err
	}
	return ParseResults(strings.NewReader(body))
}

// MatchVODs returns the per-map recordings of a match, in map order.
func (c *Client) MatchVODs(ctx context.Context, matchID int, slug string) ([]VOD, error) {
	body, err := c.get(ctx, "/matches/"+strconv.Itoa(matchID)+"/"+url.PathEscape(slug), nil)
	if err != nil {
		return nil, err
	}
	return ParseVODs(strings.NewReader(body))
}

// get fetches path from HLTV and returns the response body.
//
// HLTV sits behind Cloudflare, so a plain net/http client is turned away.
// cloudscraper mimics a real browser's TLS fingerprint and headers to get
// through. Each call starts a fresh scraper on purpose: Init picks a random
// browser profile, and spreading requests over profiles is part of what
// keeps them from being blocked.
//
// The underlying library has no context support, so ctx is only checked
// before the request starts; the request itself is bounded by
// requestTimeout.
func (c *Client) get(ctx context.Context, path string, query url.Values) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	u := baseURL + path
	if len(query) > 0 {
		u += "?" + query.Encode()
	}

	scraper, err := cloudscraper.Init(false, false)
	if err != nil {
		return "", fmt.Errorf("hltv: start scraper: %w", err)
	}

	resp, err := scraper.Do(u, cycletls.Options{Headers: browserHeaders(), Timeout: requestTimeout}, http.MethodGet)
	if err != nil {
		return "", fmt.Errorf("hltv: GET %s: %w", path, err)
	}

	switch {
	case resp.Status == http.StatusNotFound:
		return "", ErrNotFound
	case resp.Status < 200 || resp.Status > 299:
		return "", fmt.Errorf("hltv: GET %s: unexpected status %d", path, resp.Status)
	}
	return resp.Body, nil
}

// browserHeaders returns the headers a browser sends when navigating
// between HLTV pages. It returns a new map each time because the scraper
// writes its own defaults into the map it is given.
func browserHeaders() map[string]string {
	return map[string]string{
		"accept":                    "text/html,application/xhtml+xml,application/xml;q=0.9,image/avif,image/webp,image/apng,*/*;q=0.8,application/signed-exchange;v=b3;q=0.7",
		"accept-encoding":           "gzip, deflate, br, zstd",
		"accept-language":           "nb,en-US;q=0.9,en;q=0.8",
		"cache-control":             "no-cache",
		"referer":                   baseURL,
		"pragma":                    "no-cache",
		"user-agent":                "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/126.0.0.0 Safari/537.36 OPR/112.0.0.0",
		"priority":                  "u=0, i",
		"sec-ch-ua":                 `"Not)A;Brand";v="8", "Chromium";v="138", "Opera";v="122"`,
		"sec-ch-ua-mobile":          "?0",
		"sec-ch-ua-platform":        `"macOS"`,
		"sec-fetch-dest":            "document",
		"sec-fetch-mode":            "navigate",
		"sec-fetch-site":            "same-origin",
		"sec-fetch-user":            "?1",
		"upgrade-insecure-requests": "1",
	}
}
