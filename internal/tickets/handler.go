package tickets

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/Sahithyavangala/SupportIQ/internal/auth"
	"github.com/Sahithyavangala/SupportIQ/internal/middleware"
	"github.com/Sahithyavangala/SupportIQ/pkg/response"
)

// AIEnqueuer hands a newly created ticket off for asynchronous AI analysis.
// Implemented by the background worker pool; kept as an interface here so
// this package never imports the worker/ai packages.
type AIEnqueuer interface {
	Enqueue(ticketID, title, description string)
}

type Handler struct {
	svc      *Service
	enqueuer AIEnqueuer
}

func NewHandler(svc *Service, enqueuer AIEnqueuer) *Handler {
	return &Handler{svc: svc, enqueuer: enqueuer}
}

// Register wires ticket routes onto the given mux. Every route requires
// authentication; update/delete are additionally restricted by role.
func (h *Handler) Register(
	mux *http.ServeMux,
	requireAuth func(http.HandlerFunc) http.HandlerFunc,
	requireRole func(...auth.Role) func(http.HandlerFunc) http.HandlerFunc,
) {
	mux.HandleFunc("POST /api/v1/tickets", requireAuth(h.create))
	mux.HandleFunc("GET /api/v1/tickets", requireAuth(h.list))
	mux.HandleFunc("GET /api/v1/tickets/{id}", requireAuth(h.get))
	mux.HandleFunc("PATCH /api/v1/tickets/{id}", requireAuth(requireRole(auth.RoleAgent, auth.RoleAdmin)(h.update)))
	mux.HandleFunc("DELETE /api/v1/tickets/{id}", requireAuth(requireRole(auth.RoleAdmin)(h.delete)))
}

func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	claims, _ := middleware.ClaimsFromContext(r.Context())

	var in CreateInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}
	in.CreatedBy = claims.UserID // never trust a client-supplied owner

	t, err := h.svc.Create(r.Context(), in)
	if err != nil {
		if errors.Is(err, ErrInvalidInput) {
			response.Error(w, http.StatusBadRequest, "title and description are required")
			return
		}
		response.Error(w, http.StatusInternalServerError, "failed to create ticket")
		return
	}

	if h.enqueuer != nil {
		h.enqueuer.Enqueue(t.ID, t.Title, t.Description)
	}

	response.JSON(w, http.StatusCreated, t)
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	claims, _ := middleware.ClaimsFromContext(r.Context())

	q := r.URL.Query()
	filter := ListFilter{
		Status:   Status(q.Get("status")),
		Priority: Priority(q.Get("priority")),
		Page:     atoiOr(q.Get("page"), 1),
		Limit:    atoiOr(q.Get("limit"), 20),
	}
	// Plain users only ever see their own tickets; agents/admins see everything.
	if auth.Role(claims.Role) == auth.RoleUser {
		filter.CreatedBy = claims.UserID
	}

	result, err := h.svc.List(r.Context(), filter)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "failed to list tickets")
		return
	}

	response.JSON(w, http.StatusOK, result)
}

func (h *Handler) get(w http.ResponseWriter, r *http.Request) {
	claims, _ := middleware.ClaimsFromContext(r.Context())
	id := r.PathValue("id")

	t, err := h.svc.Get(r.Context(), id)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			response.Error(w, http.StatusNotFound, "ticket not found")
			return
		}
		response.Error(w, http.StatusInternalServerError, "failed to get ticket")
		return
	}

	if auth.Role(claims.Role) == auth.RoleUser && t.CreatedBy != claims.UserID {
		response.Error(w, http.StatusForbidden, "insufficient permissions")
		return
	}

	response.JSON(w, http.StatusOK, t)
}

func (h *Handler) update(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	var in UpdateInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	t, err := h.svc.Update(r.Context(), id, in)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			response.Error(w, http.StatusNotFound, "ticket not found")
			return
		}
		response.Error(w, http.StatusInternalServerError, "failed to update ticket")
		return
	}

	response.JSON(w, http.StatusOK, t)
}

func (h *Handler) delete(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	if err := h.svc.Delete(r.Context(), id); err != nil {
		if errors.Is(err, ErrNotFound) {
			response.Error(w, http.StatusNotFound, "ticket not found")
			return
		}
		response.Error(w, http.StatusInternalServerError, "failed to delete ticket")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func atoiOr(s string, fallback int) int {
	if s == "" {
		return fallback
	}
	n, err := strconv.Atoi(s)
	if err != nil {
		return fallback
	}
	return n
}
