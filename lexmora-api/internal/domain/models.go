package domain

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

const (
	RoleAdmin = "admin"
	RoleUser  = "user"
)

const (
	AuthProviderPassword  = "password"
	AuthProviderGoogle    = "google"
	AuthProviderMicrosoft = "microsoft"
)

type User struct {
	ID            uuid.UUID  `json:"id"`
	Username      string     `json:"username"`
	Email         string     `json:"email"`
	FirstName     string     `json:"first_name"`
	LastName      string     `json:"last_name"`
	Role          string     `json:"role"`
	IsActive      bool       `json:"is_active"`
	AuthProvider  string     `json:"auth_provider"`
	OAuthSubject  string     `json:"-"`
	EmailVerified bool       `json:"email_verified"`
	PasswordHash  string     `json:"-"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
	LastLoginAt   *time.Time `json:"last_login_at,omitempty"`
	// Snapshot of the most recent successful sign-in.
	LastLoginIP        string `json:"last_login_ip,omitempty"`
	LastLoginUserAgent string `json:"last_login_user_agent,omitempty"`
	LoginCount         int    `json:"login_count"`
}

// ApiKeyTokenPrefix marks a personal API key presented as a Bearer or
// X-API-Key credential. JWTs never carry it, so auth can dispatch on it.
const ApiKeyTokenPrefix = "lx_"

// ApiKey is a per-user API key. KeyHash is never populated on values
// returned to handlers/clients — only the exact token's SHA-256 is stored.
type ApiKey struct {
	ID         uuid.UUID  `json:"id"`
	UserID     uuid.UUID  `json:"user_id"`
	Name       string     `json:"name"`
	KeyPrefix  string     `json:"key_prefix"`
	LastUsedAt *time.Time `json:"last_used_at,omitempty"`
	CreatedAt  time.Time  `json:"created_at"`
}

// CreatedApiKey is returned once, at creation, with the plaintext token.
type CreatedApiKey struct {
	ApiKey
	Key string `json:"key"`
}

// UserLoginRecord is one row of the login audit trail: a successful
// sign-in or a failed password attempt against a known account.
type UserLoginRecord struct {
	ID           uuid.UUID  `json:"id"`
	UserID       *uuid.UUID `json:"user_id,omitempty"`
	IPAddress    string     `json:"ip_address"`
	UserAgent    string     `json:"user_agent"`
	AuthProvider string     `json:"auth_provider"`
	Successful   bool       `json:"successful"`
	CreatedAt    time.Time  `json:"created_at"`
}

func (u *User) DisplayName() string {
	name := ""
	if u.FirstName != "" || u.LastName != "" {
		name = u.FirstName + " " + u.LastName
	} else {
		name = u.Username
	}
	return name
}

type AppSettings struct {
	OpenRouterAPIKey string    `json:"openrouter_api_key"`
	GeminiAPIKey     string    `json:"gemini_api_key"`
	OpenCodeGoAPIKey string    `json:"opencode_go_api_key"`
	APIProvider      string    `json:"api_provider"`
	ModelName        string    `json:"model_name"`
	UpdatedAt        time.Time `json:"updated_at"`
}

type Instruction struct {
	Key       string    `json:"key"`
	Content   string    `json:"content"`
	UpdatedAt time.Time `json:"updated_at"`
}

type HistoryType string

const (
	HistoryTypeSimplify  HistoryType = "simplify"
	HistoryTypeEnFa      HistoryType = "en_fa"
	HistoryTypeFaEn      HistoryType = "fa_en"
	HistoryTypeTermEn    HistoryType = "term_en"
	HistoryTypeTermFa    HistoryType = "term_fa"
	HistoryTypeRefine    HistoryType = "refine"
	HistoryTypeSymptoms  HistoryType = "symptoms"
	HistoryTypeCompareEn HistoryType = "compare_en"
	HistoryTypeCompareFa HistoryType = "compare_fa"
	HistoryTypeGrammarEn HistoryType = "grammar_en"
	HistoryTypeGrammarFa HistoryType = "grammar_fa"
)

func (t HistoryType) DisplayName() string {
	switch t {
	case HistoryTypeSimplify:
		return "Simplify"
	case HistoryTypeEnFa:
		return "English-Persian"
	case HistoryTypeFaEn:
		return "Persian-English"
	case HistoryTypeTermEn:
		return "Term English"
	case HistoryTypeTermFa:
		return "Term Persian"
	case HistoryTypeRefine:
		return "Refine"
	case HistoryTypeSymptoms:
		return "Symptoms"
	case HistoryTypeCompareEn:
		return "Compare English"
	case HistoryTypeCompareFa:
		return "Compare Persian"
	case HistoryTypeGrammarEn:
		return "Grammar English"
	case HistoryTypeGrammarFa:
		return "Grammar Persian"
	default:
		return string(t)
	}
}

// Reaction values stored on a history entry by a user.
const (
	ReactionDislike = -1
	ReactionNone    = 0
	ReactionLike    = 1
)

type HistoryRecord struct {
	ID             uuid.UUID       `json:"id"`
	UserID         *uuid.UUID      `json:"user_id,omitempty"`
	Type           HistoryType     `json:"type"`
	TypeDisplay    string          `json:"type_display"`
	Mode           string          `json:"mode"`
	InputText      string          `json:"input_text"`
	ResultText     string          `json:"result_text"`
	Model          string          `json:"model"`
	InstructionKey string          `json:"instruction_key"`
	Metadata       json.RawMessage `json:"metadata,omitempty"`
	CreatedAt      time.Time       `json:"created_at"`
	FormattedDate  string          `json:"formatted_date"`
	QuizShownCount int             `json:"-"`
	Likes          int             `json:"likes"`
	Dislikes       int             `json:"dislikes"`
	MyReaction     int             `json:"my_reaction"`
}

// ReactionResult is the authoritative like/dislike state after a vote.
type ReactionResult struct {
	Likes      int `json:"likes"`
	Dislikes   int `json:"dislikes"`
	MyReaction int `json:"my_reaction"`
}

type StatsBucket struct {
	Simplify int `json:"simplify"`
	EnFa     int `json:"en_fa"`
	FaEn     int `json:"fa_en"`
	Term     int `json:"term"`
	Refine   int `json:"refine"`
	Symptoms int `json:"symptoms"`
	Compare  int `json:"compare"`
	Grammar  int `json:"grammar"`
	Total    int `json:"total"`
}

type HistoryListPage struct {
	Items  []HistoryRecord `json:"items"`
	Total  int             `json:"total"`
	Limit  int             `json:"limit"`
	Offset int             `json:"offset"`
}

type StatsResponse struct {
	Today     StatsBucket `json:"today"`
	Yesterday StatsBucket `json:"yesterday"`
	Week      StatsBucket `json:"week"`
	Month     StatsBucket `json:"month"`
	AllTime   StatsBucket `json:"all_time"`
}

type TransformResult struct {
	ID             uuid.UUID   `json:"id"`
	Type           HistoryType `json:"type"`
	TypeDisplay    string      `json:"type_display"`
	InputText      string      `json:"input_text"`
	ResultText     string      `json:"result_text"`
	Model          string      `json:"model"`
	InstructionKey string      `json:"instruction_key"`
	CreatedAt      time.Time   `json:"created_at"`
	FormattedDate  string      `json:"formatted_date"`
	Likes          int         `json:"likes"`
	Dislikes       int         `json:"dislikes"`
	MyReaction     int         `json:"my_reaction"`
}

type APIError struct {
	Error string `json:"error"`
	Code  string `json:"code"`
}

type LoginResponse struct {
	Token     string `json:"token"`
	UserID    string `json:"user_id"`
	Username  string `json:"username"`
	Email     string `json:"email"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Role      string `json:"role"`
	IsActive  bool   `json:"is_active"`
}

