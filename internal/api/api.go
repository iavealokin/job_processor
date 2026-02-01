package api

import (
	"encoding/json"
	"net/http"
)

func WriteResponseJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func ReadResponseJSON[T any](r *http.Request, t *T) error {
	if err := json.NewDecoder(r.Body).Decode(t); err != nil {
		return err
	}

	return nil
}
