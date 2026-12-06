package httpapi

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/http"

	"tippani/internal/translate"
)

// Machine translation, on demand (ADR-0950). The engine is a program the operator installs and names in
// TIPPANI_TRANSLATE_COMMAND; an admin then switches it on. It runs only while a request is being answered, for the one
// pair asked, and each answer is kept so a quote is translated once.

const (
	settingTranslateEnabled = "translate.enabled"
	translateCachePrefix    = "translate.cache."
)

// translateOn reports whether a reader's press can reach the engine at all.
func (s *Server) translateOn() bool {
	if !s.translator.Available() {
		return false
	}
	v, _ := s.Store.GetSetting(settingTranslateEnabled)
	return v == "1"
}

func (s *Server) handleGetTranslate(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"installed": s.translator.Available(),
		"enabled":   s.translateOn(),
	})
}

func (s *Server) handlePutTranslate(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Enabled bool `json:"enabled"`
	}
	if !decodeBody(w, r, &req) {
		return
	}
	if req.Enabled && !s.translator.Available() {
		writeErr(w, http.StatusConflict, "no translation engine is installed on this server")
		return
	}
	v := ""
	if req.Enabled {
		v = "1"
	}
	if err := s.Store.SetSetting(settingTranslateEnabled, v); err != nil {
		internalError(w, r, "save translate switch", err)
		return
	}
	s.handleGetTranslate(w, r)
}

func (s *Server) handleTranslate(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Text string `json:"text"`
		From string `json:"from"`
		To   string `json:"to"`
	}
	if !decodeBodyMax(w, r, &req, 2*translate.MaxText) {
		return
	}
	if !s.translateOn() {
		writeErr(w, http.StatusNotFound, "translation is not switched on")
		return
	}
	from, ok1 := translate.Code(req.From)
	to, ok2 := translate.Code(req.To)
	if !ok1 || !ok2 {
		writeErr(w, http.StatusBadRequest, "from and to must be language codes")
		return
	}
	sum := sha256.Sum256([]byte(from + "\x00" + to + "\x00" + req.Text))
	key := translateCachePrefix + hex.EncodeToString(sum[:])
	if hit, err := s.Store.GetSetting(key); err == nil && hit != "" {
		writeJSON(w, http.StatusOK, map[string]any{"text": hit, "cached": true})
		return
	}
	out, err := s.translator.Translate(r.Context(), from, to, req.Text)
	switch {
	case err == nil:
	case errors.Is(err, translate.ErrBadRequest):
		writeErr(w, http.StatusBadRequest, "nothing to translate, or the same language twice")
		return
	case errors.Is(err, translate.ErrTooLong):
		writeErr(w, http.StatusRequestEntityTooLarge, "that text is too long to translate")
		return
	case errors.Is(err, translate.ErrUnsupported):
		writeErr(w, http.StatusUnprocessableEntity, "that pair of languages is not available")
		return
	case errors.Is(err, translate.ErrBusy):
		w.Header().Set("Retry-After", "30")
		writeErr(w, http.StatusTooManyRequests, "the translator is busy, try again shortly")
		return
	case errors.Is(err, translate.ErrNotInstalled):
		writeErr(w, http.StatusNotFound, "translation is not installed")
		return
	case r.Context().Err() != nil:
		return
	default:
		internalError(w, r, "translate", err)
		return
	}
	if out != "" {
		_ = s.Store.SetSetting(key, out) // a cache miss next time costs a run, so a failed write is not worth failing the answer
	}
	writeJSON(w, http.StatusOK, map[string]any{"text": out, "cached": false})
}
