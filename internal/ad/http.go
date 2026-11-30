package ad

import (
	"errors"
	"io"
	"net/http"

	"github.com/karabas/yakamoz/internal/platform/httpx"
	"github.com/karabas/yakamoz/internal/uuid"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

type requestResponse struct {
	ID           uuid.UUID `json:"id"`
	ContactEmail string    `json:"contact_email"`
	ContactPhone string    `json:"contact_phone"`
	LinkURL      string    `json:"link_url"`
	LogoURL      string    `json:"logo_url"`
	Status       Status    `json:"status"`
	CreatedAt    string    `json:"created_at"`
	ReviewedAt   *string   `json:"reviewed_at"`
}

type activeResponse struct {
	ID      uuid.UUID `json:"id"`
	LinkURL string    `json:"link_url"`
	LogoURL string    `json:"logo_url"`
}

const timeLayout = "2006-01-02T15:04:05.000Z07:00"

func logoURL(value Request) string {
	if value.LogoType == "" {
		return ""
	}
	return "/api/v1/ads/requests/" + value.ID.String() + "/logo"
}

func response(value Request) requestResponse {
	result := requestResponse{ID: value.ID, ContactEmail: value.ContactEmail, ContactPhone: value.ContactPhone, LinkURL: value.LinkURL,
		LogoURL: logoURL(value), Status: value.Status, CreatedAt: value.CreatedAt.Format(timeLayout)}
	if value.ReviewedAt != nil {
		reviewed := value.ReviewedAt.Format(timeLayout)
		result.ReviewedAt = &reviewed
	}
	return result
}

func (h *Handler) Submit(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, MaxLogoBytes+64*1024)
	if err := r.ParseMultipartForm(MaxLogoBytes); err != nil {
		writeError(w, ErrInvalid)
		return
	}
	var logo []byte
	if file, _, err := r.FormFile("logo"); err == nil {
		defer file.Close()
		if logo, err = io.ReadAll(io.LimitReader(file, MaxLogoBytes+1)); err != nil {
			writeError(w, ErrInvalid)
			return
		}
	} else if !errors.Is(err, http.ErrMissingFile) {
		writeError(w, ErrInvalid)
		return
	}
	value, err := h.service.Submit(r.Context(), r.FormValue("contact_email"), r.FormValue("contact_phone"), r.FormValue("link_url"), logo)
	if err != nil {
		writeError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, response(value))
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	values, err := h.service.List(r.Context(), Status(r.URL.Query().Get("status")))
	if err != nil {
		writeError(w, err)
		return
	}
	result := make([]requestResponse, 0, len(values))
	for _, value := range values {
		result = append(result, response(value))
	}
	httpx.WriteJSON(w, http.StatusOK, result)
}

func (h *Handler) Active(w http.ResponseWriter, r *http.Request) {
	values, err := h.service.List(r.Context(), StatusApproved)
	if err != nil {
		writeError(w, err)
		return
	}
	result := make([]activeResponse, 0, len(values))
	for _, value := range values {
		result = append(result, activeResponse{ID: value.ID, LinkURL: value.LinkURL, LogoURL: logoURL(value)})
	}
	httpx.WriteJSON(w, http.StatusOK, result)
}

func (h *Handler) Logo(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		writeError(w, ErrInvalidID)
		return
	}
	value, err := h.service.GetByID(r.Context(), id)
	if err != nil {
		writeError(w, err)
		return
	}
	if len(value.Logo) == 0 {
		writeError(w, ErrNotFound)
		return
	}
	w.Header().Set("Content-Type", value.LogoType)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "public, max-age=3600")
	_, _ = w.Write(value.Logo)
}

func (h *Handler) Approve(w http.ResponseWriter, r *http.Request) { h.setStatus(w, r, StatusApproved) }
func (h *Handler) Reject(w http.ResponseWriter, r *http.Request)  { h.setStatus(w, r, StatusRejected) }

func (h *Handler) setStatus(w http.ResponseWriter, r *http.Request, status Status) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		writeError(w, ErrInvalidID)
		return
	}
	if err := h.service.SetStatus(r.Context(), id, status); err != nil {
		writeError(w, err)
		return
	}
	value, err := h.service.GetByID(r.Context(), id)
	if err != nil {
		writeError(w, err)
		return
	}
	value.Logo = nil
	httpx.WriteJSON(w, http.StatusOK, response(value))
}

func writeError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrInvalid), errors.Is(err, ErrInvalidID):
		httpx.WriteError(w, http.StatusBadRequest, "validation_error", "request validation failed", nil)
	case errors.Is(err, ErrNotFound):
		httpx.WriteError(w, http.StatusNotFound, "not_found", "ad request not found", nil)
	default:
		httpx.WriteError(w, http.StatusInternalServerError, "internal_error", "internal server error", nil)
	}
}
