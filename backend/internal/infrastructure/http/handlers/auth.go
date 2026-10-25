package handlers

import (
	"context"
	"net/http"
	"strings"

	"pagemates/backend/internal/application"
	"pagemates/backend/internal/infrastructure/http/generated"
)

type userIDKey struct{}

func Authenticate(tokens application.TokenVerifier) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Cache-Control", "no-store")
			if r.Method == http.MethodPost && (r.URL.Path == "/api/v1/auth/register" || r.URL.Path == "/api/v1/auth/login") {
				next.ServeHTTP(w, r)
				return
			}
			values := r.Header.Values("Authorization")
			if len(values) != 1 {
				writeUnauthorized(w)
				return
			}
			parts := strings.Fields(values[0])
			if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
				writeUnauthorized(w)
				return
			}
			userID, err := tokens.Verify(parts[1])
			if err != nil {
				writeUnauthorized(w)
				return
			}
			next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), userIDKey{}, userID)))
		})
	}
}

func unauthorizedResponse() generated.UnauthorizedJSONResponse {
	scheme := "Bearer"
	return generated.UnauthorizedJSONResponse{
		Body:    NewError(generated.UNAUTHORIZED, "Необходима авторизация."),
		Headers: generated.UnauthorizedResponseHeaders{WWWAuthenticate: &scheme},
	}
}

func writeUnauthorized(w http.ResponseWriter) {
	w.Header().Set("WWW-Authenticate", "Bearer")
	WriteError(w, http.StatusUnauthorized, unauthorizedResponse().Body)
}
