package main

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/Harry-LamNgo/chirpy/internal/database"
	"github.com/google/uuid"
)

type Chirp struct {
	ID        uuid.UUID `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Body      string    `json:"body"`
	UserID    uuid.UUID `json:"user_id"`
}

func (cfg *apiConfig) handlerChirpyCreate(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	type parameters struct {
		Body   string    `json:"body"`
		UserID uuid.UUID `json:"user_id"`
	}

	type response struct {
		Chirp
	}

	// Step 1 - Decode "Client" data request
	decoder := json.NewDecoder(r.Body)
	params := parameters{}
	err := decoder.Decode(&params)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Something went wrong - Couldn't decode parameters", err) // Using status code 400 due to "Client" send data that cannot decode
		return
	}

	// Step 2 - Validate chirp and cleaned the body
	cleanedBody, err := validateChirp(params.Body)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, err.Error(), err)
		// Using status code 400 due to "Client" send data that too long (more than 140)
		return
	}

	// Step 3 - Create chirp database
	chirp, err := cfg.db.CreateChirp(r.Context(), database.CreateChirpParams{
		Body:   cleanedBody,
		UserID: params.UserID,
	})
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to create chirp", err)
		return
	}

	// reponse back to Client
	respondWithJSON(w, http.StatusCreated, response{
		Chirp: Chirp{
			ID:        chirp.ID,
			CreatedAt: chirp.CreatedAt,
			UpdatedAt: chirp.UpdatedAt,
			Body:      chirp.Body,
			UserID:    chirp.UserID,
		},
	})
}

func validateChirp(body string) (string, error) {
	const maxChirpLength = 140
	if len(body) > maxChirpLength {
		return "", errors.New("Chirp is too long")
	}

	// Check "profane" == badwords and get cleanedBody version
	var profaneStr = map[string]struct{}{
		"kerfuffle": {},
		"sharbert":  {},
		"fornax":    {}}

	cleaned := getCleanedBody(body, profaneStr)
	return cleaned, nil
}

func getCleanedBody(body string, profaneStr map[string]struct{}) string {
	subStrings := strings.Split(body, " ")
	for i, subStr := range subStrings {
		if _, ok := profaneStr[strings.ToLower(subStr)]; ok {
			subStrings[i] = "****"
		}
	}
	return strings.Join(subStrings, " ")
}
