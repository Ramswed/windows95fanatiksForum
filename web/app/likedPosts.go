package app

import (
	"forum/api"
	"forum/internal/context"
	"forum/internal/types"
	"net/http"
)

func LikedPosts(w http.ResponseWriter, r *http.Request) {
	user := context.GetUserFromContext(r)
	if user == nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}
	posts, err := api.GetLikedPosts(user.ID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	err = RenderPage(w, r, "liked-posts.html", struct {
		Posts []types.PostWithAuthorAndTopics
		User  *types.User
	}{
		Posts: posts,
		User:  user,
	})
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

