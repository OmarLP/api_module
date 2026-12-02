package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/OmarLP/api_module/pkg/authorization"
	"github.com/OmarLP/api_module/pkg/utils"
)

type contextKey string

const UserKey contextKey = "user_claims"

// intercepta peticiones http a rutas protegidas
func AuthMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var tokenStr string

		// 1. Prioridad: cookie HttpOnly access_token
		if cookie, err := r.Cookie("access_token"); err == nil && strings.TrimSpace(cookie.Value) != "" {
			tokenStr = strings.TrimSpace(cookie.Value)
		} else {
			// 2. Respaldo: header Authorization "Bearer <token>"
			authHeader := r.Header.Get("Authorization")
			if authHeader == "" {
				utils.RespondError(w, http.StatusUnauthorized, "authentication token is required")
				return
			}

			parts := strings.Split(authHeader, " ")
			if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" || strings.TrimSpace(parts[1]) == "" {
				utils.RespondError(w, http.StatusUnauthorized, "invalid authorization format")
				return
			}
			tokenStr = strings.TrimSpace(parts[1])
		}

		// Validar el token y comprobar expiración
		claims, err := authorization.ValidateToken(tokenStr)
		if err != nil {
			utils.RespondError(w, http.StatusUnauthorized, "invalid or expired token")
			return
		}

		// Pasar los claims al contexto de la aplicación
		ctx := context.WithValue(r.Context(), UserKey, claims)
		next.ServeHTTP(w, r.WithContext(ctx))
	}
}
