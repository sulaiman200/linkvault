package handler

import (
    "net/http"
    "github.com/go-chi/chi/v5"
    "github.com/sulaiman200/linkvault/backend/internal/service"
)

type RedirectHandler struct {
    urlService *service.URLService
}

func NewRedirectHandler(s *service.URLService) *RedirectHandler {
    return &RedirectHandler{urlService: s}
}

// GET /{code} — the hot path. Every redirect hits this.
func (h *RedirectHandler) Redirect(w http.ResponseWriter, r *http.Request) {
    code := chi.URLParam(r, "code")

    original, err := h.urlService.Resolve(r.Context(), code)
    if err != nil {
        http.Error(w, "Not found", http.StatusNotFound)
        return
    }

    // 301 for SEO (permanent), 302 for analytics (doesn't cache in browser)
    // We use 302 so we can track every click server-side.
    http.Redirect(w, r, original, http.StatusFound)

    // Fire-and-forget analytics (async — don't block the redirect)
    go h.urlService.RecordClick(r.Context(), code, r)
}