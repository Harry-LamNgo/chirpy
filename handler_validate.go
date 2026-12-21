package main

import (
	"encoding/json"
	"net/http"
)

func handlerValidateChirpy(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	type parameters struct {
		Body string `json:"body"`
	}

	type validResponse struct {
		Valid bool `json:"valid"`
	}

	decoder := json.NewDecoder(r.Body)
	params := parameters{}
	err := decoder.Decode(&params)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Something went wrong - Couldn't decode parameters", err) // Using status code 400 due to "Client" send data that cannot decode
		return
	}

	const maxChirpLength = 140
	if len(params.Body) > maxChirpLength {
		respondWithError(w, http.StatusBadRequest, "Chirp is too long", err) // Using status code 400 due to "Client" send data that too long (more than 140)
		return
	}

	respondWithJSON(w, http.StatusOK, validResponse{Valid: true})
}
