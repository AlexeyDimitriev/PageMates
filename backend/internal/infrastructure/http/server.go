package httpserver

import (
	"log/slog"
	"net/http"
	"time"

	"pagemates/backend/internal/application"
	"pagemates/backend/internal/infrastructure/http/generated"
	"pagemates/backend/internal/infrastructure/http/handlers"
)

func NewHandler(api *handlers.API, tokens application.TokenVerifier, logger *slog.Logger) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte("{\"status\":\"ok\"}\n"))
	})
	strict := generated.NewStrictHandlerWithOptions(api, nil, generated.StrictHTTPServerOptions{
		RequestErrorHandlerFunc: func(w http.ResponseWriter, r *http.Request, err error) {
			handlers.WriteError(w, http.StatusUnprocessableEntity, handlers.NewError(generated.VALIDATIONFAILED, "Проверьте поля запроса."))
		},
		ResponseErrorHandlerFunc: func(w http.ResponseWriter, r *http.Request, err error) {
			logger.Error("request failed", "method", r.Method, "path", r.URL.Path, "error", err)
			handlers.WriteError(w, http.StatusInternalServerError, handlers.NewError(generated.INTERNALERROR, "Не удалось выполнить запрос."))
		},
	})
	return generated.HandlerWithOptions(strict, generated.StdHTTPServerOptions{
		ErrorHandlerFunc: func(w http.ResponseWriter, r *http.Request, err error) {
			handlers.WriteError(w, http.StatusBadRequest, handlers.NewError(generated.INVALIDARGUMENT, "Некорректный параметр запроса."))
		},
		BaseURL:     "/api/v1",
		BaseRouter:  mux,
		Middlewares: []generated.MiddlewareFunc{handlers.ValidateRequestBody, handlers.Authenticate(tokens)},
	})
}

func NewServer(addr string, handler http.Handler) *http.Server {
	return &http.Server{
		Addr:              addr,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    1 << 20,
	}
}
