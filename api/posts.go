package api

import (
	"database/sql"
	"fmt"
	"log"

	"forum/internal/database"
	"forum/internal/types"
	"forum/internal/utils"

	"github.com/google/uuid"
)

func GetPosts() ([]types.PostWithAuthorTopicsAndComments, error) {
	rows, err := database.DB.Query(`
		SELECT p.id, p.author_id, p.title, p.content, p.image_path, p.likes, p.dislikes, 
		       p.created_at, p.updated_at
		FROM posts p 
		ORDER BY p.created_at DESC
	`)
	if err != nil {
		log.Printf("Failed to get posts: %v", err)
		return nil, err
	}
	defer rows.Close()
	var posts []types.PostWithAuthorTopicsAndComments
	for rows.Next() {
		var post types.Post
		var imagePath sql.NullString
		err = rows.Scan(&post.ID, &post.AuthorID, &post.Title, &post.Content, &imagePath,
			&post.Likes, &post.Dislikes, &post.CreatedAt, &post.UpdatedAt)
		if err != nil {
			log.Printf("Failed to scan post: %v", err)
			continue
		}
		if imagePath.Valid {
			post.ImagePath = imagePath.String
		} else {
			post.ImagePath = ""
		}
		author, err := GetUser(post.AuthorID)
		if err != nil {
			log.Printf("Failed to get author: %v", err)
			continue
		}
		topics, err := GetTopicsForPost(post.ID)
		if err != nil {
			log.Printf("Failed to get topics for post %s: %v", post.ID, err)
			topics = []types.Topic{}
		}
		comments, err := GetCommentsByPost(post.ID)
		if err != nil {
			log.Printf("Failed to get comments for post %s: %v", post.ID, err)
			comments = []types.CommentWithAuthor{}
		}
		posts = append(posts, types.PostWithAuthorTopicsAndComments{
			Post:     post,
			Author:   author,
			Topics:   topics,
			Comments: comments,
		})
	}
	return posts, nil
}

func GetPostByID(id string) (types.PostWithDetails, error) {
	row := database.DB.QueryRow(`
		SELECT p.id, p.author_id, p.title, p.content, p.image_path, p.likes, p.dislikes, 
		       p.created_at, p.updated_at
		FROM posts p 
		WHERE p.id = ?
	`, id)
	var post types.Post
	var imagePath sql.NullString
	err := row.Scan(&post.ID, &post.AuthorID, &post.Title, &post.Content, &imagePath,
		&post.Likes, &post.Dislikes, &post.CreatedAt, &post.UpdatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return types.PostWithDetails{}, fmt.Errorf("post not found")
		}
		log.Printf("Failed to get post: %v", err)
		return types.PostWithDetails{}, err
	}
	if imagePath.Valid {
		post.ImagePath = imagePath.String
	} else {
		post.ImagePath = ""
	}
	author, err := GetUser(post.AuthorID)
	if err != nil {
		log.Printf("Failed to get author: %v", err)
		return types.PostWithDetails{}, err
	}
	comments, err := GetCommentsByPost(id)
	if err != nil {
		log.Printf("Failed to get comments: %v", err)
		return types.PostWithDetails{}, err
	}
	topics, err := GetTopicsForPost(id)
	if err != nil {
		log.Printf("Failed to get topics: %v", err)
		return types.PostWithDetails{}, err
	}
	return types.PostWithDetails{
		Post:     post,
		Author:   author,
		Comments: comments,
		Topics:   topics,
	}, nil
}

func CreatePost(authorID, title, content string, topicIDs []string) (string, error) {
	return CreatePostWithImage(authorID, title, content, "", topicIDs)
}

func CreatePostWithImage(authorID, title, content, imagePath string, topicIDs []string) (string, error) {
	postID := uuid.New().String()
	_, err := database.DB.Exec(`
		INSERT INTO posts (id, author_id, title, content, image_path, likes, dislikes, created_at, updated_at) 
		VALUES (?, ?, ?, ?, ?, 0, 0, datetime('now'), datetime('now'))
	`, postID, authorID, title, content, imagePath)
	if err != nil {
		log.Printf("Failed to create post: %v", err)
		return "", err
	}
	for _, topicID := range topicIDs {
		err = AssignPostToTopic(postID, topicID)
		if err != nil {
			log.Printf("Failed to assign post to topic: %v", err)
		}
	}
	return postID, nil
}

