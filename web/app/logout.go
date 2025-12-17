package app
import (
	"net/http"
	"forum/api"
	"forum/internal/context"
	"forum/internal/utils"
)
func Logout(w http.ResponseWriter, r *http.Request) {
	user := context.GetUserFromContext(r)
	if user == nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}
	cookie, err := r.Cookie("session")
	if err != nil {
		http.Error(w, "No session found", http.StatusUnauthorized)
		return
	}
	err = api.DeleteSession(cookie.Value)
	if err != nil {
		http.Error(w, "Failed to delete session", http.StatusInternalServerError)
		return
	}
	http.SetCookie(w, utils.DeleteCookie("session"))
	http.Redirect(w, r, "/", http.StatusSeeOther)
}
