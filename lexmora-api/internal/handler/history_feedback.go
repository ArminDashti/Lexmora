package handler

import (
	"net/http"

	"github.com/ArminDashti/lexmora-api/internal/domain"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// optionalUserID returns the authenticated user from the JWT context, or
// nil when the claim is missing/unparseable (my_reaction = 0 then).
func optionalUserID(c *gin.Context) *uuid.UUID {
	id, err := uuid.Parse(c.GetString("user_id"))
	if err != nil {
		return nil
	}
	return &id
}

func currentUserID(c *gin.Context) (uuid.UUID, bool) {
	id := optionalUserID(c)
	if id == nil {
		c.JSON(http.StatusUnauthorized, domain.APIError{Error: "missing user identity", Code: "UNAUTHORIZED"})
		return uuid.Nil, false
	}
	return *id, true
}

type reactionRequest struct {
	Value int `json:"value"`
}

func (h *Handler) SetReaction(c *gin.Context) {
	historyID, ok := parseUUIDParam(c, "id")
	if !ok {
		return
	}
	userID, ok := currentUserID(c)
	if !ok {
		return
	}
	var req reactionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, domain.APIError{Error: err.Error(), Code: "VALIDATION_ERROR"})
		return
	}
	result, err := h.historyService.React(c.Request.Context(), historyID, userID, req.Value)
	if err != nil {
		h.handleError(c, err)
		return
	}
	c.JSON(http.StatusOK, result)
}
