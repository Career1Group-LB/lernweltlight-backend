package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/lernwelt/mock-server/internal/handlers"
	"github.com/lernwelt/mock-server/internal/middleware"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "3000" // Muss mit dem Frontend-Fallback übereinstimmen (client.ts)
	}

	mux := http.NewServeMux()

	// ─── AUTH ────────────────────────────────────────────────────────────────
	mux.HandleFunc("/api/v1/auth/login", handlers.Login)
	mux.HandleFunc("/api/v1/auth/refresh", handlers.Refresh)
	mux.HandleFunc("/api/v1/auth/logout", middleware.RequireAuth(handlers.Logout))

	// ─── CONFIG ──────────────────────────────────────────────────────────────
	mux.HandleFunc("/api/v1/config", middleware.RequireAuth(handlers.Config))

	// ─── COURSES ─────────────────────────────────────────────────────────────
	// Reihenfolge ist wichtig: spezifischere Route zuerst registrieren.
	// /api/v1/content/courses      → Liste aller Kurse
	// /api/v1/content/courses/{id} → Einzelner Kurs
	//
	// Go's ServeMux matched /api/v1/content/courses/ auch für Unterpfade,
	// daher brauchen wir den CourseByID-Handler auf dem Prefix.
	mux.HandleFunc("/api/v1/content/courses", middleware.RequireAuth(handlers.Courses))
	mux.HandleFunc("/api/v1/content/courses/", middleware.RequireAuth(handlers.CourseByID))

	// ─── CORS MIDDLEWARE ─────────────────────────────────────────────────────
	server := &http.Server{
		Addr:    fmt.Sprintf(":%s", port),
		Handler: middleware.CORS(mux),
	}

	log.Printf("Mock-Server läuft auf http://localhost:%s", port)
	log.Printf("Frontend erwartet: http://localhost:%s (VITE_API_BASE_URL)", port)
	log.Fatal(server.ListenAndServe())
}
