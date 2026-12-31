package main

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/Harry-LamNgo/chirpy/internal/auth"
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

func (cfg *apiConfig) handlerChirpCreate(w http.ResponseWriter, r *http.Request) {
	type parameters struct {
		Body string `json:"body"`
	}

	type response struct {
		Chirp
	}

	// Decode "Client" data request
	decoder := json.NewDecoder(r.Body)
	params := parameters{}
	err := decoder.Decode(&params)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Something went wrong - Couldn't decode parameters", err) // Using status code 400 due to "Client" send data that cannot decode
		return
	}

	// Get Bearer Token
	bearerToken, err := auth.GetBearerToken(r.Header)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Unauthorized - Couldn't get token", err)
		return
	}

	// Get userID after Validate JWT
	userID, err := auth.ValidateJWT(bearerToken, cfg.secToken)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Unauthorized", err)
		return
	}

	// Validate chirp and cleaned the body
	cleanedBody, err := validateChirp(params.Body)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, err.Error(), err)
		// Using status code 400 due to "Client" send data that too long (more than 140)
		return
	}

	// Create chirp database
	chirp, err := cfg.db.CreateChirp(r.Context(), database.CreateChirpParams{
		Body:   cleanedBody,
		UserID: userID,
	})
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to create chirp", err)
		return
	}

	// Reponse back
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

func (cfg *apiConfig) handlerGetAllChirps(w http.ResponseWriter, r *http.Request) {

	chirpsDB, err := cfg.db.GetChirps(r.Context())
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to get chirps database", err)
		return
	}

	if len(chirpsDB) == 0 {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("Chirp database is empty"))
		return
	}

	chirps := []Chirp{}
	for _, chirpDB := range chirpsDB {
		chirps = append(chirps, Chirp{
			chirpDB.ID,
			chirpDB.CreatedAt,
			chirpDB.UpdatedAt,
			chirpDB.Body,
			chirpDB.UserID,
		})
	}

	respondWithJSON(w, http.StatusOK, chirps)
}

func (cfg *apiConfig) handlerGetSingleChirp(w http.ResponseWriter, r *http.Request) {
	// Get value from pattern path inside bracket {chirpID} -- using http.Request.PathValue
	idStr := r.PathValue("chirpID")
	id, err := uuid.Parse(idStr) // Use uuid.Parse from string to uuid type
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid chirp ID", err)
		return
	}

	chirpDB, err := cfg.db.GetSingleChirp(r.Context(), id)
	if err != nil {
		respondWithError(w, http.StatusNotFound, "Failed to find chirp database", err)
		return
	}

	respondWithJSON(w, http.StatusOK, Chirp{
		ID:        chirpDB.ID,
		CreatedAt: chirpDB.CreatedAt,
		UpdatedAt: chirpDB.UpdatedAt,
		Body:      chirpDB.Body,
		UserID:    chirpDB.UserID,
	})
}

func (cfg *apiConfig) handlerRemoveChirp(w http.ResponseWriter, r *http.Request) {

	// Get chirp ID
	idStr := r.PathValue("chirpID")
	chirpID, err := uuid.Parse(idStr)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid chirp ID", err)
		return
	}

	// Get access token
	accessToken, err := auth.GetBearerToken(r.Header)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Unauthorized - Couldn't get access token", err)
		return
	}

	// Get user ID through validate token
	userID, err := auth.ValidateJWT(accessToken, cfg.secToken)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Unauthorized - Couldn' validate token", err)
		return
	}

	// Get chirp data
	chirpDB, err := cfg.db.GetSingleChirp(r.Context(), chirpID)
	if err != nil {
		respondWithError(w, http.StatusNotFound, "Couldn't get the chirp data", err)
		return
	}

	// Check chirp data author (user ID) and currently user ID are the same
	if chirpDB.UserID != userID {
		// If not author of the chirp data -> reject removing chirp
		respondWithError(w, http.StatusForbidden, "Forbidden - you cannot remove this chirp", err)
		return
	}

	// Remove chirp
	err = cfg.db.RemoveChirp(r.Context(), database.RemoveChirpParams{
		ID:     chirpDB.ID,
		UserID: userID,
	})
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Something went wrong - Couldn't remove chirp", err)
		return
	}

	w.WriteHeader(http.StatusNoContent)

}

// private functions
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
