package handlers

import (
	"encoding/json"
	"net/http"
)

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type loginResponse struct {
	AccessToken  string `json:"accessToken"`
	RefreshToken string `json:"refreshToken"`
}

// Login gibt immer einen Fake-Token zurück, egal welche Credentials kommen.
// Das Frontend speichert den Token in localStorage und schickt ihn bei
// jedem weiteren Request mit (Authorization: Bearer mock-access-token).
func Login(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req loginRequest
	json.NewDecoder(r.Body).Decode(&req) //nolint:errcheck

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(loginResponse{ //nolint:errcheck
		AccessToken:  "mock-access-token",
		RefreshToken: "mock-refresh-token",
	})
}

// Refresh erneuert den Token – gibt ebenfalls immer Fake-Tokens zurück.
func Refresh(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(loginResponse{ //nolint:errcheck
		AccessToken:  "mock-access-token",
		RefreshToken: "mock-refresh-token",
	})
}

// Logout gibt nur 200 OK zurück – der Client löscht selbst seinen Token.
func Logout(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	w.WriteHeader(http.StatusOK)
}
