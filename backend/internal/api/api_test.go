package api

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/optimuscrime/hltv-no-spoilers/internal/hltv"
)

// fakeHLTV records what it was asked for and answers with canned data.
type fakeHLTV struct {
	err error

	gotTerm    string
	gotTeamID  int
	gotMatchID int
	gotSlug    string
}

func (f *fakeHLTV) SearchTeams(_ context.Context, term string) ([]hltv.Team, error) {
	f.gotTerm = term
	return []hltv.Team{{ID: 9565, Name: "Vitality"}}, f.err
}

func (f *fakeHLTV) TeamResults(_ context.Context, teamID int) ([]hltv.MatchDay, error) {
	f.gotTeamID = teamID
	day := hltv.MatchDay{
		Date:    time.Date(2026, time.December, 2, 0, 0, 0, 0, time.UTC),
		Matches: []hltv.Match{{ID: 1, Team1: "Vitality", Team2: "G2", Event: "Major", Format: "bo3", Slug: "a-vs-b", Path: "/matches/1/a-vs-b"}},
	}
	return []hltv.MatchDay{day}, f.err
}

func (f *fakeHLTV) MatchVODs(_ context.Context, matchID int, slug string) ([]hltv.VOD, error) {
	f.gotMatchID, f.gotSlug = matchID, slug
	return []hltv.VOD{}, f.err
}

func newTestServer(h HLTV) http.Handler {
	s := NewServer(h, slog.New(slog.NewTextHandler(io.Discard, nil)))
	r := chi.NewRouter()
	r.Use(s.Recoverer)
	s.Routes(r)
	return r
}

func get(t *testing.T, h http.Handler, target string) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, target, nil))
	return rec
}

func TestSearch(t *testing.T) {
	fake := &fakeHLTV{}
	rec := get(t, newTestServer(fake), "/v1/search?term=+vita+")

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body %s", rec.Code, rec.Body)
	}
	if fake.gotTerm != "vita" {
		t.Errorf("term = %q, want it trimmed to %q", fake.gotTerm, "vita")
	}
	if got, want := strings.TrimSpace(rec.Body.String()), `[{"id":9565,"name":"Vitality"}]`; got != want {
		t.Errorf("body = %s, want %s", got, want)
	}
}

func TestTeamMatches(t *testing.T) {
	fake := &fakeHLTV{}
	rec := get(t, newTestServer(fake), "/v1/team/9565/matches")

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body %s", rec.Code, rec.Body)
	}
	if fake.gotTeamID != 9565 {
		t.Errorf("team id = %d", fake.gotTeamID)
	}
	// The JSON field names are the contract with the frontend.
	want := `[{"date":"2026-12-02T00:00:00Z","matches":[{"id":1,"team1":"Vitality","team2":"G2","eventName":"Major","type":"bo3","uri":"a-vs-b","url":"/matches/1/a-vs-b"}]}]`
	if got := strings.TrimSpace(rec.Body.String()); got != want {
		t.Errorf("body = %s\nwant   %s", got, want)
	}
}

func TestMatchVODs(t *testing.T) {
	fake := &fakeHLTV{}
	rec := get(t, newTestServer(fake), "/v1/match/2400760?uri=vitality-vs-g2-pgl-major-singapore-2026")

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body %s", rec.Code, rec.Body)
	}
	if fake.gotMatchID != 2400760 || fake.gotSlug != "vitality-vs-g2-pgl-major-singapore-2026" {
		t.Errorf("got match %d, slug %q", fake.gotMatchID, fake.gotSlug)
	}
	if got := strings.TrimSpace(rec.Body.String()); got != "[]" {
		t.Errorf("body = %s, want []", got)
	}
}

func TestBadRequests(t *testing.T) {
	for _, target := range []string{
		"/v1/search",
		"/v1/search?term=a",
		"/v1/search?term=" + strings.Repeat("a", 65),
		"/v1/team/abc/matches",
		"/v1/team/0/matches",
		"/v1/team/-4/matches",
		"/v1/match/abc?uri=a-vs-b",
		"/v1/match/1",
		"/v1/match/1?uri=..",
		"/v1/match/1?uri=a%2Fb",
		"/v1/match/1?uri=-leading-dash",
	} {
		t.Run(target, func(t *testing.T) {
			rec := get(t, newTestServer(&fakeHLTV{}), target)
			if rec.Code != http.StatusBadRequest {
				t.Errorf("status = %d, want 400", rec.Code)
			}
			var body map[string]string
			if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil || body["error"] == "" {
				t.Errorf("body = %s, want a JSON error", rec.Body)
			}
		})
	}
}

func TestHLTVErrors(t *testing.T) {
	tests := []struct {
		err     error
		status  int
		message string
	}{
		{hltv.ErrNotFound, http.StatusNotFound, "not found on HLTV"},
		// Upstream details stay in the logs, not the response.
		{errors.New("hltv: GET /results: unexpected status 403"), http.StatusBadGateway, "Bad Gateway"},
	}
	for _, tt := range tests {
		rec := get(t, newTestServer(&fakeHLTV{err: tt.err}), "/v1/team/1/matches")
		if rec.Code != tt.status {
			t.Errorf("%v: status = %d, want %d", tt.err, rec.Code, tt.status)
		}
		var body map[string]string
		_ = json.Unmarshal(rec.Body.Bytes(), &body)
		if body["error"] != tt.message {
			t.Errorf("%v: error = %q, want %q", tt.err, body["error"], tt.message)
		}
	}
}

type panickingHLTV struct{ fakeHLTV }

func (panickingHLTV) SearchTeams(context.Context, string) ([]hltv.Team, error) { panic("boom") }

func TestRecoverer(t *testing.T) {
	rec := get(t, newTestServer(&panickingHLTV{}), "/v1/search?term=vita")
	if rec.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want 500", rec.Code)
	}
}
