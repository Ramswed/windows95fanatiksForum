package app

import (
	"fmt"
	"forum/api"
	"forum/internal/context"
	"forum/internal/types"
	"forum/internal/utils"
	"log"
	"net/http"
)

func EditPost(w http.ResponseWriter, r *http.Request) {
	user := context.GetUserFromContext(r)
	if user == nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	postID := r.URL.Query().Get("id")
	if postID == "" {
		http.Error(w, "Post ID required", http.StatusBadRequest)
		return
	}

	post, err := api.GetPostByID(postID)
	if err != nil {
		http.Error(w, "Post not found", http.StatusNotFound)
		return
	}

	if post.Author.ID != user.ID {
		http.Error(w, "Unauthorized: you can only edit your own posts", http.StatusForbidden)
		return
	}

	if r.Method == "POST" {
		title := r.FormValue("title")
		content := r.FormValue("content")

		if err := utils.ValidateTitle(title); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		if err := utils.ValidateContent(content); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		var topicIDs []string
		for key, values := range r.Form {
			if len(key) > 6 && key[:6] == "topic_" && len(values) > 0 && values[0] == "on" {
				topicID := key[6:]
				topicIDs = append(topicIDs, topicID)
			}
		}

		err = api.UpdatePost(postID, user.ID, title, content, topicIDs)
		if err != nil {
			log.Printf("Failed to update post: %v", err)
			http.Error(w, "Failed to update post. Please try again.", http.StatusInternalServerError)
			return
		}

		if len(post.Topics) > 0 {
			http.Redirect(w, r, fmt.Sprintf("/topic/%s", post.Topics[0].ID), http.StatusSeeOther)
		} else {
			http.Redirect(w, r, "/", http.StatusSeeOther)
		}
		return
	}

	topics, err := api.GetTopics()
	if err != nil {
		log.Printf("Failed to get topics: %v", err)
		topics = []types.Topic{}
	}

	err = RenderPage(w, r, "edit-post.html", struct {
		Post   types.PostWithDetails
		Topics []types.Topic
		User   *types.User
	}{
		Post:   post,
		Topics: topics,
		User:   user,
	})
	if err != nil {
		log.Printf("Failed to render edit-post page: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
}

func EditComment(w http.ResponseWriter, r *http.Request) {
	user := context.GetUserFromContext(r)
	if user == nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	commentID := r.URL.Query().Get("id")
	if commentID == "" {
		http.Error(w, "Comment ID required", http.StatusBadRequest)
		return
	}

	comment, err := api.GetCommentByID(commentID)
	if err != nil {
		http.Error(w, "Comment not found", http.StatusNotFound)
		return
	}

	if comment.Author.ID != user.ID {
		http.Error(w, "Unauthorized: you can only edit your own comments", http.StatusForbidden)
		return
	}

	if r.Method == "POST" {
		content := r.FormValue("content")
		if content == "" {
			http.Error(w, "Content is required", http.StatusBadRequest)
			return
		}

		if err := utils.ValidateComment(content); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		err = api.UpdateComment(commentID, user.ID, content)
		if err != nil {
			log.Printf("Failed to update comment: %v", err)
			http.Error(w, "Failed to update comment. Please try again.", http.StatusInternalServerError)
			return
		}

		post, err := api.GetPostByID(comment.PostID)
		if err == nil && len(post.Topics) > 0 {
			http.Redirect(w, r, fmt.Sprintf("/topic/%s", post.Topics[0].ID), http.StatusSeeOther)
		} else {
			http.Redirect(w, r, "/", http.StatusSeeOther)
		}
		return
	}

	err = RenderPage(w, r, "edit-comment.html", struct {
		Comment types.CommentWithAuthor
		User    *types.User
	}{
		Comment: comment,
		User:    user,
	})
	if err != nil {
		log.Printf("Failed to render edit-comment page: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
}

