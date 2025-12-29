package middleware

import (
	"context"
	"evermos-backend/pkg/utils"
	"net/http"
)

type contextKey string

const UserIDKey contextKey = "userID"
const IsAdminKey contextKey = "isAdmin"

// AuthMiddleware validates JWT token
func AuthMiddleware(jwtSecret string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			tokenString := utils.ExtractToken(r)
			
			if tokenString == "" {
				utils.ErrorResponse(w, http.StatusUnauthorized, []string{"Unauthorized"})
				return
			}

			claims, err := utils.ValidateToken(tokenString, jwtSecret)
			if err != nil {
				utils.ErrorResponse(w, http.StatusUnauthorized, []string{"Unauthorized"})
				return
			}

			// Add user info to context
			ctx := context.WithValue(r.Context(), UserIDKey, claims.UserID)
			ctx = context.WithValue(ctx, IsAdminKey, claims.IsAdmin)
			
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// AdminOnly middleware checks if user is admin
func AdminOnly() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			isAdmin, ok := r.Context().Value(IsAdminKey).(bool)
			if !ok || !isAdmin {
				utils.ErrorResponse(w, http.StatusUnauthorized, []string{"Unauthorized"})
				return
			}
			
			next.ServeHTTP(w, r)
		})
	}
}

// GetUserIDFromContext extracts user ID from context
func GetUserIDFromContext(ctx context.Context) (uint, bool) {
	userID, ok := ctx.Value(UserIDKey).(uint)
	return userID, ok
}

// GetIsAdminFromContext extracts isAdmin from context
func GetIsAdminFromContext(ctx context.Context) (bool, bool) {
	isAdmin, ok := ctx.Value(IsAdminKey).(bool)
	return isAdmin, ok
}
