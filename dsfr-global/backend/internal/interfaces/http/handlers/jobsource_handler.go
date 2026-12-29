package handlers

import (
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/dsfr-global/backend/internal/application/practice"
)

// SearchJobs godoc: GET /api/v1/job-source/search?q=&country=US&remote_only=false&date_posted=week&page=1
func (h *PracticeHandler) SearchJobs(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}
	var in practice.JobSearchInput
	if err := c.ShouldBindQuery(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid filters"})
		return
	}
	out, err := h.svc.SearchJobs(c.Request.Context(), userID, in)
	if err != nil {
		slog.Error("job search failed", "user", userID, "error", err)
		respondCareerError(c, err)
		return
	}
	c.JSON(http.StatusOK, out)
}

// ImportSourceJob godoc: POST /api/v1/job-source/import
func (h *PracticeHandler) ImportSourceJob(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}
	var in practice.ImportJobInput
	if !bind(c, &in) {
		return
	}
	job, err := h.svc.ImportSourceJob(c.Request.Context(), userID, in)
	if err != nil {
		respondCareerError(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"id": job.ID.String(), "title": job.Title, "company": job.Company})
}

// GetJobSourceSettings godoc: GET /api/v1/job-source/settings
func (h *PracticeHandler) GetJobSourceSettings(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}
	out, err := h.svc.JobSourceSettings(c.Request.Context(), userID)
	if err != nil {
		respondCareerError(c, err)
		return
	}
	c.JSON(http.StatusOK, out)
}

// PutJobSourceSettings godoc: PUT /api/v1/job-source/settings
func (h *PracticeHandler) PutJobSourceSettings(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}
	var in practice.JobSourceKeyInput
	if !bind(c, &in) {
		return
	}
	out, err := h.svc.SaveJobSourceKey(c.Request.Context(), userID, in)
	if err != nil {
		respondCareerError(c, err)
		return
	}
	c.JSON(http.StatusOK, out)
}

// DeleteJobSourceSettings godoc: DELETE /api/v1/job-source/settings
func (h *PracticeHandler) DeleteJobSourceSettings(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}
	if err := h.svc.DeleteJobSourceKey(c.Request.Context(), userID); err != nil {
		respondCareerError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
