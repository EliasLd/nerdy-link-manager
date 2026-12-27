package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/EliasLd/nerdy-link-manager/config"
	"github.com/EliasLd/nerdy-link-manager/internal/auth"
	"github.com/EliasLd/nerdy-link-manager/internal/db"
	"github.com/EliasLd/nerdy-link-manager/internal/handlers"
	"github.com/EliasLd/nerdy-link-manager/internal/middleware"
	"github.com/EliasLd/nerdy-link-manager/internal/repositories"
	"github.com/EliasLd/nerdy-link-manager/internal/router"
	"github.com/EliasLd/nerdy-link-manager/internal/services"
)

func main() {
	cfg := config.LoadConfig()

	if len(os.Args) > 1 && os.Args[1] == "backup" {
		runBackup(cfg)
		return
	}

	// An empty secret signs tokens with an empty HMAC key: anyone can forge
	// them, so refuse to start rather than serve a fake-auth API
	if strings.TrimSpace(cfg.JWTSecret) == "" {
		log.Fatal("[FATAL] JWT_SECRET is not set: refusing to start (tokens would be forgeable)")
	}
	if len(cfg.JWTSecret) < 16 {
		log.Println("[WARN] JWT_SECRET looks short; use a long random string")
	}

	database, err := db.New(cfg.DBPath)
	if err != nil {
		log.Fatalf("[ERROR] Database connection failed: %v", err)
	}
	defer database.DB.Close()

	if err := database.Migrate(cfg.MigrationsAutoApply); err != nil {
		log.Fatalf("[ERROR] Database migration failed: %v", err)
	}

	userRepo := repositories.NewUserRepository(database.DB)
	userService := services.NewUserService(userRepo)

	folderRepo := repositories.NewFolderRepository(database.DB)
	folderService := services.NewFolderService(folderRepo)

	linkRepo := repositories.NewLinkRepository(database.DB)
	linkService := services.NewLinkService(linkRepo, folderRepo)

	statsRepo := repositories.NewStatsRepository(database.DB)
	statsService := services.NewStatsService(statsRepo)

	jwtManager := auth.NewJWTManager(cfg.JWTSecret, time.Hour*3600)

	authHandler := handlers.NewAuthHandler(userService, jwtManager)
	folderHandler := handlers.NewFolderHandler(folderService)
	linkHandler := handlers.NewLinkHandler(linkService)
	statsHandler := handlers.NewStatsHandler(statsService)

	wallpaperService := services.NewWallpaperService(userRepo, cfg.DataDir)
	wallpaperHandler := handlers.NewWallpaperHandler(wallpaperService)

	bookmarksRepo := repositories.NewBookmarksRepository(database.DB)
	bookmarksService := services.NewBookmarksService(bookmarksRepo)
	bookmarksHandler := handlers.NewBookmarksHandler(bookmarksService)

	healthRepo := repositories.NewHealthRepository(database.DB)
	healthService := services.NewHealthService(healthRepo)
	healthHandler := handlers.NewHealthHandler(healthService)

	settingsRepo := repositories.NewSettingsRepository(database.DB)
	settingsService := services.NewSettingsService(settingsRepo)
	settingsHandler := handlers.NewSettingsHandler(settingsService)

	if cfg.HealthCheckInterval > 0 {
		go healthService.RunSweeps(context.Background(), cfg.HealthCheckInterval)
		log.Println("[INFO] Link health sweeps enabled, interval", cfg.HealthCheckInterval)
	}

	created, err := userService.BootstrapInitialUser(
		context.Background(),
		cfg.InitialAdminEmail,
		cfg.InitialAdminPassword,
	)
	if err != nil {
		log.Fatalf("[ERROR] Failed to bootstrap initial user: %v", err)
	}
	if created {
		log.Println("[INFO] Initial admin user created")
	} else {
		log.Println("[INFO] Initial admin bootstrap skipped")
	}

	authMiddleware := middleware.AuthMiddleware(*jwtManager)

	r := router.New(authHandler, linkHandler, folderHandler, statsHandler, wallpaperHandler, bookmarksHandler, healthHandler, settingsHandler, authMiddleware, cfg.CORSOrigins)

	log.Println("[INFO] Starting server on port", cfg.Port)
	log.Fatal(http.ListenAndServe(":"+cfg.Port, r))
}
