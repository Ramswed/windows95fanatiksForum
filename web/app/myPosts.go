package app

import (
	"forum/api"
	"forum/internal/context"
	"forum/internal/types"
	"forum/internal/utils"
	"log"
	"net/http"
)
func MyPosts(w http.ResponseWriter, r *http.Request) {
	user := context.GetUserFromContext(r)
	if user == nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}
	posts, err := api.GetUserPosts(user.ID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	topics, err := api.GetTopics()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	err = RenderPage(w, r, "my-posts.html", struct {
		Posts            []types.PostWithAuthorAndTopics
		Topics           []types.Topic
		Error            string
		SavedTitle       string
		SavedContent     string
		SelectedTopicIDs map[string]bool
	}{
		Posts:            posts,
		Topics:           topics,
		Error:            "",
		SavedTitle:       "",
		SavedContent:     "",
		SelectedTopicIDs: nil,
	})
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}
func CreatePostFromMyPosts(w http.ResponseWriter, r *http.Request) {
	user := context.GetUserFromContext(r)
	if user == nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}
	if r.Method == "POST" {
		err := r.ParseMultipartForm(25 << 20)
		if err != nil {
			log.Printf("Failed to parse multipart form: %v", err)
			http.Error(w, "Failed to process form data. Please try again.", http.StatusBadRequest)
			return
		}

		title := r.FormValue("title")
		content := r.FormValue("content")
		
		// Validation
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
		if len(topicIDs) == 0 {
			posts, err := api.GetUserPosts(user.ID)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			topics, err := api.GetTopics()
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			// Récupérer les topics qui étaient potentiellement sélectionnés (même si invalides)
			var selectedTopicIDs map[string]bool
			selectedTopicIDs = make(map[string]bool)
			for key, values := range r.Form {
				if len(key) > 6 && key[:6] == "topic_" {
					topicID := key[6:]
					if len(values) > 0 && values[0] == "on" {
						selectedTopicIDs[topicID] = true
					}
				}
			}
			err = RenderPage(w, r, "my-posts.html", struct {
				Posts            []types.PostWithAuthorAndTopics
				Topics           []types.Topic
				Error            string
				SavedTitle       string
				SavedContent     string
				SelectedTopicIDs map[string]bool
			}{
				Posts:            posts,
				Topics:           topics,
				Error:            "At least one topic must be selected",
				SavedTitle:       title,
				SavedContent:     content,
				SelectedTopicIDs: selectedTopicIDs,
			})
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
			}
			return
		}

		var imagePath string
		file, fileHeader, err := r.FormFile("image")
		if err == nil && fileHeader != nil {
			defer file.Close()
			
			imagePath, err = utils.SaveUploadedImage(fileHeader)
			if err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
		} else if err != http.ErrMissingFile {
			http.Error(w, "Error processing image upload", http.StatusBadRequest)
			return
		}

		_, err = api.CreatePostWithImage(user.ID, title, content, imagePath, topicIDs)
		if err != nil {
			log.Printf("Failed to create post: %v", err)
			http.Error(w, "Failed to create post. Please try again.", http.StatusInternalServerError)
			return
		}
		http.Redirect(w, r, "/my-posts", http.StatusSeeOther)
		return
	}
	http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
}