// AuthProvidersResponse tells the login page which sign-in methods to offer.
type AuthProvidersResponse struct {
	Email     bool `json:"email"`
	Google    bool `json:"google"`
	Microsoft bool `json:"microsoft"`
}

// ScientificTopics are required extras when mode is scientific.
var ScientificTopics = []string{
	"general",
	"aerospace",
	"biology",
	"chemistry",
	"physics",
	"medicine",
	"computer-science",
	"mathematics",
	"earth-science",
}

var InstructionKeys = buildInstructionKeys()

func buildInstructionKeys() []string {
	keys := []string{
		"translate-english-persian-general",
		"translate-english-persian-movie",
		"translate-english-persian-formal",
		"translate-english-persian-music",
	}
	for _, t := range ScientificTopics {
		keys = append(keys, "translate-english-persian-scientific-"+t)
	}
	keys = append(keys,
		"translate-persian-english-general",
		"translate-persian-english-formal",
	)
	for _, t := range ScientificTopics {
		keys = append(keys, "translate-persian-english-scientific-"+t)
	}
	keys = append(keys,
		"simplify-english-english",
		"refine-english-english-everyday",
		"refine-english-english-formal",
		"refine-english-english-slang",
		"symptoms-english-english",
		"term-english-english-everyday",
		"term-english-english-formal",
		"term-english-english-slang",
		"compare-english-english",
		"compare-persian-persian",
		"grammar-english-english",
		"grammar-persian-persian",
	)
	return keys
}

// OldInstructionKeyMigrations maps legacy keys to the new naming scheme.
var OldInstructionKeyMigrations = map[string]string{
	"en-to-fa-general":    "translate-english-persian-general",
	"en-to-fa-movie":      "translate-english-persian-movie",
	"en-to-fa-formal":     "translate-english-persian-formal",
	"en-to-fa-scientific": "translate-english-persian-scientific-general",
	"en-to-fa-music":      "translate-english-persian-music",
	"fa-to-en-general":    "translate-persian-english-general",
	"fa-to-en-formal":     "translate-persian-english-formal",
	"fa-to-en-scientific": "translate-persian-english-scientific-general",
	"simplify-en":         "simplify-english-english",
	"refine-to-everyday":  "refine-english-english-everyday",
	"refine-to-formal":    "refine-english-english-formal",
	"refine-to-slang":     "refine-english-english-slang",
	"symptoms":            "symptoms-english-english",
	"term-for-everyday":   "term-english-english-everyday",
	"term-for-formal":     "term-english-english-formal",
	"term-for-slang":      "term-english-english-slang",
	"compare-en":          "compare-english-english",
	"compare-fa":          "compare-persian-persian",
	"grammar-en":          "grammar-english-english",
	"grammar-fa":          "grammar-persian-persian",
}

func FormatDateTime(t time.Time) string {
	return t.Format("2006:01:02 15:04")
}
