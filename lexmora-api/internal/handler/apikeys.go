package handler

import (
	"net/http"

	"github.com/ArminDashti/lexmora-api/internal/domain"
	"github.com/gin-gonic/gin"
)

type createApiKeyRequest struct {
	Name string `json:"name"`
}

// requirePasswordSession blocks API-key callers from managing keys: a key
// must not be able to mint or revoke keys (that would let a leaked key
// persist access after the owner revokes the original).
func requirePasswordSession(c *gin.Context) bool {
	if c.GetBool("api_key_auth") {
		c.JSON(http.StatusForbidden, domain.APIError{
			Error: "API keys cannot manage API keys; sign in with your password to create or revoke keys",
			Code:  "FORBIDDEN",
		})
		return false
	}
	return true
}

func (h *Handler) CreateApiKey(c *gin.Context) {
	if !requirePasswordSession(c) {
		return
	}
	var req createApiKeyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, domain.APIError{Error: err.Error(), Code: "VALIDATION_ERROR"})
		return
	}
	created, err := h.apiKeyService.Create(c.Request.Context(), actorID(c), req.Name)
	if err != nil {
		h.handleError(c, err)
		return
	}
	c.JSON(http.StatusCreated, created)
}

func (h *Handler) ListApiKeys(c *gin.Context) {
	if !requirePasswordSession(c) {
		return
	}
	keys, err := h.apiKeyService.List(c.Request.Context(), actorID(c))
	if err != nil {
		h.handleError(c, err)
		return
	}
	c.JSON(http.StatusOK, keys)
}

func (h *Handler) RevokeApiKey(c *gin.Context) {
	if !requirePasswordSession(c) {
		return
	}
	keyID, ok := parseUUIDParam(c, "id")
	if !ok {
		return
	}
	if err := h.apiKeyService.Revoke(c.Request.Context(), actorID(c), keyID); err != nil {
		h.handleError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
