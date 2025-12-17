package app

import (
	"forum/api"
	"forum/internal/context"
	"forum/internal/types"
	"net/http"
)

type ProfileData struct {
	User        *types.User
	IsOwnProfile bool
}

func Profile(w http.ResponseWriter, r *http.Request) {
	username := r.URL.Path[len("/profile/"):]
	currentUser := context.GetUserFromContext(r)
	
	if username == "" {
		if currentUser == nil {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}
		err := RenderPage(w, r, "profile.html", ProfileData{
			User:        currentUser,
			IsOwnProfile: true,
		})
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		return
	}
	user, err := api.GetUserByUsername(username)
	if err != nil {
		http.Error(w, "User not found", http.StatusNotFound)
		return
	}
	
	isOwnProfile := false
	if currentUser != nil && currentUser.ID == user.ID {
		isOwnProfile = true
	}
	
	err = RenderPage(w, r, "profile.html", ProfileData{
		User:        user,
		IsOwnProfile: isOwnProfile,
	})
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}
