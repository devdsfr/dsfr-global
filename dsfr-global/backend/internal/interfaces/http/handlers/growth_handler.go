package handlers

import (
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/dsfr-global/backend/internal/application/practice"
	"github.com/dsfr-global/backend/internal/domain/career"
)

// GenerateGap godoc: POST /api/v1/gap/generate
func (h *PracticeHandler) GenerateGap(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}
	var in practice.GapInput
	if !bind(c, &in) {
		return
	}
	report, err := h.svc.GenerateGap(c.Request.Context(), userID, in)
	if err != nil {
		slog.Error("gap analysis failed", "user", userID, "error", err)
		respondCareerError(c, err)
		return
	}
	c.JSON(http.StatusCreated, report)
}

// LatestGap godoc: GET /api/v1/gap/:jobId
func (h *PracticeHandler) LatestGap(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}
	jobID, err := uuid.Parse(c.Param("jobId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid job id"})
		return
	}
	report, err := h.svc.LatestGap(c.Request.Context(), userID, jobID)
	if err != nil {
		respondCareerError(c, err)
		return
	}
	c.JSON(http.StatusOK, report)
}

// Journey godoc: GET /api/v1/journey
func (h *PracticeHandler) Journey(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}
	j, err := h.svc.Journey(c.Request.Context(), userID)
	if err != nil {
		respondCareerError(c, err)
		return
	}
	c.JSON(http.StatusOK, j)
}

// CoachHistory godoc: GET /api/v1/coach/messages
func (h *PracticeHandler) CoachHistory(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}
	list, err := h.svc.CoachHistory(c.Request.Context(), userID)
	if err != nil {
		respondCareerError(c, err)
		return
	}
	out := make([]gin.H, 0, len(list))
	for i := range list {
		out = append(out, coachJSON(&list[i]))
	}
	c.JSON(http.StatusOK, out)
}

// AskCoach godoc: POST /api/v1/coach/messages
func (h *PracticeHandler) AskCoach(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}
	var in practice.CoachInput
	if !bind(c, &in) {
		return
	}
	reply, err := h.svc.AskCoach(c.Request.Context(), userID, in)
	if err != nil {
		slog.Error("coach failed", "user", userID, "error", err)
		respondCareerError(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"user": coachJSON(&reply.User), "assistant": coachJSON(&reply.Assistant)})
}

// ClearCoach godoc: DELETE /api/v1/coach/messages
func (h *PracticeHandler) ClearCoach(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}
	if err := h.svc.ClearCoach(c.Request.Context(), userID); err != nil {
		respondCareerError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func coachJSON(m *career.CoachMessage) gin.H {
	return gin.H{"id": m.ID.String(), "role": m.Role, "content": m.Content, "created_at": m.CreatedAt}
}

// TestAI godoc: POST /api/v1/ai-settings/test
// Always 200: a failing provider is a result to show, not a server error.
func (h *PracticeHandler) TestAI(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}
	res, err := h.svc.TestAI(c.Request.Context(), userID)
	if err != nil {
		respondCareerError(c, err)
		return
	}
	c.JSON(http.StatusOK, res)
}

// Progress godoc: GET /api/v1/progress
func (h *PracticeHandler) Progress(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}
	out, err := h.svc.Progress(c.Request.Context(), userID)
	if err != nil {
		respondCareerError(c, err)
		return
	}
	c.JSON(http.StatusOK, out)
}

// ProgressReport godoc: GET /api/v1/progress/reports/:id
func (h *PracticeHandler) ProgressReport(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid report id"})
		return
	}
	out, err := h.svc.ProgressReport(c.Request.Context(), userID, id)
	if err != nil {
		respondCareerError(c, err)
		return
	}
	c.JSON(http.StatusOK, out)
}

// GenerateReportCorrections godoc: POST /api/v1/progress/reports/:id/corrections
func (h *PracticeHandler) GenerateReportCorrections(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid report id"})
		return
	}
	out, err := h.svc.GenerateReportCorrections(c.Request.Context(), userID, id)
	if err != nil {
		slog.Error("report corrections failed", "user", userID, "error", err)
		respondCareerError(c, err)
		return
	}
	c.JSON(http.StatusOK, out)
}
