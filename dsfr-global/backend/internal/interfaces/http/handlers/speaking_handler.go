package handlers

import (
	"log/slog"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/dsfr-global/backend/internal/application/practice"
)

func uuidParam(c *gin.Context, name string) (uuid.UUID, bool) {
	id, err := uuid.Parse(c.Param(name))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return uuid.Nil, false
	}
	return id, true
}

// ---- Daily Practice ---------------------------------------------------------

// GET /api/v1/daily/teams
func (h *PracticeHandler) DailyTeams(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}
	teams, err := h.svc.DailyTeams(c.Request.Context(), userID)
	if err != nil {
		respondCareerError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"teams": teams})
}

// PUT /api/v1/daily/teams
func (h *PracticeHandler) SaveDailyTeams(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}
	var in practice.DailyTeamsInput
	if !bind(c, &in) {
		return
	}
	teams, err := h.svc.SaveDailyTeams(c.Request.Context(), userID, in)
	if err != nil {
		respondCareerError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"teams": teams})
}

// GET /api/v1/daily/history
func (h *PracticeHandler) DailyHistory(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}
	days, err := h.svc.DailyHistory(c.Request.Context(), userID)
	if err != nil {
		respondCareerError(c, err)
		return
	}
	c.JSON(http.StatusOK, days)
}

// GET /api/v1/daily/days/:day
func (h *PracticeHandler) DailyDay(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}
	out, err := h.svc.DailyDay(c.Request.Context(), userID, c.Param("day"))
	if err != nil {
		respondCareerError(c, err)
		return
	}
	c.JSON(http.StatusOK, out)
}

// PUT /api/v1/daily/days/:day/notes
func (h *PracticeHandler) SaveDailyNotes(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}
	var in practice.DailyNotesInput
	if !bind(c, &in) {
		return
	}
	out, err := h.svc.SaveDailyNotes(c.Request.Context(), userID, c.Param("day"), in)
	if err != nil {
		respondCareerError(c, err)
		return
	}
	c.JSON(http.StatusOK, out)
}

// POST /api/v1/daily/days/:day/prepare?force=true
func (h *PracticeHandler) PrepareDaily(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}
	force, _ := strconv.ParseBool(c.Query("force"))
	out, err := h.svc.PrepareDaily(c.Request.Context(), userID, c.Param("day"), force)
	if err != nil {
		slog.Error("daily prepare failed", "user", userID, "error", err)
		respondCareerError(c, err)
		return
	}
	c.JSON(http.StatusOK, out)
}

// ---- Resume Talk ------------------------------------------------------------

// GET /api/v1/resume-talk
func (h *PracticeHandler) ResumeTalk(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}
	out, err := h.svc.ResumeTalk(c.Request.Context(), userID)
	if err != nil {
		respondCareerError(c, err)
		return
	}
	c.JSON(http.StatusOK, out)
}

// POST /api/v1/resume-talk/generate
func (h *PracticeHandler) GenerateResumeTalk(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}
	out, err := h.svc.GenerateResumeTalk(c.Request.Context(), userID)
	if err != nil {
		slog.Error("resume talk generation failed", "user", userID, "error", err)
		respondCareerError(c, err)
		return
	}
	c.JSON(http.StatusOK, out)
}

// POST /api/v1/resume-talk/pitch
func (h *PracticeHandler) PitchForJob(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}
	var in practice.PitchForJobInput
	if !bind(c, &in) {
		return
	}
	out, err := h.svc.PitchForJob(c.Request.Context(), userID, in)
	if err != nil {
		respondCareerError(c, err)
		return
	}
	c.JSON(http.StatusOK, out)
}

// POST /api/v1/resume-talk/items
func (h *PracticeHandler) CreateResumeItem(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}
	var in practice.SpeechItemInput
	if !bind(c, &in) {
		return
	}
	out, err := h.svc.CreateResumeItem(c.Request.Context(), userID, in)
	if err != nil {
		respondCareerError(c, err)
		return
	}
	c.JSON(http.StatusCreated, out)
}

// ---- Shared speaking engine -------------------------------------------------

// PUT /api/v1/speaking/items/:id
func (h *PracticeHandler) UpdateSpeechItem(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}
	id, ok := uuidParam(c, "id")
	if !ok {
		return
	}
	var in practice.SpeechItemInput
	if !bind(c, &in) {
		return
	}
	out, err := h.svc.UpdateSpeechItem(c.Request.Context(), userID, id, in)
	if err != nil {
		respondCareerError(c, err)
		return
	}
	c.JSON(http.StatusOK, out)
}

// DELETE /api/v1/speaking/items/:id
func (h *PracticeHandler) DeleteSpeechItem(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}
	id, ok := uuidParam(c, "id")
	if !ok {
		return
	}
	if err := h.svc.DeleteSpeechItem(c.Request.Context(), userID, id); err != nil {
		respondCareerError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// POST /api/v1/speaking/items/:id/rewrite
func (h *PracticeHandler) RewriteSpeechItem(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}
	id, ok := uuidParam(c, "id")
	if !ok {
		return
	}
	out, err := h.svc.RewriteFromNotes(c.Request.Context(), userID, id)
	if err != nil {
		respondCareerError(c, err)
		return
	}
	c.JSON(http.StatusOK, out)
}

// GET /api/v1/speaking/items/:id/attempts
func (h *PracticeHandler) ListSpeechAttempts(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}
	id, ok := uuidParam(c, "id")
	if !ok {
		return
	}
	out, err := h.svc.ListAttempts(c.Request.Context(), userID, id)
	if err != nil {
		respondCareerError(c, err)
		return
	}
	c.JSON(http.StatusOK, out)
}

// POST /api/v1/speaking/items/:id/attempts
func (h *PracticeHandler) RecordSpeechAttempt(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}
	id, ok := uuidParam(c, "id")
	if !ok {
		return
	}
	var in practice.AttemptInput
	if !bind(c, &in) {
		return
	}
	out, err := h.svc.RecordAttempt(c.Request.Context(), userID, id, in)
	if err != nil {
		respondCareerError(c, err)
		return
	}
	c.JSON(http.StatusCreated, out)
}

// POST /api/v1/speaking/attempts/:id/correct
func (h *PracticeHandler) CorrectSpeechAttempt(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}
	id, ok := uuidParam(c, "id")
	if !ok {
		return
	}
	out, err := h.svc.CorrectAttempt(c.Request.Context(), userID, id)
	if err != nil {
		respondCareerError(c, err)
		return
	}
	c.JSON(http.StatusOK, out)
}

// GET /api/v1/speaking/stats?module=daily&tz=America/Sao_Paulo&days=28
func (h *PracticeHandler) SpeechStats(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}
	module := c.Query("module")
	if module != "" && module != "daily" && module != "resume" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid module"})
		return
	}
	days, _ := strconv.Atoi(c.Query("days"))
	out, err := h.svc.SpeechStats(c.Request.Context(), userID, module, c.Query("tz"), days)
	if err != nil {
		respondCareerError(c, err)
		return
	}
	c.JSON(http.StatusOK, out)
}
