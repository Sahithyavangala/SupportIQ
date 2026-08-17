package analytics

import (
	"net/http"

	"github.com/Sahithyavangala/SupportIQ/internal/auth"
	"github.com/Sahithyavangala/SupportIQ/pkg/response"
)

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) Register(
	mux *http.ServeMux,
	requireAuth func(http.HandlerFunc) http.HandlerFunc,
	requireRole func(...auth.Role) func(http.HandlerFunc) http.HandlerFunc,
) {
	mux.HandleFunc("GET /api/v1/analytics/summary", requireAuth(requireRole(auth.RoleAdmin)(h.summary)))
}

func (h *Handler) summary(w http.ResponseWriter, r *http.Request) {
	summary, err := h.svc.Get(r.Context())
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "failed to compute analytics")
		return
	}
	response.JSON(w, http.StatusOK, summary)
}
