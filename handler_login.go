package main

import (
	"encoding/json"
	"net/http"

	"github.com/Harry-LamNgo/chirpy/internal/auth"
)

func (cfg *apiConfig) handlerUserLogin(w http.ResponseWriter, r *http.Request) {
	type parameters struct {
		Password string `json:"password"`
		Email    string `json:"email"`
	}

	type response struct {
		User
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

	// Get user database by params email
	userDB, err := cfg.db.GetUserByEmailWithHash(r.Context(), params.Email)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Incorret email or password", err)
		return
	}

	// Check user hashed password with params password
	match, err := auth.CheckPasswordHash(params.Password, userDB.HashedPassword)
	if err != nil || !match {
		respondWithError(w, http.StatusUnauthorized, "Incorrect email or password", err)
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
	})
}
