package app
import (
	"net/http"
	"forum/api"
	"forum/internal/context"
	"forum/internal/types"
)
func Home(w http.ResponseWriter, r *http.Request) {
	posts, err := api.GetPosts()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	user := context.GetUserFromContext(r)
	err = RenderPage(w, r, "home.html", struct {
		Posts []types.PostWithAuthorTopicsAndComments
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
