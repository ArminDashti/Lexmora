package handler

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"net/http"
	"net/url"
	"strings"

	"github.com/ArminDashti/lexmora-api/internal/domain"
	"github.com/ArminDashti/lexmora-api/internal/service"
	"github.com/gin-gonic/gin"
)

type loginRequest struct {
	// Identifier: prefer Email, fall back to Username (legacy clients).
	Email    string `json:"email"`
	Username string `json:"username"`
	Password string `json:"password" binding:"required"`
}

// loginInfo captures the client IP (Gin resolves X-Forwarded-For only from
// trusted proxies — see TRUSTED_PROXIES in main) and the raw user-agent.
func loginInfo(c *gin.Context) service.LoginInfo {
	return service.LoginInfo{IPAddress: c.ClientIP(), UserAgent: c.Request.UserAgent()}
}

func (h *Handler) Login(c *gin.Context) {
	var req loginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, domain.APIError{Error: err.Error(), Code: "VALIDATION_ERROR"})
		return
	}

	identifier := req.Email
	if identifier == "" {
		identifier = req.Username
	}
	if identifier == "" {
		c.JSON(http.StatusBadRequest, domain.APIError{Error: "email is required", Code: "VALIDATION_ERROR"})
		return
	}

	resp, err := h.authService.Login(c.Request.Context(), identifier, req.Password, loginInfo(c))
	if err != nil {
		h.handleError(c, err)
		return
	}
	c.JSON(http.StatusOK, resp)
}

type registerRequest struct {
	Email     string `json:"email" binding:"required"`
	FirstName string `json:"first_name" binding:"required"`
	LastName  string `json:"last_name" binding:"required"`
	Password  string `json:"password" binding:"required"`
}

func (h *Handler) Register(c *gin.Context) {
	var req registerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, domain.APIError{Error: err.Error(), Code: "VALIDATION_ERROR"})
		return
	}
	resp, err := h.authService.Register(c.Request.Context(), service.RegisterParams{
		Email:     req.Email,
		FirstName: req.FirstName,
		LastName:  req.LastName,
		Password:  req.Password,
	}, loginInfo(c))
	if err != nil {
		h.handleError(c, err)
		return
	}
	c.JSON(http.StatusCreated, resp)
}

func (h *Handler) AuthProviders(c *gin.Context) {
	c.JSON(http.StatusOK, h.oauthService.Providers())
}

func (h *Handler) Me(c *gin.Context) {
	user, err := h.authService.CurrentUser(c.Request.Context(), c.GetString("user_id"))
	if err != nil {
		h.handleError(c, err)
		return
	}
	c.JSON(http.StatusOK, user)
}

const oauthStateCookie = "lexmora_oauth_state"

func (h *Handler) publicBaseURLFor(c *gin.Context) string {
	if h.publicBaseURL != "" {
		return h.publicBaseURL
	}
	scheme := "http"
	if c.Request.TLS != nil || strings.EqualFold(c.GetHeader("X-Forwarded-Proto"), "https") {
		scheme = "https"
	}
	return scheme + "://" + c.Request.Host
}

func (h *Handler) frontendURLFor(c *gin.Context) string {
	if h.frontendURL != "" {
		return h.frontendURL
	}
	return h.publicBaseURLFor(c)
}

func (h *Handler) oauthRedirectURI(c *gin.Context, provider string) string {
	return h.publicBaseURLFor(c) + "/api/v1/auth/oauth/" + provider + "/callback"
}

func (h *Handler) OAuthStart(c *gin.Context) {
	provider := c.Param("provider")
	if provider != domain.AuthProviderGoogle && provider != domain.AuthProviderMicrosoft {
		c.JSON(http.StatusNotFound, domain.APIError{Error: "unsupported oauth provider", Code: "NOT_FOUND"})
		return
	}
	stateBytes := make([]byte, 32)
	if _, err := rand.Read(stateBytes); err != nil {
		c.JSON(http.StatusInternalServerError, domain.APIError{Error: "could not start oauth sign-in", Code: "INTERNAL_ERROR"})
		return
	}
	state := hex.EncodeToString(stateBytes)
	url_, err := h.oauthService.AuthorizeURL(provider, h.oauthRedirectURI(c, provider), state)
	if err != nil {
		h.handleError(c, err)
		return
	}
	c.SetCookie(oauthStateCookie, state, 600, "/api/v1/auth/oauth", "", c.Request.TLS != nil, true)
	c.Redirect(http.StatusFound, url_)
}

func (h *Handler) OAuthCallback(c *gin.Context) {
	provider := c.Param("provider")
	frontend := h.frontendURLFor(c)
	fail := func() {
		c.Redirect(http.StatusFound, frontend+"/login?error=oauth_failed")
	}

	if provider != domain.AuthProviderGoogle && provider != domain.AuthProviderMicrosoft {
		fail()
		return
	}
	if c.Query("error") != "" || c.Query("code") == "" {
		fail()
		return
	}
	cookieState, err := c.Cookie(oauthStateCookie)
	c.SetCookie(oauthStateCookie, "", -1, "/api/v1/auth/oauth", "", c.Request.TLS != nil, true)
	queryState := c.Query("state")
	if err != nil || cookieState == "" || subtle.ConstantTimeCompare([]byte(cookieState), []byte(queryState)) != 1 {
		fail()
		return
	}

	info, err := h.oauthService.Exchange(c.Request.Context(), provider, c.Query("code"), h.oauthRedirectURI(c, provider))
	if err != nil {
		fail()
		return
	}
	resp, err := h.authService.LoginWithOAuth(c.Request.Context(), info, loginInfo(c))
	if err != nil {
		fail()
		return
	}

	// Hand the session to the SPA in the URL fragment (never sent to a server
	// or written to access logs); AuthCallbackView stores it and continues.
	frag := url.Values{
		"token":      {resp.Token},
		"user_id":    {resp.UserID},
		"username":   {resp.Username},
		"email":      {resp.Email},
		"first_name": {resp.FirstName},
		"last_name":  {resp.LastName},
		"role":       {resp.Role},
	}
	c.Redirect(http.StatusFound, frontend+"/auth/callback#"+frag.Encode())
}
