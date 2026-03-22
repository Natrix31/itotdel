package httpapi

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Server struct {
	router *chi.Mux
	pool   *pgxpool.Pool
}

func jsonWrite(w http.ResponseWriter, status int, payload any) error {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	return json.NewEncoder(w).Encode(payload)
}

func NewServer(pool *pgxpool.Pool) *Server {
	r := chi.NewRouter()

	api := chi.NewRouter()
	s := &Server{router: r, pool: pool}

	api.Get("/health", func(w http.ResponseWriter, req *http.Request) {
		_ = jsonWrite(w, http.StatusOK, map[string]any{"status": "ok"})
	})

	// Дальше эндпоинты будут зарегистрированы отдельными хэндлерами.
	registerEmployeesRoutes(api, s.pool)
	registerEquipmentRoutes(api, s.pool)

	r.Mount("/api/v1", api)

	return s
}

func (s *Server) Handler() http.Handler {
	return withTimeout(s.router, 15*time.Second)
}

// withTimeout ограничивает время обработки запроса для защиты от зависаний.
func withTimeout(next http.Handler, d time.Duration) http.Handler {
	return http.TimeoutHandler(next, d, `{"error":{"code":"timeout","message":"request timeout"}}`)
}

