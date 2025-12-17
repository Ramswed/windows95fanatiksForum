package api
import (
	"database/sql"
	"fmt"
	"log"
	"forum/internal/database"
	"forum/internal/types"
	"github.com/google/uuid"
)
func GetCommentsByPost(postID string) ([]types.CommentWithAuthor, error) {
	rows, err := database.DB.Query(`
		SELECT c.id, c.post_id, c.author_id, c.content, c.likes, c.dislikes, 
		       c.created_at, c.updated_at
		FROM comments c
		WHERE c.post_id = ?
		ORDER BY c.created_at ASC
	`, postID)
	if err != nil {
		log.Printf("Failed to get comments for post %s: %v", postID, err)
		return nil, err
	}
	defer rows.Close()
	var comments []types.CommentWithAuthor
	for rows.Next() {
		var comment types.Comment
		err = rows.Scan(&comment.ID, &comment.PostID, &comment.AuthorID, &comment.Content,
			&comment.Likes, &comment.Dislikes, &comment.CreatedAt, &comment.UpdatedAt)
		if err != nil {
			log.Printf("Failed to scan comment: %v", err)
			continue
		}
		author, err := GetUser(comment.AuthorID)
		if err != nil {
			log.Printf("Failed to get author for comment %s: %v", comment.ID, err)
			continue
		}
		comments = append(comments, types.CommentWithAuthor{
			Comment: comment,
			Author:  author,
		})
	}
	return comments, nil
}
func GetCommentByID(id string) (types.CommentWithAuthor, error) {
	row := database.DB.QueryRow(`
		SELECT c.id, c.post_id, c.author_id, c.content, c.likes, c.dislikes, 
		       c.created_at, c.updated_at
		FROM comments c
		WHERE c.id = ?
	`, id)
	var comment types.Comment
	err := row.Scan(&comment.ID, &comment.PostID, &comment.AuthorID, &comment.Content,
		&comment.Likes, &comment.Dislikes, &comment.CreatedAt, &comment.UpdatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return types.CommentWithAuthor{}, fmt.Errorf("comment not found")
		}
		log.Printf("Failed to get comment: %v", err)
		return types.CommentWithAuthor{}, err
	}
	author, err := GetUser(comment.AuthorID)
	if err != nil {
		log.Printf("Failed to get author: %v", err)
		return types.CommentWithAuthor{}, err
	}
	return types.CommentWithAuthor{
		Comment: comment,
		Author:  author,
	}, nil
}
func CreateComment(postID, authorID, content string) (string, error) {
	commentID := uuid.New().String()
	_, err := database.DB.Exec(`
		INSERT INTO comments (id, post_id, author_id, content, likes, dislikes, created_at, updated_at) 
		VALUES (?, ?, ?, ?, 0, 0, datetime('now'), datetime('now'))
	`, commentID, postID, authorID, content)
	if err != nil {
		log.Printf("Failed to create comment: %v", err)
		return "", err
	}
	if err := CreateCommentNotification(postID, commentID, authorID); err != nil {
		log.Printf("Failed to create comment notification: %v", err)
	}
	return commentID, nil
}

