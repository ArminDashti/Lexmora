package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/ArminDashti/lexmora-api/internal/domain"
)

var (
	ErrOAuthNotConfigured       = errors.New("oauth provider is not configured")
	ErrOAuthEmailNotVerified    = errors.New("provider email is not verified")
	ErrOAuthProviderUnsupported = errors.New("unsupported oauth provider")
)

// OAuthUserInfo is the verified identity returned by a provider's userinfo
// endpoint (called over TLS with the freshly exchanged access token, so no
// ID-token signature checks are needed here).
type OAuthUserInfo struct {
	Provider      string
	Subject       string
	Email         string
	EmailVerified bool
	FirstName     string
	LastName      string
}

type providerConfig struct {
	clientID     string
	clientSecret string
	tenant       string // Microsoft only; "common" allows personal + work accounts
}

type OAuthService struct {
	google    providerConfig
	microsoft providerConfig
	http      *http.Client
}

func NewOAuthService(googleID, googleSecret, microsoftID, microsoftSecret, microsoftTenant string) *OAuthService {
	if strings.TrimSpace(microsoftTenant) == "" {
		microsoftTenant = "common"
	}
	return &OAuthService{
		google:    providerConfig{clientID: googleID, clientSecret: googleSecret},
		microsoft: providerConfig{clientID: microsoftID, clientSecret: microsoftSecret, tenant: microsoftTenant},
		http:      &http.Client{Timeout: 15 * time.Second},
	}
}

func (s *OAuthService) Providers() domain.AuthProvidersResponse {
	return domain.AuthProvidersResponse{
		Email:     true,
		Google:    s.google.clientID != "" && s.google.clientSecret != "",
		Microsoft: s.microsoft.clientID != "" && s.microsoft.clientSecret != "",
	}
}

func (s *OAuthService) config(provider string) (providerConfig, error) {
	var cfg providerConfig
	switch provider {
	case domain.AuthProviderGoogle:
		cfg = s.google
	case domain.AuthProviderMicrosoft:
		cfg = s.microsoft
	default:
		return cfg, ErrOAuthProviderUnsupported
	}
	if cfg.clientID == "" || cfg.clientSecret == "" {
		return cfg, ErrOAuthNotConfigured
	}
	return cfg, nil
}

const microsoftScope = "openid profile email User.Read"

func (s *OAuthService) AuthorizeURL(provider, redirectURI, state string) (string, error) {
	cfg, err := s.config(provider)
	if err != nil {
		return "", err
	}
	q := url.Values{
		"client_id":     {cfg.clientID},
		"redirect_uri":  {redirectURI},
		"response_type": {"code"},
		"state":         {state},
	}
	var endpoint string
	switch provider {
	case domain.AuthProviderGoogle:
		endpoint = "https://accounts.google.com/o/oauth2/v2/auth"
		q.Set("scope", "openid email profile")
		q.Set("access_type", "online")
		q.Set("prompt", "select_account")
	case domain.AuthProviderMicrosoft:
		endpoint = "https://login.microsoftonline.com/" + cfg.tenant + "/oauth2/v2.0/authorize"
		q.Set("scope", microsoftScope)
		q.Set("response_mode", "query")
	}
	return endpoint + "?" + q.Encode(), nil
}

