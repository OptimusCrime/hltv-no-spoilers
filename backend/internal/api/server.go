// Package api implements the HTTP API the frontend talks to.
package api

import (
	"context"
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/optimuscrime/hltv-no-spoilers/internal/hltv"
	"github.com/optimuscrime/hltv-no-spoilers/internal/render"
)

// HLTV is what the API needs from HLTV.org. *hltv.Client implements it.
type HLTV interface {
	SearchTeams(ctx context.Context, term string) ([]hltv.Team, error)
	TeamResults(ctx context.Context, teamID int) ([]hltv.MatchDay, error)
	MatchVODs(ctx context.Context, matchID int, slug string) ([]hltv.VOD, error)
}

// Server holds the dependencies shared by every request.
type Server struct {
	hltv HLTV
	log  *slog.Logger
}

// NewServer builds the API server. logger may be nil, in which case
// slog.Default() is used.
func NewServer(h HLTV, logger *slog.Logger) *Server {
	if logger == nil {
		logger = slog.Default()
	}
	return &Server{hltv: h, log: logger}
}

// healthPath is logged at debug level only, to keep probes out of the logs.
const healthPath = "/v1/health"

// Routes mounts every API route on r.
func (s *Server) Routes(r chi.Router) {
	r.Route("/v1", func(r chi.Router) {
		r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
			render.JSON(w, r, map[string]string{"status": "ok"})
		})
		r.Get("/search", s.handleSearch)
		r.Get("/team/{teamID}/matches", s.handleTeamMatches)
		r.Get("/match/{matchID}", s.handleMatchVODs)
	})
}