func CreateCommentWithDetails(postID, authorID, content string) (types.CommentWithAuthor, error) {
	commentID, err := CreateComment(postID, authorID, content)
	if err != nil {
		return types.CommentWithAuthor{}, err
	}
	return GetCommentByID(commentID)
}
func LikeComment(commentID, userID string) error {
	var isLike bool
	err := database.DB.QueryRow(`
		SELECT is_like FROM comment_likes 
		WHERE user_id = ? AND comment_id = ?
	`, userID, commentID).Scan(&isLike)
	if err == sql.ErrNoRows {
		_, err = database.DB.Exec(`
			INSERT INTO comment_likes (user_id, comment_id, is_like, created_at) 
			VALUES (?, ?, true, datetime('now'))
		`, userID, commentID)
		if err != nil {
			log.Printf("Failed to create comment like: %v", err)
			return err
		}
		_, err = database.DB.Exec(`
			UPDATE comments SET likes = likes + 1 WHERE id = ?
		`, commentID)
		if err != nil {
			log.Printf("Failed to update comment likes count: %v", err)
			return err
		}
		if err := CreateCommentLikeNotification(commentID, userID); err != nil {
			log.Printf("Failed to create comment like notification: %v", err)
		}
	} else if err != nil {
		log.Printf("Failed to check existing comment like: %v", err)
		return err
	} else if isLike {
		_, err = database.DB.Exec(`
			DELETE FROM comment_likes WHERE user_id = ? AND comment_id = ?
		`, userID, commentID)
		if err != nil {
			log.Printf("Failed to remove comment like: %v", err)
			return err
		}
		_, err = database.DB.Exec(`
			UPDATE comments SET likes = likes - 1 WHERE id = ?
		`, commentID)
		if err != nil {
			log.Printf("Failed to update comment likes count: %v", err)
			return err
		}
	} else if !isLike {
		_, err = database.DB.Exec(`
			UPDATE comment_likes SET is_like = true, created_at = datetime('now')
			WHERE user_id = ? AND comment_id = ?
		`, userID, commentID)
		if err != nil {
			log.Printf("Failed to update comment like: %v", err)
			return err
		}
		_, err = database.DB.Exec(`
			UPDATE comments SET dislikes = dislikes - 1, likes = likes + 1 WHERE id = ?
		`, commentID)
		if err != nil {
			log.Printf("Failed to update comment counts: %v", err)
			return err
		}
		if err := CreateCommentLikeNotification(commentID, userID); err != nil {
			log.Printf("Failed to create comment like notification: %v", err)
		}
	}
	return nil
}
func DislikeComment(commentID, userID string) error {
	var isLike bool
	err := database.DB.QueryRow(`
		SELECT is_like FROM comment_likes 
		WHERE user_id = ? AND comment_id = ?
	`, userID, commentID).Scan(&isLike)
	if err == sql.ErrNoRows {
		_, err = database.DB.Exec(`
			INSERT INTO comment_likes (user_id, comment_id, is_like, created_at) 
			VALUES (?, ?, false, datetime('now'))
		`, userID, commentID)
		if err != nil {
			log.Printf("Failed to create comment dislike: %v", err)
			return err
		}
		_, err = database.DB.Exec(`
			UPDATE comments SET dislikes = dislikes + 1 WHERE id = ?
		`, commentID)
		if err != nil {
			log.Printf("Failed to update comment dislikes count: %v", err)
			return err
		}
		if err := CreateCommentDislikeNotification(commentID, userID); err != nil {
			log.Printf("Failed to create comment dislike notification: %v", err)
		}
	} else if err != nil {
		log.Printf("Failed to check existing comment dislike: %v", err)
		return err
	} else if isLike {
		_, err = database.DB.Exec(`
			UPDATE comment_likes SET is_like = false, created_at = datetime('now')
			WHERE user_id = ? AND comment_id = ?
		`, userID, commentID)
		if err != nil {
			log.Printf("Failed to update comment dislike: %v", err)
			return err
		}
		_, err = database.DB.Exec(`
			UPDATE comments SET likes = likes - 1, dislikes = dislikes + 1 WHERE id = ?
		`, commentID)
		if err != nil {
			log.Printf("Failed to update comment counts: %v", err)
			return err
		}
		if err := CreateCommentDislikeNotification(commentID, userID); err != nil {
			log.Printf("Failed to create comment dislike notification: %v", err)
		}
	} else if !isLike {
		_, err = database.DB.Exec(`
			DELETE FROM comment_likes WHERE user_id = ? AND comment_id = ?
		`, userID, commentID)
		if err != nil {
			log.Printf("Failed to remove comment dislike: %v", err)
			return err
		}
		_, err = database.DB.Exec(`
			UPDATE comments SET dislikes = dislikes - 1 WHERE id = ?
		`, commentID)
		if err != nil {
			log.Printf("Failed to update comment dislikes count: %v", err)
			return err
		}
	}
	return nil
}

func GetCommentCounts(commentID string) (likes, dislikes int, err error) {
	err = database.DB.QueryRow(`
		SELECT likes, dislikes FROM comments WHERE id = ?
	`, commentID).Scan(&likes, &dislikes)
	if err != nil {
		log.Printf("Failed to get comment counts: %v", err)
		return 0, 0, err
	}
	return likes, dislikes, nil
}

func DeleteComment(commentID, userID string) error {
	var authorID string
	err := database.DB.QueryRow("SELECT author_id FROM comments WHERE id = ?", commentID).Scan(&authorID)
	if err != nil {
		log.Printf("Failed to get comment author: %v", err)
		return err
	}
	
	user, err := GetUser(userID)
	if err != nil {
		return fmt.Errorf("unauthorized: user not found")
	}
	
	if authorID != userID && user.Role != types.RoleModerator && user.Role != types.RoleAdmin {
		return fmt.Errorf("unauthorized: you can only delete your own comments")
	}
	_, err = database.DB.Exec("DELETE FROM comments WHERE id = ?", commentID)
	if err != nil {
		log.Printf("Failed to delete comment: %v", err)
		return err
	}
	return nil
}

func UpdateComment(commentID, userID, content string) error {
	var authorID string
	err := database.DB.QueryRow("SELECT author_id FROM comments WHERE id = ?", commentID).Scan(&authorID)
	if err != nil {
		log.Printf("Failed to get comment author: %v", err)
		return err
	}
	if authorID != userID {
		return fmt.Errorf("unauthorized: you can only edit your own comments")
	}

	_, err = database.DB.Exec(`
		UPDATE comments 
		SET content = ?, updated_at = datetime('now')
		WHERE id = ?
	`, content, commentID)
	if err != nil {
		log.Printf("Failed to update comment: %v", err)
		return err
	}

	return nil
}
