package app

import (
	"forum/api"
	"forum/internal/context"
	"forum/internal/types"
	"forum/internal/utils"
	"log"
	"net/http"
)
func Topics(w http.ResponseWriter, r *http.Request) {
	topics, err := api.GetTopics()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	user := context.GetUserFromContext(r)
	err = RenderPage(w, r, "topics.html", struct {
		Topics []types.Topic
		User   *types.User
	}{
		Topics: topics,
		User:   user,
	})
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}
func TopicDetail(w http.ResponseWriter, r *http.Request) {
	topicID := r.URL.Path[len("/topic/"):]
	if topicID == "" {
		http.Error(w, "Topic ID required", http.StatusBadRequest)
		return
	}
	topic, err := api.GetTopic(topicID)
	if err != nil {
		http.Error(w, "Topic not found", http.StatusNotFound)
		return
	}
	posts, err := api.GetPostsByTopic(topicID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	user := context.GetUserFromContext(r)
	err = RenderPage(w, r, "topic-detail.html", struct {
		Topic *types.Topic
		Posts []types.PostWithAuthorTopicsAndComments
		User  *types.User
	}{
		Topic: topic,
		Posts: posts,
		User:  user,
	})
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}
func CreateTopic(w http.ResponseWriter, r *http.Request) {
	user := context.GetUserFromContext(r)
	if user == nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}
	
	isAdmin, err := api.IsAdmin(user.ID)
	if err != nil || !isAdmin {
		http.Error(w, "Forbidden: Admin access required", http.StatusForbidden)
		return
	}
	
	if r.Method == "POST" {
		name := r.FormValue("name")
		description := r.FormValue("description")
		if name == "" {
			RenderPage(w, r, "create-topic.html", types.Response{
				Error: "Topic name is required",
			})
			return
		}
		err = api.CreateTopic(name, description)
		if err != nil {
			RenderPage(w, r, "create-topic.html", types.Response{
				Error: err.Error(),
			})
			return
		}
		http.Redirect(w, r, "/topics", http.StatusSeeOther)
		return
	}
	err = RenderPage(w, r, "create-topic.html", types.Response{
		Error: "",
	})
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}
func CreatePostInTopic(w http.ResponseWriter, r *http.Request) {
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
		topicID := r.FormValue("topic_id")
		
		if topicID == "" {
			http.Error(w, "Topic is required", http.StatusBadRequest)
			return
		}
		
		if err := utils.ValidateTitle(title); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		
		if err := utils.ValidateContent(content); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		_, err = api.GetTopic(topicID)
		if err != nil {
			http.Error(w, "Topic not found", http.StatusNotFound)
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

		_, err = api.CreatePostWithImage(user.ID, title, content, imagePath, []string{topicID})
		if err != nil {
			log.Printf("Failed to create post: %v", err)
			http.Error(w, "Failed to create post. Please try again.", http.StatusInternalServerError)
			return
		}
		http.Redirect(w, r, "/topic/"+topicID, http.StatusSeeOther)
		return
	}
	http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
}
