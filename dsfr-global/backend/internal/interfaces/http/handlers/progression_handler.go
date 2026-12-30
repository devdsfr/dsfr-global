package handlers

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/dsfr-global/backend/internal/application/practice"
	"github.com/dsfr-global/backend/internal/domain/career"
)

func validModule(c *gin.Context) (string, bool) {
	m := c.Param("module")
	if !career.ValidProgressModule(m) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid module"})
		return "", false
	}
	return m, true
}

// GET /api/v1/progression — level and requirements of every module.
func (h *PracticeHandler) Progression(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}
	out, err := h.svc.Progression(c.Request.Context(), userID)
	if err != nil {
		respondCareerError(c, err)
		return
	}
	c.JSON(http.StatusOK, out)
}

// GET /api/v1/progression/:module
func (h *PracticeHandler) ModuleProgression(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}
	module, ok := validModule(c)
	if !ok {
		return
	}
	out, err := h.svc.ModuleProgression(c.Request.Context(), userID, module)
	if err != nil {
		respondCareerError(c, err)
		return
	}
	c.JSON(http.StatusOK, out)
}

// PUT /api/v1/progression/:module/level — choose any unlocked level.
func (h *PracticeHandler) SetModuleLevel(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}
	module, ok := validModule(c)
	if !ok {
		return
	}
	var in practice.SetLevelInput
	if !bind(c, &in) {
		return
	}
	out, err := h.svc.SetModuleLevel(c.Request.Context(), userID, module, in)
	var locked *practice.LevelLockedError
	if errors.As(err, &locked) {
		c.JSON(http.StatusConflict, gin.H{"error": locked.Msg})
		return
	}
	if err != nil {
		respondCareerError(c, err)
		return
	}
	c.JSON(http.StatusOK, out)
}

// GET /api/v1/progression/:module/history?tz=America/Sao_Paulo&days=90
func (h *PracticeHandler) FlowHistory(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}
	module, ok := validModule(c)
	if !ok {
		return
	}
	days, _ := strconv.Atoi(c.Query("days"))
	out, err := h.svc.FlowHistory(c.Request.Context(), userID, module, c.Query("tz"), days)
	if err != nil {
		respondCareerError(c, err)
		return
	}
	c.JSON(http.StatusOK, out)
}
