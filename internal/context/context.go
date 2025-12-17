package context

import (
	"context"
	"forum/internal/database"
	"forum/internal/types"
	"net/http"
)
type Context struct {
	User *types.User
}
func WithContext(handler http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie("session")
		if err != nil {
			handler(w, r)
			return
		}
		handler(w, r.WithContext(context.WithValue(r.Context(), "user", getUserFromCookie(cookie.Value))))
	}
}
func getUserFromCookie(cookieValue string) *types.User {
	var userID string
	err := database.DB.QueryRow("SELECT user_id FROM sessions WHERE id = ? AND expires_at > datetime('now')", cookieValue).Scan(&userID)
	if err != nil {
		return nil
	}
	var user types.User
	err = database.DB.QueryRow("SELECT id, username, email, role, created_at FROM users WHERE id = ?", userID).Scan(
		&user.ID, &user.Username, &user.Email, &user.Role, &user.CreatedAt)
	if err != nil {
		return nil
	}
	return &user
}
func GetUserFromContext(r *http.Request) *types.User {
	userValue := r.Context().Value("user")
	if userValue != nil {
		return userValue.(*types.User)
	}
	return nil
}
