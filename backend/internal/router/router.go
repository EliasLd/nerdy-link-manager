package router

import (
	"net/http"
	"os"
	"strings"

	"github.com/EliasLd/nerdy-link-manager/internal/handlers"
	"github.com/EliasLd/nerdy-link-manager/internal/middleware"
)

func New(
	authHandler *handlers.AuthHandler,
	linkHandler *handlers.LinkHandler,
	folderHandler *handlers.FolderHandler,
	statsHandler *handlers.StatsHandler,
	wallpaperHandler *handlers.WallpaperHandler,
	bookmarksHandler *handlers.BookmarksHandler,
	healthHandler *handlers.HealthHandler,
	settingsHandler *handlers.SettingsHandler,
	authMiddleware func(http.Handler) http.Handler,
	corsOrigins []string,
) http.Handler {
	mux := http.NewServeMux()

	// Public routes
	mux.HandleFunc("/health", handlers.HealthCheck)
	mux.HandleFunc("POST /api/login", authHandler.Login)

	// Protected auth routes
	mux.Handle("POST /api/register", authMiddleware(http.HandlerFunc(authHandler.Register)))
	mux.Handle("POST /api/change-password", authMiddleware(http.HandlerFunc(authHandler.ChangePassword)))

	// link routes (protected)
	mux.Handle("/api/links", authMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			linkHandler.GetAllLinks(w, r)
		case http.MethodPost:
			linkHandler.CreateLink(w, r)
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	})))

	// link detail routes: /links/{id}
	mux.Handle("/api/links/", authMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// POST /links/check
		if r.URL.Path == "/api/links/check" {
			if r.Method == http.MethodPost {
				healthHandler.CheckLinks(w, r)
			} else {
				http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			}
			return
		}

		// POST /links/bulk
		if r.URL.Path == "/api/links/bulk" {
			if r.Method == http.MethodPost {
				linkHandler.BulkLinks(w, r)
			} else {
				http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			}
			return
		}

		// POST /links/import
		if r.URL.Path == "/api/links/import" {
			if r.Method == http.MethodPost {
				bookmarksHandler.Import(w, r)
			} else {
				http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			}
			return
		}

		// PUT /links/reorder
		if r.URL.Path == "/api/links/reorder" {
			if r.Method == http.MethodPut {
				linkHandler.ReorderLinks(w, r)
			} else {
				http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			}
			return
		}

		// /links/{id}/click
		if strings.HasSuffix(r.URL.Path, "/click") {
			if r.Method == http.MethodPost {
				linkHandler.TrackClick(w, r)
			} else {
				http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			}
			return
		}

		// /links/{id}
		switch r.Method {
		case http.MethodGet:
			linkHandler.GetLink(w, r)
		case http.MethodPut:
			linkHandler.UpdateLink(w, r)
		case http.MethodDelete:
			linkHandler.DeleteLink(w, r)
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	})))

	mux.Handle("/api/folders", authMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			folderHandler.GetFolders(w, r)
		case http.MethodPost:
			folderHandler.CreateFolder(w, r)
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	})))

	mux.Handle("/api/folders/", authMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { // PUT /folders/reorder
		if r.URL.Path == "/api/folders/reorder" {
			if r.Method == http.MethodPut {
				folderHandler.ReorderFolders(w, r)
			} else {
				http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			}
			return
		}

		switch r.Method {
		case http.MethodPut:
			folderHandler.UpdateFolder(w, r)
		case http.MethodDelete:
			folderHandler.DeleteFolder(w, r)
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	})))

	// stats routes (protected)
	mux.Handle("GET /api/stats", authMiddleware(http.HandlerFunc(statsHandler.GetStats)))

	// wallpaper routes (protected): upload replaces, get serves, delete clears
	mux.Handle("/api/wallpaper", authMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			wallpaperHandler.Get(w, r)
		case http.MethodPut:
			wallpaperHandler.Put(w, r)
		case http.MethodDelete:
			wallpaperHandler.Delete(w, r)
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	})))

	// bookmark export routes (protected): two download flavors
	mux.Handle("/api/export/", authMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		switch r.URL.Path {
		case "/api/export/bookmarks.html":
			bookmarksHandler.ExportHTML(w, r)
		case "/api/export/bookmarks.json":
			bookmarksHandler.ExportJSON(w, r)
		default:
			http.Error(w, "not found", http.StatusNotFound)
		}
	})))

	// settings routes (protected): read all, save one key at a time
	mux.Handle("/api/settings", authMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			settingsHandler.GetAll(w, r)
		} else {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	})))

	mux.Handle("/api/settings/", authMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPut {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		key := strings.TrimPrefix(r.URL.Path, "/api/settings/")
		settingsHandler.Set(w, r, key)
	})))

	if os.Getenv("ENABLE_DEPLOYMENT_ENDPOINT") == "true" {
		mux.HandleFunc("/deploy", handlers.DeployHandler)
	}

	// Global CORS middleware: permissive wildcard by default, or an
	// explicit origin list when configured
	return middleware.CORS(corsOrigins, mux)
}
