package main

import (
	"fmt"
	"net/http"
)

func (cfg *apiConfig) resetHandler(w http.ResponseWriter, r *http.Request) {
	// w.WriteHeader(http.StatusOK)
	// fmt.Fprint(w, "Hits reset to 0")

	// Check if developer or not
	if cfg.platform != "dev" {
		w.WriteHeader(http.StatusForbidden)
		w.Write([]byte("Forbidden - Reset is only allowed in dev environment\n"))
		return
	}

	// reset server hits to zero
	cfg.fileserverHits.Store(0)

	err := cfg.db.Reset(r.Context())
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("Something went wrong - Failed to reset database: " + err.Error()))
		return
	}

	w.WriteHeader(http.StatusOK)
	fmt.Fprint(w, "Hits reset to 0 and database reset to initial state\n")
}
