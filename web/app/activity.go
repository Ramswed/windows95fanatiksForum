package app

import (
	"forum/api"
	"forum/internal/context"
	"forum/internal/types"
	"log"
	"net/http"
	"time"
)

type ActivityItemWithTopics struct {
	Type          string
	Post          *types.Post
	Comment       *types.Comment
	PostTitle     string
	CreatedAt     time.Time
	PostTopics    []types.Topic
	CommentTopics []types.Topic
}

func Activity(w http.ResponseWriter, r *http.Request) {
	user := context.GetUserFromContext(r)
	if user == nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	filter := r.URL.Query().Get("filter")
	if filter == "" {
		filter = "all"
	}

	activities := []types.ActivityItem{}
	likedPosts := []types.PostWithAuthorAndTopics{}
	var err error

	if filter == "liked-posts" {
		// Get only liked posts
		posts, err := api.GetLikedPosts(user.ID)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		likedPosts = posts
	} else {
		// Get all activities
		activities, err = api.GetUserActivity(user.ID)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
	}

	// Enrich activities with topics for posts and comments
	enrichedActivities := make([]ActivityItemWithTopics, len(activities))
	for i, activity := range activities {
		enrichedActivities[i] = ActivityItemWithTopics{
			Type:          activity.Type,
			Post:          activity.Post,
			Comment:       activity.Comment,
			PostTitle:     activity.PostTitle,
			CreatedAt:     activity.CreatedAt,
			PostTopics:    []types.Topic{},
			CommentTopics: []types.Topic{},
		}
		if activity.Post != nil {
			topics, err := api.GetTopicsForPost(activity.Post.ID)
			if err != nil {
				log.Printf("Failed to get topics for post %s: %v", activity.Post.ID, err)
			} else {
				enrichedActivities[i].PostTopics = topics
			}
		}
		if activity.Comment != nil {
			topics, err := api.GetTopicsForPost(activity.Comment.PostID)
			if err != nil {
				log.Printf("Failed to get topics for comment's post %s: %v", activity.Comment.PostID, err)
			} else {
				enrichedActivities[i].CommentTopics = topics
			}
		}
	}

	err = RenderPage(w, r, "activity.html", struct {
		Activities []ActivityItemWithTopics
		LikedPosts []types.PostWithAuthorAndTopics
		User       *types.User
		Filter     string
	}{
		Activities: enrichedActivities,
		LikedPosts: likedPosts,
		User:       user,
		Filter:     filter,
	})
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

