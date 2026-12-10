package service

import (
	"errors"
	"testing"

	"github.com/ArminDashti/lexmora-api/internal/domain"
)

func TestParseGoogleUserInfo(t *testing.T) {
	info, err := parseGoogleUserInfo([]byte(`{"sub":"123","email":"Person@Gmail.com","email_verified":true,"given_name":"Armin","family_name":"Dashti"}`))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if info.Provider != domain.AuthProviderGoogle || info.Subject != "123" || info.Email != "Person@Gmail.com" || !info.EmailVerified {
		t.Fatalf("unexpected info: %+v", info)
	}
	if info.FirstName != "Armin" || info.LastName != "Dashti" {
		t.Fatalf("name = %q %q", info.FirstName, info.LastName)
	}

	if _, err := parseGoogleUserInfo([]byte(`{"sub":"1","email":"a@b.com","email_verified":false}`)); !errors.Is(err, ErrOAuthEmailNotVerified) {
		t.Fatalf("unverified email: got %v", err)
	}
}

func TestParseMicrosoftUserInfo(t *testing.T) {
	// Personal accounts often have mail=null; the UPN is the sign-in email.
	info, err := parseMicrosoftUserInfo([]byte(`{"id":"abc","mail":null,"userPrincipalName":"person@outlook.com","givenName":"Sara","surname":"Karimi"}`))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if info.Provider != domain.AuthProviderMicrosoft || info.Subject != "abc" || info.Email != "person@outlook.com" {
		t.Fatalf("unexpected info: %+v", info)
	}
	if info.FirstName != "Sara" || info.LastName != "Karimi" {
		t.Fatalf("name = %q %q", info.FirstName, info.LastName)
	}

	info, err = parseMicrosoftUserInfo([]byte(`{"id":"x","mail":"work@corp.com","userPrincipalName":"work@corp.local","displayName":"John Smith Jr"}`))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if info.Email != "work@corp.com" || info.FirstName != "John" || info.LastName != "Smith Jr" {
		t.Fatalf("unexpected info: %+v", info)
	}
}

func TestOAuthServiceProvidersAndAuthorizeURL(t *testing.T) {
	s := NewOAuthService("", "", "", "", "")
	if p := s.Providers(); !p.Email || p.Google || p.Microsoft {
		t.Fatalf("providers = %+v", p)
	}
	if _, err := s.AuthorizeURL(domain.AuthProviderGoogle, "http://localhost/cb", "s"); !errors.Is(err, ErrOAuthNotConfigured) {
		t.Fatalf("expected not configured, got %v", err)
	}

	s = NewOAuthService("gid", "gsecret", "mid", "msecret", "")
	url_, err := s.AuthorizeURL(domain.AuthProviderMicrosoft, "https://x.test/api/v1/auth/oauth/microsoft/callback", "state1")
	if err != nil {
		t.Fatalf("authorize url: %v", err)
	}
	if s.microsoft.tenant != "common" {
		t.Fatalf("tenant = %q", s.microsoft.tenant)
	}
	for _, want := range []string{"login.microsoftonline.com/common/oauth2/v2.0/authorize", "client_id=mid", "state=state1", "User.Read"} {
		if !contains(url_, want) {
			t.Fatalf("url %q missing %q", url_, want)
		}
	}
}

func contains(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}
