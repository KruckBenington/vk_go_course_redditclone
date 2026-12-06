package common

import (
	"encoding/json"
	"net/http"
	"redditclone/internal/domain"
)

func WriteJSONError(w http.ResponseWriter, status int, errData error, internalErr error) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(errData)

	statRecorder, ok := w.(*StatusRecorder)
	if !ok {
		return
	}
	statRecorder.InternalErr = internalErr
}

func WriteJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		WriteJSONError(w, http.StatusInternalServerError, domain.NewJsonError("internal server error"), err)
	}
}
