package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/ArminDashti/lexmora-api/internal/config"
	"github.com/ArminDashti/lexmora-api/internal/db"
	"github.com/ArminDashti/lexmora-api/internal/handler"
	"github.com/ArminDashti/lexmora-api/internal/middleware"
	"github.com/ArminDashti/lexmora-api/internal/repository"
	"github.com/ArminDashti/lexmora-api/internal/service"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func splitTrustedProxies(raw string) []string {
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	if err := db.RunMigrations(cfg.DatabasePath); err != nil {
		log.Fatalf("migrations: %v", err)
	}

	ctx := context.Background()
	sqlDB, err := db.Open(cfg.DatabasePath)
	if err != nil {
		log.Fatalf("database: %v", err)
	}
	defer sqlDB.Close()

	userRepo := repository.NewUserRepository(sqlDB)
	apiKeyRepo := repository.NewApiKeyRepository(sqlDB)
	settingsRepo := repository.NewSettingsRepository(sqlDB)
	historyRepo := repository.NewHistoryRepository(sqlDB)
	instructionRepo := repository.NewInstructionRepository(sqlDB)

	authService := service.NewAuthService(userRepo, cfg.JWTSecret)
	settingsService := service.NewSettingsService(settingsRepo)
	instructionService := service.NewInstructionService(instructionRepo)
	openRouter, err := service.NewOpenRouterClient("", cfg.OpenRouterHTTPProxy)
	if err != nil {
		log.Fatalf("openrouter client: %v", err)
	}
	gemini, err := service.NewGeminiClient("", cfg.OpenRouterHTTPProxy)
	if err != nil {
		log.Fatalf("gemini client: %v", err)
	}
	openCodeGo, err := service.NewOpenCodeGoClient("", cfg.OpenRouterHTTPProxy)
	if err != nil {
		log.Fatalf("opencode go client: %v", err)
	}
	transformService := service.NewTransformService(historyRepo, settingsService, instructionService, openRouter, gemini, openCodeGo)
	historyService := service.NewHistoryService(historyRepo)
	statsService := service.NewStatsService(historyRepo)
	quizService := service.NewQuizService(historyRepo)
	userService := service.NewUserService(userRepo)
	apiKeyService := service.NewApiKeyService(userRepo, apiKeyRepo)
	oauthService := service.NewOAuthService(cfg.GoogleClientID, cfg.GoogleClientSecret, cfg.MicrosoftClientID, cfg.MicrosoftClientSecret, cfg.MicrosoftTenant)

	if err := authService.EnsureAdminUser(ctx, service.AdminSeed{
		Email: cfg.AdminEmail, FirstName: cfg.AdminFirstName, LastName: cfg.AdminLastName, Password: cfg.AdminPassword,
	}); err != nil {
		log.Fatalf("admin user: %v", err)
	}
	if err := instructionService.EnsureDefaults(ctx); err != nil {
		log.Fatalf("instructions: %v", err)
	}

	h := handler.New(authService, transformService, historyService, statsService, settingsService, instructionService, quizService, userService, apiKeyService, oauthService, cfg.FrontendURL, cfg.PublicBaseURL, openRouter, openCodeGo)

	router := gin.Default()
	switch {
	case strings.EqualFold(cfg.TrustedProxies, "none"):
		// Never trust forwarding headers: ClientIP() is always the TCP peer.
		if err := router.SetTrustedProxies(nil); err != nil {
			log.Fatalf("trusted proxies: %v", err)
		}
	case cfg.TrustedProxies != "":
		if err := router.SetTrustedProxies(splitTrustedProxies(cfg.TrustedProxies)); err != nil {
			log.Fatalf("trusted proxies: %v", err)
		}
	}
	// Empty TRUSTED_PROXIES keeps Gin's trust-all default (see config docs).
	router.Use(cors.New(cors.Config{
		AllowOrigins:     cfg.CorsOrigins,
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Authorization", "Content-Type", "X-API-Key"},
		AllowCredentials: true,
	}))

	router.GET("/api/v1/health", h.Health)
	router.POST("/api/v1/auth/login", h.Login)
	router.POST("/api/v1/auth/register", h.Register)
	router.GET("/api/v1/auth/providers", h.AuthProviders)
	router.GET("/api/v1/auth/oauth/:provider", h.OAuthStart)
	router.GET("/api/v1/auth/oauth/:provider/callback", h.OAuthCallback)

	api := router.Group("/api/v1")
	api.Use(middleware.BearerAuth(authService, apiKeyService))
	{
		api.GET("/auth/me", h.Me)
		api.POST("/auth/api-keys", h.CreateApiKey)
		api.GET("/auth/api-keys", h.ListApiKeys)
		api.DELETE("/auth/api-keys/:id", h.RevokeApiKey)
		api.POST("/transform", h.Transform)
		api.GET("/transform/options", h.GetTransformOptions)
		api.GET("/history", h.ListHistory)
		api.GET("/history/:id", h.GetHistory)
		api.DELETE("/history/:id", h.DeleteHistory)
		api.PUT("/history/:id/reaction", h.SetReaction)
		api.POST("/quiz", h.CreateQuiz)
		api.GET("/stats", h.GetStats)

		instructions := api.Group("/instructions")
		instructions.Use(middleware.RequireAdmin(authService))
		{
			instructions.GET("", h.ListInstructions)
			instructions.POST("", h.CreateInstruction)
			instructions.GET("/:key", h.GetInstruction)
			instructions.PUT("/:key", h.PutInstruction)
		}

		users := api.Group("/users")
		users.Use(middleware.RequireAdmin(authService))
		{
			users.GET("", h.ListUsers)
			users.POST("", h.CreateUser)
			users.PATCH("/:id", h.UpdateUser)
			users.POST("/:id/password", h.ResetUserPassword)
			users.GET("/:id/login-history", h.ListUserLoginHistory)
		}

		settings := api.Group("/settings")
		settings.Use(middleware.RequireAdmin(authService))
		{
			settings.GET("", h.GetSettings)
			settings.PATCH("", h.PatchSettings)
			settings.DELETE("/data", h.ClearData)
			settings.GET("/models", h.SearchModels)
			settings.GET("/credits", h.GetCredits)
		}
	}

	if cfg.StaticDir != "" {
		if _, err := os.Stat(cfg.StaticDir); err == nil {
			router.Static("/assets", cfg.StaticDir+"/assets")
			router.NoRoute(func(c *gin.Context) {
				if len(c.Request.URL.Path) >= 4 && c.Request.URL.Path[:4] == "/api" {
					c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
					return
				}
				c.File(cfg.StaticDir + "/index.html")
			})
		}
	}

	srv := &http.Server{
		Addr:    "0.0.0.0:" + cfg.Port,
		Handler: router,
	}

	go func() {
		log.Printf("server listening on :%s", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Fatalf("shutdown: %v", err)
	}
}