func DeletePost(postID, userID string) error {
	var authorID string
	var imagePath string
	err := database.DB.QueryRow("SELECT author_id, image_path FROM posts WHERE id = ?", postID).Scan(&authorID, &imagePath)
	if err != nil {
		log.Printf("Failed to get post author: %v", err)
		return err
	}
	
	user, err := GetUser(userID)
	if err != nil {
		return fmt.Errorf("unauthorized: user not found")
	}
	
	if authorID != userID && user.Role != types.RoleModerator && user.Role != types.RoleAdmin {
		return fmt.Errorf("unauthorized: you can only delete your own posts")
	}

	if imagePath != "" {
		if err := utils.DeleteImageFile(imagePath); err != nil {
			log.Printf("Failed to delete image file %s: %v", imagePath, err)
		}
	}

	_, err = database.DB.Exec("DELETE FROM post_topics WHERE post_id = ?", postID)
	if err != nil {
		log.Printf("Failed to delete post topics: %v", err)
		return err
	}

	_, err = database.DB.Exec("DELETE FROM posts WHERE id = ?", postID)
	if err != nil {
		log.Printf("Failed to delete post: %v", err)
		return err
	}

	return nil
}

func UpdatePost(postID, userID, title, content string, topicIDs []string) error {
	var authorID string
	err := database.DB.QueryRow("SELECT author_id FROM posts WHERE id = ?", postID).Scan(&authorID)
	if err != nil {
		log.Printf("Failed to get post author: %v", err)
		return err
	}
	if authorID != userID {
		return fmt.Errorf("unauthorized: you can only edit your own posts")
	}

	_, err = database.DB.Exec(`
		UPDATE posts 
		SET title = ?, content = ?, updated_at = datetime('now')
		WHERE id = ?
	`, title, content, postID)
	if err != nil {
		log.Printf("Failed to update post: %v", err)
		return err
	}

	_, err = database.DB.Exec("DELETE FROM post_topics WHERE post_id = ?", postID)
	if err != nil {
		log.Printf("Failed to delete old post topics: %v", err)
		return err
	}

	for _, topicID := range topicIDs {
		err = AssignPostToTopic(postID, topicID)
		if err != nil {
			log.Printf("Failed to assign post to topic: %v", err)
		}
	}

	return nil
}

func GetUserPosts(userID string) ([]types.PostWithAuthorAndTopics, error) {
	rows, err := database.DB.Query(`
		SELECT p.id, p.author_id, p.title, p.content, p.image_path, p.likes, p.dislikes, 
		       p.created_at, p.updated_at
		FROM posts p 
		WHERE p.author_id = ?
		ORDER BY p.created_at DESC
	`, userID)
	if err != nil {
		log.Printf("Failed to get user posts: %v", err)
		return nil, err
	}
	defer rows.Close()
	var posts []types.PostWithAuthorAndTopics
	for rows.Next() {
		var post types.Post
		var imagePath sql.NullString
		err = rows.Scan(&post.ID, &post.AuthorID, &post.Title, &post.Content, &imagePath,
			&post.Likes, &post.Dislikes, &post.CreatedAt, &post.UpdatedAt)
		if err != nil {
			log.Printf("Failed to scan post: %v", err)
			continue
		}
		if imagePath.Valid {
			post.ImagePath = imagePath.String
		} else {
			post.ImagePath = ""
		}
		author, err := GetUser(post.AuthorID)
		if err != nil {
			log.Printf("Failed to get author: %v", err)
			continue
		}
		topics, err := GetTopicsForPost(post.ID)
		if err != nil {
			log.Printf("Failed to get topics for post %s: %v", post.ID, err)
			topics = []types.Topic{}
		}
		posts = append(posts, types.PostWithAuthorAndTopics{
			Post:   post,
			Author: author,
			Topics: topics,
		})
	}
	return posts, nil
}

func GetLikedPosts(userID string) ([]types.PostWithAuthorAndTopics, error) {
	rows, err := database.DB.Query(`
		SELECT p.id, p.author_id, p.title, p.content, p.image_path, p.likes, p.dislikes, 
		       p.created_at, p.updated_at
		FROM posts p 
		INNER JOIN post_likes pl ON p.id = pl.post_id
		WHERE pl.user_id = ? AND pl.is_like = true
		ORDER BY pl.created_at DESC
	`, userID)
	if err != nil {
		log.Printf("Failed to get liked posts: %v", err)
		return nil, err
	}
	defer rows.Close()
	var posts []types.PostWithAuthorAndTopics
	for rows.Next() {
		var post types.Post
		var imagePath sql.NullString
		err = rows.Scan(&post.ID, &post.AuthorID, &post.Title, &post.Content, &imagePath,
			&post.Likes, &post.Dislikes, &post.CreatedAt, &post.UpdatedAt)
		if err != nil {
			log.Printf("Failed to scan post: %v", err)
			continue
		}
		if imagePath.Valid {
			post.ImagePath = imagePath.String
		} else {
			post.ImagePath = ""
		}
		author, err := GetUser(post.AuthorID)
		if err != nil {
			log.Printf("Failed to get author: %v", err)
			continue
		}
		topics, err := GetTopicsForPost(post.ID)
		if err != nil {
			log.Printf("Failed to get topics for post %s: %v", post.ID, err)
			topics = []types.Topic{}
		}
		posts = append(posts, types.PostWithAuthorAndTopics{
			Post:   post,
			Author: author,
			Topics: topics,
		})
	}
	return posts, nil
}

