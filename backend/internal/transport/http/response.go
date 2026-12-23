package http

import (
	"encoding/json"
	"io"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"github.com/RinatGazizullin/searchive/backend/internal/domain/shared"
)

const maxJSONBodyBytes = 1 << 20

func WriteJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func WriteNoContent(w http.ResponseWriter) {
	w.WriteHeader(http.StatusNoContent)
}

func DecodeJSON(r *http.Request, dst any) error {
	dec := json.NewDecoder(io.LimitReader(r.Body, maxJSONBodyBytes))
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return &shared.ValidationError{Message: "invalid JSON body"}
	}
	if err := dec.Decode(&struct{}{}); err != io.EOF {
		return &shared.ValidationError{Message: "unexpected trailing data in JSON body"}
	}
	return nil
}

func ParseInt64Param(r *http.Request, name string) (int64, error) {
	raw := chi.URLParam(r, name)
	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || id <= 0 {
		return 0, &shared.ValidationError{Field: name, Message: "must be a positive integer"}
	}
	return id, nil
}

func ParsePage(r *http.Request, defaultLimit, maxLimit int32) shared.Page {
	var p shared.Page
	if raw := r.URL.Query().Get("limit"); raw != "" {
		if v, err := strconv.ParseInt(raw, 10, 32); err == nil {
			p.Limit = int32(v)
		}
	}
	if raw := r.URL.Query().Get("offset"); raw != "" {
		if v, err := strconv.ParseInt(raw, 10, 32); err == nil {
			p.Offset = int32(v)
		}
	}
	return p.Normalize(defaultLimit, maxLimit)
}
