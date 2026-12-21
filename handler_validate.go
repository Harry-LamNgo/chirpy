package main

import (
	"encoding/json"
	"net/http"
	"strings"
)

func handlerValidateChirpy(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	type parameters struct {
		Body string `json:"body"`
	}

	type validResponse struct {
		CleanedBody string `json:"cleaned_body"`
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

	// Check "profane" and get cleanedBody version
	var profaneStr = map[string]struct{}{
		"kerfuffle": {},
		"sharbert":  {},
		"fornax":    {}}

	cleanedStr := getCleanedBody(params.Body, profaneStr)

	respondWithJSON(w, http.StatusOK, validResponse{CleanedBody: cleanedStr})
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