func LikePost(postID, userID string) error {
	var isLike bool
	err := database.DB.QueryRow(`
		SELECT is_like FROM post_likes 
		WHERE user_id = ? AND post_id = ?
	`, userID, postID).Scan(&isLike)
	if err == sql.ErrNoRows {
		_, err = database.DB.Exec(`
			INSERT INTO post_likes (user_id, post_id, is_like, created_at) 
			VALUES (?, ?, true, datetime('now'))
		`, userID, postID)
		if err != nil {
			log.Printf("Failed to create post like: %v", err)
			return err
		}
		_, err = database.DB.Exec(`
			UPDATE posts SET likes = likes + 1 WHERE id = ?
		`, postID)
		if err != nil {
			log.Printf("Failed to update post likes count: %v", err)
			return err
		}
		if err := CreatePostLikeNotification(postID, userID); err != nil {
			log.Printf("Failed to create post like notification: %v", err)
		}
	} else if err != nil {
		log.Printf("Failed to check existing post like: %v", err)
		return err
	} else if isLike {
		_, err = database.DB.Exec(`
			DELETE FROM post_likes WHERE user_id = ? AND post_id = ?
		`, userID, postID)
		if err != nil {
			log.Printf("Failed to remove post like: %v", err)
			return err
		}
		_, err = database.DB.Exec(`
			UPDATE posts SET likes = likes - 1 WHERE id = ?
		`, postID)
		if err != nil {
			log.Printf("Failed to update post likes count: %v", err)
			return err
		}
	} else if !isLike {
		_, err = database.DB.Exec(`
			UPDATE post_likes SET is_like = true, created_at = datetime('now')
			WHERE user_id = ? AND post_id = ?
		`, userID, postID)
		if err != nil {
			log.Printf("Failed to update post like: %v", err)
			return err
		}
		_, err = database.DB.Exec(`
			UPDATE posts SET dislikes = dislikes - 1, likes = likes + 1 WHERE id = ?
		`, postID)
		if err != nil {
			log.Printf("Failed to update post counts: %v", err)
			return err
		}
		if err := CreatePostLikeNotification(postID, userID); err != nil {
			log.Printf("Failed to create post like notification: %v", err)
		}
	}
	return nil
}

func DislikePost(postID, userID string) error {
	var isLike bool
	err := database.DB.QueryRow(`
		SELECT is_like FROM post_likes 
		WHERE user_id = ? AND post_id = ?
	`, userID, postID).Scan(&isLike)
	if err == sql.ErrNoRows {
		_, err = database.DB.Exec(`
			INSERT INTO post_likes (user_id, post_id, is_like, created_at) 
			VALUES (?, ?, false, datetime('now'))
		`, userID, postID)
		if err != nil {
			log.Printf("Failed to create post dislike: %v", err)
			return err
		}
		_, err = database.DB.Exec(`
			UPDATE posts SET dislikes = dislikes + 1 WHERE id = ?
		`, postID)
		if err != nil {
			log.Printf("Failed to update post dislikes count: %v", err)
			return err
		}
		if err := CreatePostDislikeNotification(postID, userID); err != nil {
			log.Printf("Failed to create post dislike notification: %v", err)
		}
	} else if err != nil {
		log.Printf("Failed to check existing post dislike: %v", err)
		return err
	} else if isLike {
		_, err = database.DB.Exec(`
			UPDATE post_likes SET is_like = false, created_at = datetime('now')
			WHERE user_id = ? AND post_id = ?
		`, userID, postID)
		if err != nil {
			log.Printf("Failed to update post dislike: %v", err)
			return err
		}
		_, err = database.DB.Exec(`
			UPDATE posts SET likes = likes - 1, dislikes = dislikes + 1 WHERE id = ?
		`, postID)
		if err != nil {
			log.Printf("Failed to update post counts: %v", err)
			return err
		}
		if err := CreatePostDislikeNotification(postID, userID); err != nil {
			log.Printf("Failed to create post dislike notification: %v", err)
		}
	} else if !isLike {
		_, err = database.DB.Exec(`
			DELETE FROM post_likes WHERE user_id = ? AND post_id = ?
		`, userID, postID)
		if err != nil {
			log.Printf("Failed to remove post dislike: %v", err)
			return err
		}
		_, err = database.DB.Exec(`
			UPDATE posts SET dislikes = dislikes - 1 WHERE id = ?
		`, postID)
		if err != nil {
			log.Printf("Failed to update post dislikes count: %v", err)
			return err
		}
	}
	return nil
}

func GetPostCounts(postID string) (likes, dislikes int, err error) {
	err = database.DB.QueryRow(`
		SELECT likes, dislikes FROM posts WHERE id = ?
	`, postID).Scan(&likes, &dislikes)
	if err != nil {
		log.Printf("Failed to get post counts: %v", err)
		return 0, 0, err
	}
	return likes, dislikes, nil
}
