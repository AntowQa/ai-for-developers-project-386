package booking

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"strings"
)

type apiError struct {
	Code    string `json:"code"`
	Field   string `json:"field,omitempty"`
	Message string `json:"message"`
}

func writeError(w http.ResponseWriter, status int, code, field, message string) {
	writeJSON(w, status, apiError{Code: code, Field: field, Message: message})
}

func writeInternalError(w http.ResponseWriter, operation string, err error) {
	log.Printf("%s: %v", operation, err)
	writeError(w, http.StatusInternalServerError, "internal_error", "", "Не удалось выполнить запрос")
}

func invalidField(w http.ResponseWriter, field, message string) {
	writeError(w, http.StatusUnprocessableEntity, "invalid_field", field, message)
}

func readObject(w http.ResponseWriter, r *http.Request) (map[string]json.RawMessage, bool) {
	var fields map[string]json.RawMessage
	body, err := io.ReadAll(r.Body)
	if err == nil {
		err = json.Unmarshal(body, &fields)
	}
	var typeErr *json.UnmarshalTypeError
	if errors.As(err, &typeErr) || (err == nil && fields == nil) {
		invalidField(w, "", "Ожидается объект JSON")
		return nil, false
	}
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", "", "Не удалось прочитать JSON")
		return nil, false
	}
	return fields, true
}

func stringField(fields map[string]json.RawMessage, key string) (string, bool) {
	var value *string
	if err := json.Unmarshal(fields[key], &value); err != nil || value == nil || strings.ContainsRune(*value, 0) {
		return "", false
	}
	return *value, true
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
