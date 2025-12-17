package app

import (
	"log"
	"net/http"
	"strings"
	"time"

	"forum/api"
	"forum/internal/types"
	"forum/internal/utils"
)

func Login(w http.ResponseWriter, r *http.Request) {
	if r.Method == "POST" && r.URL.Path == "/login/username" {
		username := strings.TrimSpace(r.FormValue("username"))
		password := r.FormValue("password")
		
		// Validation côté serveur : vérifier que les champs ne sont pas vides
		if username == "" {
			RenderPage(w, r, "login.html", types.Response{
				Error: "Username is required",
			})
			return
		}
		
		if password == "" {
			RenderPage(w, r, "login.html", types.Response{
				Error: "Password is required",
			})
			return
		}
		
		userID, err := api.Login(username, password)
		if err != nil {
			RenderPage(w, r, "login.html", types.Response{
				Error: err.Error(),
			})
			return
		}
		token, err := api.CreateSession(userID)
		if err != nil {
			RenderPage(w, r, "login.html", types.Response{
				Error: "Failed to create session",
			})
			return
		}
		http.SetCookie(w, utils.CreateSecureCookie("session", token, time.Now().Add(24*time.Hour)))
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	switch r.URL.Path {
	case "/login/google":
		authURL, err := api.GetGoogleAuthURL()
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		http.Redirect(w, r, authURL, http.StatusSeeOther)
		return
	case "/login/github":
		authURL, err := api.GetGitHubAuthURL()
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		http.Redirect(w, r, authURL, http.StatusSeeOther)
		return
	case "/login/google/callback":
		code := r.URL.Query().Get("code")
		userID, err := api.GoogleAuthCallback(code)
		if err != nil {
			log.Printf("Google OAuth error: %v", err)
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		token, err := api.CreateSession(userID)
		if err != nil {
			log.Printf("Failed to create session for Google user: %v", err)
			http.Error(w, "Failed to create session", http.StatusInternalServerError)
			return
		}

		http.SetCookie(w, utils.CreateSecureCookie("session", token, time.Now().Add(24*time.Hour)))

		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	case "/login/github/callback":
		code := r.URL.Query().Get("code")
		userID, err := api.GitHubAuthCallback(code)
		if err != nil {
			log.Printf("GitHub OAuth error: %v", err)
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		token, err := api.CreateSession(userID)
		if err != nil {
			log.Printf("Failed to create session for GitHub user: %v", err)
			http.Error(w, "Failed to create session", http.StatusInternalServerError)
			return
		}

		http.SetCookie(w, utils.CreateSecureCookie("session", token, time.Now().Add(24*time.Hour)))

		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	err := RenderPage(w, r, "login.html", types.Response{
		Error: "",
	})
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}
