package handler

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"ai-usage-tracker/api/internal/service"
)

const (
	defaultLimit = 20
	maxLimit     = 100
)

type Handler struct {
	service *service.Service
}

// Routes monta as rotas da API com o log de requisições.
func Routes(svc *service.Service) http.Handler {
	h := &Handler{service: svc}

	mux := http.NewServeMux()
	mux.HandleFunc("POST /events", h.createEvent)
	mux.HandleFunc("GET /developers/{id}/events", h.listEvents)
	mux.HandleFunc("GET /developers/{id}/summary", h.summary)
	mux.HandleFunc("GET /health", h.health)

	return logRequests(mux)
}

func (h *Handler) createEvent(w http.ResponseWriter, r *http.Request) {
	var input service.EventInput
	body := http.MaxBytesReader(w, r.Body, 1<<20)
	if err := json.NewDecoder(body).Decode(&input); err != nil {
		writeValidation(w, []service.FieldError{{Field: "body", Message: "JSON inválido"}})
		return
	}

	event, fieldErrors, err := h.service.Create(r.Context(), input)
	switch {
	case len(fieldErrors) > 0:
		writeValidation(w, fieldErrors)
	case err != nil:
		writeError(w, r, err)
	default:
		writeJSON(w, http.StatusCreated, event)
	}
}

func (h *Handler) listEvents(w http.ResponseWriter, r *http.Request) {
	limit := defaultLimit
	if raw := r.URL.Query().Get("limit"); raw != "" {
		value, err := strconv.Atoi(raw)
		if err != nil || value < 1 || value > maxLimit {
			writeValidation(w, []service.FieldError{{Field: "limit", Message: "deve ser um inteiro entre 1 e 100"}})
			return
		}
		limit = value
	}

	events, err := h.service.ListEvents(r.Context(), r.PathValue("id"), limit)
	if err != nil {
		writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": events})
}

func (h *Handler) summary(w http.ResponseWriter, r *http.Request) {
	month := r.URL.Query().Get("month")
	if month == "" {
		month = time.Now().UTC().Format("2006-01")
	}
	if _, err := time.Parse("2006-01", month); err != nil {
		writeValidation(w, []service.FieldError{{Field: "month", Message: "deve estar no formato AAAA-MM"}})
		return
	}

	summary, err := h.service.Summary(r.Context(), r.PathValue("id"), month)
	if err != nil {
		writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, summary)
}

func (h *Handler) health(w http.ResponseWriter, r *http.Request) {
	if err := h.service.Health(r.Context()); err != nil {
		slog.Error("health check falhou", "error", err)
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"status": "unavailable"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
