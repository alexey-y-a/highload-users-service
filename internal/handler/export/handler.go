package export

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"

	exportservice "github.com/alexey-y-a/highload-users-service/internal/service/export"
	"github.com/gorilla/mux"
	"github.com/sirupsen/logrus"
)

type Exporter interface {
	Export(ctx context.Context) (exportservice.Result, error)
}

type Handler struct {
	exporter Exporter
	log      *logrus.Entry
}

func NewHandler(exporter Exporter, log *logrus.Entry) *Handler {
	return &Handler{
		exporter: exporter,
		log:      log,
	}
}

func (h *Handler) RegisterRoutes(router *mux.Router) {
	router.HandleFunc("/api/users/export", h.Export).Methods(http.MethodPost)
}

func (h *Handler) Export(w http.ResponseWriter, r *http.Request) {
	result, err := h.exporter.Export(r.Context())
	if err != nil {
		if errors.Is(err, exportservice.ErrStorageUnavailable) {
			writeError(w, http.StatusServiceUnavailable, "storage unavailable")
			return
		}

		h.log.WithError(err).Error("export users failed")
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	writeJSON(w, http.StatusOK, result)
}

type errorResponse struct {
	Error string `json:"error"`
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, errorResponse{Error: message})
}
