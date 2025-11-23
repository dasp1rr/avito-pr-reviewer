package handler

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"pr-service/internal/domain"
	"pr-service/internal/usecase"
)

type TeamHandler struct {
	teamUC *usecase.TeamUseCase
}

func NewTeamHandler(teamUC *usecase.TeamUseCase) *TeamHandler {
	return &TeamHandler{teamUC: teamUC}
}

func (h *TeamHandler) AddTeam(w http.ResponseWriter, r *http.Request) {
	slog.Info("Creating team", "method", r.Method, "path", r.URL.Path)

	var team domain.Team
	if err := json.NewDecoder(r.Body).Decode(&team); err != nil {
		writeError(w, r, err, http.StatusBadRequest)
		return
	}

	if err := h.teamUC.CreateTeam(r.Context(), &team); err != nil {
		writeError(w, r, err, http.StatusInternalServerError)
		return
	}

	slog.Info("Team created successfully", "team_name", team.TeamName)
	writeJSON(w, http.StatusCreated, map[string]interface{}{
		"team": team,
	})
}

func (h *TeamHandler) GetTeam(w http.ResponseWriter, r *http.Request) {
	teamName := r.URL.Query().Get("team_name")
	if teamName == "" {
		writeError(w, r, domain.ErrNotFound, http.StatusBadRequest)
		return
	}

	slog.Debug("Getting team", "team_name", teamName)
	team, err := h.teamUC.GetTeam(r.Context(), teamName)
	if err != nil {
		writeError(w, r, err, http.StatusInternalServerError)
		return
	}

	slog.Debug("Team retrieved successfully", "team_name", teamName)
	writeJSON(w, http.StatusOK, team)
}