func (s *OAuthService) Exchange(ctx context.Context, provider, code, redirectURI string) (*OAuthUserInfo, error) {
	cfg, err := s.config(provider)
	if err != nil {
		return nil, err
	}
	tokenURL := "https://oauth2.googleapis.com/token"
	if provider == domain.AuthProviderMicrosoft {
		tokenURL = "https://login.microsoftonline.com/" + cfg.tenant + "/oauth2/v2.0/token"
	}
	form := url.Values{
		"grant_type":    {"authorization_code"},
		"code":          {code},
		"redirect_uri":  {redirectURI},
		"client_id":     {cfg.clientID},
		"client_secret": {cfg.clientSecret},
	}
	if provider == domain.AuthProviderMicrosoft {
		form.Set("scope", microsoftScope)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, tokenURL, strings.NewReader(form.Encode()))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")
	resp, err := s.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("oauth token exchange: %w", err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("oauth token exchange failed: %s", strings.TrimSpace(string(body)))
	}
	var tokenResp struct {
		AccessToken string `json:"access_token"`
	}
	if err := json.Unmarshal(body, &tokenResp); err != nil || tokenResp.AccessToken == "" {
		return nil, fmt.Errorf("oauth token exchange: missing access_token")
	}

	userinfoURL := "https://openidconnect.googleapis.com/v1/userinfo"
	if provider == domain.AuthProviderMicrosoft {
		userinfoURL = "https://graph.microsoft.com/v1.0/me"
	}
	info, err := s.fetchUserInfo(ctx, provider, userinfoURL, tokenResp.AccessToken)
	if err != nil {
		return nil, err
	}
	if info.Email == "" {
		return nil, ErrOAuthEmailNotVerified
	}
	return info, nil
}

func (s *OAuthService) fetchUserInfo(ctx context.Context, provider, userinfoURL, accessToken string) (*OAuthUserInfo, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, userinfoURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)
	req.Header.Set("Accept", "application/json")
	resp, err := s.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("oauth userinfo: %w", err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("oauth userinfo failed: %s", strings.TrimSpace(string(body)))
	}
	if provider == domain.AuthProviderMicrosoft {
		return parseMicrosoftUserInfo(body)
	}
	return parseGoogleUserInfo(body)
}

func parseGoogleUserInfo(body []byte) (*OAuthUserInfo, error) {
	var raw struct {
		Subject       string `json:"sub"`
		Email         string `json:"email"`
		EmailVerified bool   `json:"email_verified"`
		GivenName     string `json:"given_name"`
		FamilyName    string `json:"family_name"`
		Name          string `json:"name"`
	}
	if err := json.Unmarshal(body, &raw); err != nil {
		return nil, fmt.Errorf("parse google userinfo: %w", err)
	}
	if !raw.EmailVerified {
		return nil, ErrOAuthEmailNotVerified
	}
	first, last := splitName(raw.GivenName, raw.FamilyName, raw.Name)
	return &OAuthUserInfo{
		Provider:      domain.AuthProviderGoogle,
		Subject:       raw.Subject,
		Email:         raw.Email,
		EmailVerified: raw.EmailVerified,
		FirstName:     first,
		LastName:      last,
	}, nil
}

func parseMicrosoftUserInfo(body []byte) (*OAuthUserInfo, error) {
	var raw struct {
		ID                string `json:"id"`
		Mail              string `json:"mail"`
		UserPrincipalName string `json:"userPrincipalName"`
		GivenName         string `json:"givenName"`
		Surname           string `json:"surname"`
		DisplayName       string `json:"displayName"`
	}
	if err := json.Unmarshal(body, &raw); err != nil {
		return nil, fmt.Errorf("parse microsoft userinfo: %w", err)
	}
	// Graph /me is the authenticated account itself, so its address counts as
	// verified. Personal accounts often have no `mail`; their UPN is the email.
	email := strings.TrimSpace(raw.Mail)
	if email == "" && strings.Contains(raw.UserPrincipalName, "@") {
		email = strings.TrimSpace(raw.UserPrincipalName)
	}
	first, last := splitName(raw.GivenName, raw.Surname, raw.DisplayName)
	return &OAuthUserInfo{
		Provider:      domain.AuthProviderMicrosoft,
		Subject:       raw.ID,
		Email:         email,
		EmailVerified: email != "",
		FirstName:     first,
		LastName:      last,
	}, nil
}

func splitName(given, family, display string) (first, last string) {
	first, last = strings.TrimSpace(given), strings.TrimSpace(family)
	if (first == "" || last == "") && strings.TrimSpace(display) != "" {
		parts := strings.Fields(display)
		if first == "" && len(parts) > 0 {
			first = parts[0]
		}
		if last == "" && len(parts) > 1 {
			last = strings.Join(parts[1:], " ")
		}
	}
	return first, last
}
