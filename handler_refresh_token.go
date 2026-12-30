package main

import (
	"net/http"
	"time"

	"github.com/Harry-LamNgo/chirpy/internal/auth"
)

func (cfg *apiConfig) handlerUserRefreshToken(w http.ResponseWriter, r *http.Request) {

	type response struct {
		Token string `json:"token"`
	}

	// Extract refresh token from header
	refreshToken, err := auth.GetBearerToken(r.Header)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Couldn't get refresh token", err)
		return
	}

	// Get user data from Refresh Token
	userDB, err := cfg.db.GetUserFromRefreshToken(r.Context(), refreshToken)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Unauthorized - invalid refresh token", err)
		return
	}

	// Generate new token (JWT) - expires in 1 hour
	accessToken, err := auth.MakeJWT(userDB.ID, cfg.secToken, 1*time.Hour)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Something went wrong - Couldn't create token", err)
		return
	}

	respondWithJSON(w, http.StatusOK, response{
		Token: accessToken,
	})

}

func (cfg *apiConfig) handlerRevokeRefreshToken(w http.ResponseWriter, r *http.Request) {
	// Extract refresh token from header
	refreshToken, err := auth.GetBearerToken(r.Header)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Unauthorized - Couldn't get refresh token", err)
		return
	}

	// Update revoked token data in refresh_tokens database
	err = cfg.db.RevokeRefreshToken(r.Context(), refreshToken)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Unauthorized - invalid refresh token", err)
		return
	}

	// Respond with code 204
	w.WriteHeader(http.StatusNoContent)
}
