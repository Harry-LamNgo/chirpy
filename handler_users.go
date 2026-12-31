package main

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/Harry-LamNgo/chirpy/internal/auth"
	"github.com/Harry-LamNgo/chirpy/internal/database"
	"github.com/google/uuid"
)

type User struct {
	ID        uuid.UUID `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Email     string    `json:"email"`
}

func (cfg *apiConfig) handlerCreateUser(w http.ResponseWriter, r *http.Request) {

	type parameters struct {
		Password string `json:"password"`
		Email    string `json:"email"`
	}

	type response struct {
		User
	}

	// Decode "Client" data request
	decoder := json.NewDecoder(r.Body)
	params := parameters{}
	err := decoder.Decode(&params)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Something went wrong - Couldn't decode parameters", err)
		return
	}

	// Hashing password of params
	hashedPW, err := auth.HashPassword(params.Password)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Something went wrong - Couldn't hashed data", err)
		return
	}

	// Create user database with params email and hashed password
	userDB, err := cfg.db.CreateUser(r.Context(), database.CreateUserParams{
		Email:          params.Email,
		HashedPassword: hashedPW,
	})
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Cannot create user", err)
		return
	}

	// Response back
	respondWithJSON(w, http.StatusCreated, response{
		User: User{
			ID:        userDB.ID,
			CreatedAt: userDB.CreatedAt,
			UpdatedAt: userDB.UpdatedAt,
			Email:     userDB.Email,
		},
	})
}

func (cfg *apiConfig) handlerUserUpdate(w http.ResponseWriter, r *http.Request) {

	type parameters struct {
		Password string `json:"password"`
		Email    string `json:"email"`
	}

	type respnose struct {
		User
	}

	// Extract access token from header
	accessToken, err := auth.GetBearerToken(r.Header)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Unauthorized - Couldn't get access token", err)
		return
	}

	// Decode "Client" data request
	newParams := parameters{}
	decoder := json.NewDecoder(r.Body)
	err = decoder.Decode(&newParams)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Something went wrong - Couldn't decode parameters", err)
		return
	}

	// Get user data with accessToken
	userID, err := auth.ValidateJWT(accessToken, cfg.secToken)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Unauthorized", err)
		return
	}

	// Hashed new password
	hashedPW, err := auth.HashPassword(newParams.Password)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Something went wrong - Couldn't hashed data", err)
		return
	}

	// Update user data with new params
	userDB, err := cfg.db.UpdateUser(r.Context(), database.UpdateUserParams{
		Email:          newParams.Email,
		HashedPassword: hashedPW,
		ID:             userID,
	})
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Somthing went wrong - Couldn't update new user data", err)
		return
	}

	respondWithJSON(w, http.StatusOK, respnose{
		User: User{
			ID:        userDB.ID,
			CreatedAt: userDB.CreatedAt,
			UpdatedAt: userDB.UpdatedAt,
			Email:     userDB.Email,
		},
	})

}
