package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/subhashcfa/internals/repositories"
	"github.com/subhashcfa/internals/utils"
	// "github.com/subhashcfa/internals/utils"
)

type UserCredentials struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type Userpayload struct {
	name  string
	email string
	age   int
}

func Login(w http.ResponseWriter, r *http.Request) {
	// Check Content-Type
	if r.Header.Get("Content-Type") != "application/json" {
		http.Error(w, "Content-Type must be application/json", http.StatusBadRequest)
		return
	}

	credentials := UserCredentials{}
	err := json.NewDecoder(r.Body).Decode(&credentials)
	if err != nil {
		fmt.Println("Error decoding JSON:", err)
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	fmt.Println("Credentials received - Email:", credentials.Email, "Password:", credentials.Password)

	// Create repository instance
	authRepo := repositories.AuthRepository()

	// Check if account exists
	user, err := authRepo.CheckAcount(r.Context(), credentials.Email)
	if err != nil {
		fmt.Println("User not found:", err)
		http.Error(w, "Invalid credentials", http.StatusUnauthorized)
		return
	}
	fmt.Println("User found: bdhiya", user)

	// Verify the credentials
	verifyErr := utils.VerifyPassword(credentials.Password, user.Password)
	if verifyErr != nil {
		fmt.Println("Verification error:", verifyErr)
		http.Error(w, "Invalid credentials", http.StatusUnauthorized)
		return
	}

	// Generate token with user data
	token, err := utils.GenerateToken(user)
	if err != nil {
		fmt.Println("jwt error:", verifyErr)
		http.Error(w, "jwt error ", http.StatusUnauthorized)
		return
	}

	// Success response
	w.Header().Set("Content-Type", "application/json")
	fmt.Fprintf(w, `{"message":"Login successful","email":"%s","token":"%s"}`, credentials.Email, token)
}
