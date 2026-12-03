package api

import (
	"errors"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/go-chi/chi/v5"

	"github.com/optimuscrime/hltv-no-spoilers/internal/hltv"
	"github.com/optimuscrime/hltv-no-spoilers/internal/render"
	"github.com/optimuscrime/hltv-no-spoilers/internal/resterr"
)

const (
	minSearchLength = 2
	maxSearchLength = 64
)

// slugRe is what a match slug may look like, e.g. "vitality-vs-g2-major".
// It keeps callers from steering the request to another HLTV path.
var slugRe = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9-]*$`)

// handleSearch answers GET /v1/search?term=... with the matching teams.
func (s *Server) handleSearch(w http.ResponseWriter, r *http.Request) {
	term := strings.TrimSpace(r.URL.Query().Get("term"))
	if n := utf8.RuneCountInString(term); n < minSearchLength || n > maxSearchLength {
		render.JSON(w, r, resterr.New("search term must be between 2 and 64 characters", http.StatusBadRequest))
		return
	}

	teams, err := s.hltv.SearchTeams(r.Context(), term)
	if err != nil {
		writeHLTVError(w, r, err)
		return
	}
	render.JSON(w, r, teams)
}

// handleTeamMatches answers GET /v1/team/{teamID}/matches with the team's
// recent matches, grouped by day.
func (s *Server) handleTeamMatches(w http.ResponseWriter, r *http.Request) {
	teamID, ok := pathID(w, r, "teamID")
	if !ok {
		return
	}

	days, err := s.hltv.TeamResults(r.Context(), teamID)
	if err != nil {
		writeHLTVError(w, r, err)
		return
	}
	render.JSON(w, r, days)
}

// handleMatchVODs answers GET /v1/match/{matchID}?uri=slug with the
// match's VODs, one per map. A match without VODs gives an empty list.
func (s *Server) handleMatchVODs(w http.ResponseWriter, r *http.Request) {
	matchID, ok := pathID(w, r, "matchID")
	if !ok {
		return
	}
	slug := r.URL.Query().Get("uri")
	if !slugRe.MatchString(slug) {
		render.JSON(w, r, resterr.New("invalid match uri", http.StatusBadRequest))
		return
	}

	vods, err := s.hltv.MatchVODs(r.Context(), matchID, slug)
	if err != nil {
		writeHLTVError(w, r, err)
		return
	}
	render.JSON(w, r, vods)
}

// pathID reads a positive integer URL parameter, writing a 400 if it is
// anything else.
func pathID(w http.ResponseWriter, r *http.Request, name string) (int, bool) {
	id, err := strconv.Atoi(chi.URLParam(r, name))
	if err != nil || id <= 0 {
		render.JSON(w, r, resterr.New("invalid "+name, http.StatusBadRequest))
		return 0, false
	}
	return id, true
}

// writeHLTVError maps an error from talking to HLTV to a response. Any
// failure other than a 404 means HLTV could not be fetched or understood,
// hence 502.
func writeHLTVError(w http.ResponseWriter, r *http.Request, err error) {
	if errors.Is(err, hltv.ErrNotFound) {
		render.JSON(w, r, resterr.New("not found on HLTV", http.StatusNotFound))
		return
	}
	render.JSON(w, r, resterr.FromErr(err, http.StatusBadGateway))
}
