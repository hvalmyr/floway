package httpserver

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"

	"floway-backend/internal/certpdf"
	"floway-backend/internal/model"
	"floway-backend/internal/service"
)

// giftCertificateHandler manages issued gift certificates and their PDF
// downloads. Like notificationEmailHandler, there's no public read route —
// every method is admin-gated.
type giftCertificateHandler struct {
	svc   *service.GiftCertificateService
	admin func(http.Handler) http.Handler
}

func newGiftCertificateHandler(svc *service.GiftCertificateService, admin func(http.Handler) http.Handler) *giftCertificateHandler {
	return &giftCertificateHandler{svc: svc, admin: admin}
}

func (h *giftCertificateHandler) routes(r chi.Router) {
	r.Use(h.admin)
	r.Get("/", h.list)
	r.Post("/", h.create)
	r.Post("/preview", h.preview)
	r.Put("/{id}", h.updateSettings)
	r.Delete("/{id}", h.delete)
	r.Get("/{id}/pdf", h.pdf)
}

type giftCertificateRequest struct {
	Kind      model.GiftCertificateKind `json:"kind"`
	Value     string                    `json:"value"`
	Recipient string                    `json:"recipient"`
	// IssuedAt is an optional "YYYY-MM-DD" date to print on the certificate;
	// empty means today.
	IssuedAt  string                      `json:"issuedAt"`
	Status    model.GiftCertificateStatus `json:"status"`
	FontScale int                         `json:"fontScale"`
}

func (h *giftCertificateHandler) list(w http.ResponseWriter, r *http.Request) {
	items, err := h.svc.List(r.Context())
	if err != nil {
		writeInternalError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func decodeGiftCertificate(r *http.Request) (model.GiftCertificate, error) {
	var req giftCertificateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		return model.GiftCertificate{}, err
	}

	var issuedAt time.Time
	if req.IssuedAt != "" {
		parsed, err := time.Parse(time.DateOnly, req.IssuedAt)
		if err != nil {
			return model.GiftCertificate{}, err
		}
		issuedAt = parsed
	}

	return model.GiftCertificate{
		Kind:      req.Kind,
		Value:     req.Value,
		Recipient: req.Recipient,
		IssuedAt:  issuedAt,
		Status:    req.Status,
		FontScale: req.FontScale,
	}, nil
}

func (h *giftCertificateHandler) create(w http.ResponseWriter, r *http.Request) {
	input, err := decodeGiftCertificate(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	item, err := h.svc.Create(r.Context(), input)
	if err != nil {
		writeServiceError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, item)
}

func (h *giftCertificateHandler) preview(w http.ResponseWriter, r *http.Request) {
	input, err := decodeGiftCertificate(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	cert, err := h.svc.Preview(input)
	if err != nil {
		writeServiceError(w, r, err)
		return
	}
	writeCertificatePDF(w, r, cert, true)
}

func (h *giftCertificateHandler) updateSettings(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	var req struct {
		Status    model.GiftCertificateStatus `json:"status"`
		FontScale int                         `json:"fontScale"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	item, err := h.svc.UpdateSettings(r.Context(), id, req.Status, req.FontScale)
	if err != nil {
		writeServiceError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (h *giftCertificateHandler) delete(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if err := h.svc.Delete(r.Context(), id); err != nil {
		writeServiceError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// russianMonths formats a certificate's issue date as "1 сентября 2026" —
// Go's time package has no Russian locale, so this is a small lookup rather
// than pulling in a locale dependency for one string.
var russianMonths = [...]string{
	"января", "февраля", "марта", "апреля", "мая", "июня",
	"июля", "августа", "сентября", "октября", "ноября", "декабря",
}

func formatRussianDate(t time.Time) string {
	return fmt.Sprintf("%d %s %d", t.Day(), russianMonths[t.Month()-1], t.Year())
}

func (h *giftCertificateHandler) pdf(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	cert, err := h.svc.Get(r.Context(), id)
	if err != nil {
		writeServiceError(w, r, err)
		return
	}

	writeCertificatePDF(w, r, cert, r.URL.Query().Get("preview") == "1")
}

func writeCertificatePDF(w http.ResponseWriter, r *http.Request, cert model.GiftCertificate, preview bool) {
	data, err := certpdf.Render(cert, formatRussianDate(cert.IssuedAt), preview)
	if err != nil {
		writeInternalError(w, r, err)
		return
	}

	w.Header().Set("Content-Type", "application/pdf")
	filename := fmt.Sprintf("certificate-%s.pdf", cert.Number)
	if preview {
		filename = "certificate-preview.pdf"
	}
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, filename))
	w.Header().Set("X-Content-Type-Options", "nosniff")
	_, _ = w.Write(data)
}
