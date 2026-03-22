package httpapi

import "net/http"

func (s *Server) Health(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = jsonWrite(w, http.StatusOK, map[string]any{"status": "ok"})
}

