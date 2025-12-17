package app
import (
	"encoding/json"
	"log"
	"net/http"
	"forum/api"
	"forum/internal/context"
	"forum/internal/utils"
)
func CreateComment(w http.ResponseWriter, r *http.Request) {
	user := context.GetUserFromContext(r)
	if user == nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}
	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	postID := r.FormValue("post_id")
	content := r.FormValue("content")
	
	if postID == "" {
		http.Error(w, "Post ID is required", http.StatusBadRequest)
		return
	}
	
	if err := utils.ValidateComment(content); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	
	if r.Header.Get("X-Requested-With") == "XMLHttpRequest" || r.Header.Get("Accept") == "application/json" {
		comment, err := api.CreateCommentWithDetails(postID, user.ID, content)
		if err != nil {
			log.Printf("Failed to create comment: %v", err)
			http.Error(w, "Failed to create comment. Please try again.", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": true,
			"comment": comment,
		})
		return
	}
	
	_, err := api.CreateComment(postID, user.ID, content)
	if err != nil {
		log.Printf("Failed to create comment: %v", err)
		http.Error(w, "Failed to create comment. Please try again.", http.StatusInternalServerError)
		return
	}
	utils.SafeRedirect(w, r, "/")
}
func DeleteComment(w http.ResponseWriter, r *http.Request) {
	user := context.GetUserFromContext(r)
	if user == nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}
	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	commentID := r.FormValue("comment_id")
	if commentID == "" {
		http.Error(w, "Comment ID required", http.StatusBadRequest)
		return
	}
	err := api.DeleteComment(commentID, user.ID)
	if err != nil {
		log.Printf("Failed to delete comment: %v", err)
		http.Error(w, "Failed to delete comment. Please try again.", http.StatusInternalServerError)
		return
	}
	if r.Header.Get("X-Requested-With") == "XMLHttpRequest" || r.Header.Get("Accept") == "application/json" {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"success": true}`))
		return
	}
	utils.SafeRedirect(w, r, "/")
}
