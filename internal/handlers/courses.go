package handlers

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/lernwelt/mock-server/internal/data"
)

// Courses gibt alle Kurse zurück.
// Frontend: src/features/courses/api/courses.api.ts → GET /api/v1/content/courses
// Zod-Schema: src/features/courses/schemas/course.schema.ts → CoursesListSchema
func Courses(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(data.Courses) //nolint:errcheck
}

// CourseByID gibt einen einzelnen Kurs anhand der ID zurück.
// Frontend: src/features/courses/api/courses.api.ts → GET /api/v1/content/courses/:id
// Zod-Schema: src/features/courses/schemas/course.schema.ts → CourseSchema
//
// Go's Standard-Bibliothek hat kein URL-Parameter-Routing (kein `:id` wie in chi/gin).
// Wir extrahieren die ID manuell aus dem Pfad.
func CourseByID(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Pfad: /api/v1/content/courses/c1
	// Nach TrimPrefix: c1
	id := strings.TrimPrefix(r.URL.Path, "/api/v1/content/courses/")
	if id == "" {
		http.Error(w, "Course ID required", http.StatusBadRequest)
		return
	}

	for _, course := range data.Courses {
		if course.ID == id {
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(course) //nolint:errcheck
			return
		}
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusNotFound)
	json.NewEncoder(w).Encode(map[string]interface{}{ //nolint:errcheck
		"message":    "Course not found",
		"statusCode": 404,
	})
}
