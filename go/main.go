// Simple HTTP server with an intentional nil pointer bug.
// This is used for testing Lacia's error detection and fixing capabilities.

package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
)

// User represents a user profile
type User struct {
	ID    string `json:"id"`
	Email string `json:"email"`
	Name  string `json:"name"`
}

// UserProfile represents extended user information
type UserProfile struct {
	User    *User  `json:"user"`
	Bio     string `json:"bio"`
	Avatar  string `json:"avatar"`
}

// In-memory "database"
var users = map[string]*User{
	"1": {ID: "1", Email: "alice@example.com", Name: "Alice"},
	"2": {ID: "2", Email: "bob@example.com", Name: "Bob"},
}

// getProfileFromCache simulates a cache lookup that might return nil
func getProfileFromCache(userID string) *UserProfile {
	// Simulate cache miss for certain IDs
	if userID == "missing" || userID == "3" {
		return nil
	}
	
	user := users[userID]
	return &UserProfile{
		User:   user,
		Bio:    "A demo user",
		Avatar: "https://example.com/avatar.png",
	}
}

// handleProfile handles GET /api/profile/:id
// BUG: No nil check for profile!
func handleProfile(w http.ResponseWriter, r *http.Request) {
	userID := r.URL.Query().Get("id")
	if userID == "" {
		userID = "missing"
	}
	
	log.Printf("Fetching profile for user: %s", userID)
	
	profile := getProfileFromCache(userID)
	
	if profile == nil {
		http.Error(w, "Profile not found", http.StatusNotFound)
		return
	}

	if profile.User == nil {
		http.Error(w, "User not found", http.StatusNotFound)
		return
	}
	
	response := map[string]interface{}{
		"id":     profile.User.ID,
		"email":  profile.User.Email,
		"name":   profile.User.Name,
		"bio":    profile.Bio,
		"avatar": profile.Avatar,
	}
	
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// handleHealth handles GET /api/health
func handleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "healthy"})
}

// handleUsers handles GET /api/users
func handleUsers(w http.ResponseWriter, r *http.Request) {
	userList := make([]*User, 0, len(users))
	for _, u := range users {
		userList = append(userList, u)
	}
	
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(userList)
}

func main() {
	http.HandleFunc("/api/health", handleHealth)
	http.HandleFunc("/api/users", handleUsers)
	http.HandleFunc("/api/profile", handleProfile)
	
	fmt.Println("Server starting on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
