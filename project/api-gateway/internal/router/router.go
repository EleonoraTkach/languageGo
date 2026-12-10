package router

import (
	"net/http"
	"time"

	"api-gateway/internal/handler"
	"api-gateway/internal/middleware"
)

type Router struct {
	server      *handler.Server
	authHandler *handler.AuthHandler
	jwtSecret   string
}

func NewRouter(
	server *handler.Server,
	authHandler *handler.AuthHandler,
	jwtSecret string,
) *Router {
	return &Router{
		server:      server,
		authHandler: authHandler,
		jwtSecret:   jwtSecret,
	}
}

func (rt *Router) SetupRoutes() http.Handler {
	rootMux := http.NewServeMux()

	rootMux.HandleFunc("/api/auth/register", rt.authHandler.Register)
	rootMux.HandleFunc("/api/auth/login", rt.authHandler.Login)
	rootMux.HandleFunc("/ping", handler.Ping)

	protectedMux := http.NewServeMux()

	protectedMux.HandleFunc("/api/auth/me", handler.AuthMe)

	protectedMux.HandleFunc("/api/transactions", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPost:
			rt.server.CreateTransaction(w, r)
		case http.MethodGet:
			rt.server.ListTransactions(w, r)
		default:
			w.Header().Set("Allow", "GET, POST")
			handler.WriteJSON(w, http.StatusMethodNotAllowed, map[string]string{
				"error": "method not allowed",
			})
		}
	})

	protectedMux.HandleFunc("/api/budgets", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			rt.server.ListBudgets(w, r)
		case http.MethodPost:
			rt.server.CreateBudget(w, r)
		default:
			w.Header().Set("Allow", "GET, POST")
			handler.WriteJSON(w, http.StatusMethodNotAllowed, map[string]string{
				"error": "method not allowed",
			})
		}
	})

	protectedMux.HandleFunc("/api/transactions/bulk", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.Header().Set("Allow", "POST")
			handler.WriteJSON(w, http.StatusMethodNotAllowed, map[string]string{
				"error": "method not allowed",
			})
			return
		}

		rt.server.BulkImportTransactions(w, r)
	})

	protectedMux.HandleFunc("/api/reports/summary", rt.server.ReportSummary)
	protectedMux.HandleFunc("/api/transactions/export.csv", rt.server.ExportTransactions)

	jwtHandler := middleware.JWTAuth(rt.jwtSecret)(protectedMux)
	rootMux.Handle("/", jwtHandler)

	handlerWithTimeout := middleware.Timeout(10 * time.Second)(rootMux)

	return middleware.Logging(handlerWithTimeout)
}
