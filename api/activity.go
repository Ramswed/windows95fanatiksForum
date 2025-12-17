package api

import (
	"database/sql"
	"log"
	"time"

	"forum/internal/database"
	"forum/internal/types"
)

func GetUserActivity(userID string) ([]types.ActivityItem, error) {
	var activities []types.ActivityItem

	posts, err := GetUserPosts(userID)
	if err != nil {
		log.Printf("Failed to get user posts: %v", err)
	} else {
		for _, post := range posts {
			activities = append(activities, types.ActivityItem{
				Type:      "post_created",
				Post:      &post.Post,
				PostTitle: post.Title,
				CreatedAt: post.CreatedAt,
			})
		}
	}

	rows, err := database.DB.Query(`
		SELECT p.id, p.author_id, p.title, p.content, p.image_path, p.likes, p.dislikes, 
		       p.created_at, p.updated_at, pl.created_at as like_date
		FROM posts p
		INNER JOIN post_likes pl ON p.id = pl.post_id
		WHERE pl.user_id = ? AND pl.is_like = true
		ORDER BY pl.created_at DESC
	`, userID)
	if err != nil {
		log.Printf("Failed to get liked posts: %v", err)
	} else {
		defer rows.Close()
		for rows.Next() {
			var post types.Post
			var imagePath sql.NullString
			var likeDate time.Time
			err = rows.Scan(&post.ID, &post.AuthorID, &post.Title, &post.Content, &imagePath,
				&post.Likes, &post.Dislikes, &post.CreatedAt, &post.UpdatedAt, &likeDate)
			if err != nil {
				log.Printf("Failed to scan liked post: %v", err)
				continue
			}
			if imagePath.Valid {
				post.ImagePath = imagePath.String
			}
			activities = append(activities, types.ActivityItem{
				Type:      "post_liked",
				Post:      &post,
				PostTitle: post.Title,
				CreatedAt: likeDate,
			})
		}
	}

	rows, err = database.DB.Query(`
		SELECT p.id, p.author_id, p.title, p.content, p.image_path, p.likes, p.dislikes, 
		       p.created_at, p.updated_at, pl.created_at as dislike_date
		FROM posts p
		INNER JOIN post_likes pl ON p.id = pl.post_id
		WHERE pl.user_id = ? AND pl.is_like = false
		ORDER BY pl.created_at DESC
	`, userID)
	if err != nil {
		log.Printf("Failed to get disliked posts: %v", err)
	} else {
		defer rows.Close()
		for rows.Next() {
			var post types.Post
			var imagePath sql.NullString
			var dislikeDate time.Time
			err = rows.Scan(&post.ID, &post.AuthorID, &post.Title, &post.Content, &imagePath,
				&post.Likes, &post.Dislikes, &post.CreatedAt, &post.UpdatedAt, &dislikeDate)
			if err != nil {
				log.Printf("Failed to scan disliked post: %v", err)
				continue
			}
			if imagePath.Valid {
				post.ImagePath = imagePath.String
			}
			activities = append(activities, types.ActivityItem{
				Type:      "post_disliked",
				Post:      &post,
				PostTitle: post.Title,
				CreatedAt: dislikeDate,
			})
		}
	}

	rows, err = database.DB.Query(`
		SELECT c.id, c.post_id, c.author_id, c.content, c.likes, c.dislikes, 
		       c.created_at, c.updated_at, p.title as post_title
		FROM comments c
		INNER JOIN posts p ON c.post_id = p.id
		WHERE c.author_id = ?
		ORDER BY c.created_at DESC
	`, userID)
	if err != nil {
		log.Printf("Failed to get user comments: %v", err)
	} else {
		defer rows.Close()
		for rows.Next() {
			var comment types.Comment
			var postTitle string
			err = rows.Scan(&comment.ID, &comment.PostID, &comment.AuthorID, &comment.Content,
				&comment.Likes, &comment.Dislikes, &comment.CreatedAt, &comment.UpdatedAt, &postTitle)
			if err != nil {
				log.Printf("Failed to scan comment: %v", err)
				continue
			}
			activities = append(activities, types.ActivityItem{
				Type:      "comment_created",
				Comment:   &comment,
				PostTitle: postTitle,
				CreatedAt: comment.CreatedAt,
			})
		}
	}

	rows, err = database.DB.Query(`
		SELECT c.id, c.post_id, c.author_id, c.content, c.likes, c.dislikes, 
		       c.created_at, c.updated_at, cl.created_at as like_date, p.title as post_title
		FROM comments c
		INNER JOIN comment_likes cl ON c.id = cl.comment_id
		INNER JOIN posts p ON c.post_id = p.id
		WHERE cl.user_id = ? AND cl.is_like = true
		ORDER BY cl.created_at DESC
	`, userID)
	if err != nil {
		log.Printf("Failed to get liked comments: %v", err)
	} else {
		defer rows.Close()
		for rows.Next() {
			var comment types.Comment
			var likeDate time.Time
			var postTitle string
			err = rows.Scan(&comment.ID, &comment.PostID, &comment.AuthorID, &comment.Content,
				&comment.Likes, &comment.Dislikes, &comment.CreatedAt, &comment.UpdatedAt, &likeDate, &postTitle)
			if err != nil {
				log.Printf("Failed to scan liked comment: %v", err)
				continue
			}
			activities = append(activities, types.ActivityItem{
				Type:      "comment_liked",
				Comment:   &comment,
				PostTitle: postTitle,
				CreatedAt: likeDate,
			})
		}
	}

	rows, err = database.DB.Query(`
		SELECT c.id, c.post_id, c.author_id, c.content, c.likes, c.dislikes, 
		       c.created_at, c.updated_at, cl.created_at as dislike_date, p.title as post_title
		FROM comments c
		INNER JOIN comment_likes cl ON c.id = cl.comment_id
		INNER JOIN posts p ON c.post_id = p.id
		WHERE cl.user_id = ? AND cl.is_like = false
		ORDER BY cl.created_at DESC
	`, userID)
	if err != nil {
		log.Printf("Failed to get disliked comments: %v", err)
	} else {
		defer rows.Close()
		for rows.Next() {
			var comment types.Comment
			var dislikeDate time.Time
			var postTitle string
			err = rows.Scan(&comment.ID, &comment.PostID, &comment.AuthorID, &comment.Content,
				&comment.Likes, &comment.Dislikes, &comment.CreatedAt, &comment.UpdatedAt, &dislikeDate, &postTitle)
			if err != nil {
				log.Printf("Failed to scan disliked comment: %v", err)
				continue
			}
			activities = append(activities, types.ActivityItem{
				Type:      "comment_disliked",
				Comment:   &comment,
				PostTitle: postTitle,
				CreatedAt: dislikeDate,
			})
		}
	}

	for i := 0; i < len(activities)-1; i++ {
		for j := 0; j < len(activities)-i-1; j++ {
			if activities[j].CreatedAt.Before(activities[j+1].CreatedAt) {
				activities[j], activities[j+1] = activities[j+1], activities[j]
			}
		}
	}

	return activities, nil
}

