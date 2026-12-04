package main

import (
	"net/http"
	"os"
	"time"
)

type Router struct {
	server      *Server
	authHandler *AuthHandler
}

func NewRouter(server *Server, authHandler *AuthHandler) *Router {
	return &Router{
		server:      server,
		authHandler: authHandler,
	}
}

func (rt *Router) SetupRoutes() http.Handler {
	rootMux := http.NewServeMux()

	// Публичные маршруты Auth.
	rootMux.HandleFunc("/api/auth/register", rt.authHandler.Register)
	rootMux.HandleFunc("/api/auth/login", rt.authHandler.Login)
	rootMux.HandleFunc("/ping", pingHandler)

	// Защищённые маршруты.
	protectedMux := http.NewServeMux()

	//protectedMux.HandleFunc("/ping", pingHandler)
	protectedMux.HandleFunc("/api/auth/me", authMeHandler)

	protectedMux.HandleFunc("/api/transactions", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPost:
			rt.server.createTransactionHandler(w, r)
		case http.MethodGet:
			rt.server.listTransactionsHandler(w, r)
		default:
			w.Header().Set("Allow", "GET, POST")
			writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		}
	})

	protectedMux.HandleFunc("/api/budgets", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			rt.server.listBudgetsHandler(w, r)
		case http.MethodPost:
			rt.server.createBudgetHandler(w, r)
		default:
			w.Header().Set("Allow", "GET, POST")
			writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		}
	})

	protectedMux.HandleFunc("/api/transactions/bulk", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.Header().Set("Allow", "POST")
			writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
			return
		}
		rt.server.bulkImportTransactionsHandler(w, r)
	})

	protectedMux.HandleFunc("/api/reports/summary", rt.server.reportSummaryHandler)
	protectedMux.HandleFunc("/api/transactions/export.csv", rt.server.exportTransactionsHandler)

	jwtHandler := jwtAuthMiddleware(os.Getenv("JWT_SECRET"))(protectedMux)

	// Остальные запросы направляются в защищённый mux.
	rootMux.Handle("/", jwtHandler)

	handler := timeoutMiddleware(10 * time.Second)(rootMux)
	return loggingMiddleware(handler)
}
