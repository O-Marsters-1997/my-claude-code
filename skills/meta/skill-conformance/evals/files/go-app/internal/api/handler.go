package api

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"

	"example.com/app/internal/store"
)

type Handler struct {
	store *store.Store
	log   *slog.Logger
}

func NewHandler(s *store.Store, log *slog.Logger) *Handler {
	return &Handler{store: s, log: log}
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.Error(w, "bad id", http.StatusBadRequest)
		return
	}
	name, err := h.lookup(r.Context(), id)
	if errors.Is(err, store.ErrNotFound) {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	if err != nil {
		h.log.ErrorContext(r.Context(), "lookup failed", "err", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	if _, err := fmt.Fprintln(w, name); err != nil {
		h.log.WarnContext(r.Context(), "write response failed", "err", err)
	}
}

func (h *Handler) lookup(ctx context.Context, id int64) (string, error) {
	name, err := h.store.User(ctx, id)
	if err != nil {
		return "", fmt.Errorf("lookup %d: %v", id, err)
	}
	return name, nil
}
