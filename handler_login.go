package main

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/Harry-LamNgo/chirpy/internal/auth"
	"github.com/Harry-LamNgo/chirpy/internal/database"
)

func (cfg *apiConfig) handlerUserLogin(w http.ResponseWriter, r *http.Request) {
	type parameters struct {
		Password string `json:"password"`
		Email    string `json:"email"`
		// ExpiresInSeconds *int   `json:"expires_in_seconds"`
	}

	type response struct {
		User
		Token        string `json:"token"`
		RefreshToken string `json:"refresh_token"`
	}

	// Decode "Client" data request
	params := parameters{}
	decoder := json.NewDecoder(r.Body)
	err := decoder.Decode(&params)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Something went wrong - couldn't decode parameters", err)
		return
	}

	defer r.Body.Close()

	// Determine Expiration time - Default 1 hour
	expirationTimeDur := 1 * time.Hour

	/*
		After Update new feature "Refresh Token" - Access Token (JWT) only have default time is 1 hour (3600 seconds)
		if params.ExpiresInSeconds != nil {
			seconds := *params.ExpiresInSeconds
			// If params.ExpiresInSeconds more than 1 hour then take 1 hour as expired time
			// Guard If user specify negative number
			if seconds > 3600 || seconds < 0 {
				seconds = 3600
			}
			expirationTimeDur = time.Duration(seconds) * time.Second
		}
	*/

	// Get user database by params email
	userDB, err := cfg.db.GetUserByEmailWithHash(r.Context(), params.Email)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Incorrect email or password", err)
		return
	}

	// Check user hashed password with params password
	match, err := auth.CheckPasswordHash(params.Password, userDB.HashedPassword)
	if err != nil || !match {
		respondWithError(w, http.StatusUnauthorized, "Incorrect email or password", err)
		return
	}

	// Generate Access Token (JWT)
	accessToken, err := auth.MakeJWT(userDB.ID, cfg.secToken, expirationTimeDur)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Something went wrong - Couldn't create token", err)
		return
	}

	// Generate Refresh Token - refresh_tokens database
	refreshToken := auth.MakeRefreshToken()
	expiresAt := time.Now().UTC().Add(60 * 24 * time.Hour) // time now + 60 days

	_, err = cfg.db.AddRefreshToken(r.Context(), database.AddRefreshTokenParams{
		Token:     refreshToken,
		UserID:    userDB.ID,
		ExpiresAt: expiresAt,
	})
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Something went wrong - Couldn't save refresh token", err)
		return
	}

	// Response back
	respondWithJSON(w, http.StatusOK, response{
		User: User{
			ID:        userDB.ID,
			CreatedAt: userDB.CreatedAt,
			UpdatedAt: userDB.UpdatedAt,
			Email:     userDB.Email,
		},
		Token:        accessToken,
		RefreshToken: refreshToken,
	})
}
