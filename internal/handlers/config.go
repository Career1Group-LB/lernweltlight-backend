package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/lernwelt/mock-server/internal/data"
)

// Config liefert Feature Flags und App-Konfiguration.
// Frontend: src/shared/hooks/useFeatureFlag.ts ruft diesen Endpunkt ab.
// Derzeit ist useFeatureFlag noch hardcoded – wenn der echte Config-Service
// kommt, wird dieser Mock-Endpunkt als Vorlage dienen.
func Config(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(data.Config) //nolint:errcheck
}
