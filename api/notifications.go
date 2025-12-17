package api

import (
	"database/sql"
	"fmt"
	"log"

	"forum/internal/database"
	"forum/internal/types"

	"github.com/google/uuid"
)

func CreateNotification(userID, notificationType, entityID, actorID, message string) error {
	notificationID := uuid.New().String()
	_, err := database.DB.Exec(`
		INSERT INTO notifications (id, user_id, type, entity_id, actor_id, message, read, created_at)
		VALUES (?, ?, ?, ?, ?, ?, 0, datetime('now'))
	`, notificationID, userID, notificationType, entityID, actorID, message)
	if err != nil {
		log.Printf("Failed to create notification: %v", err)
		return err
	}
	return nil
}

func GetUserNotifications(userID string) ([]types.NotificationWithActor, error) {
	rows, err := database.DB.Query(`
		SELECT n.id, n.user_id, n.type, n.entity_id, n.actor_id, n.message, n.read, n.created_at
		FROM notifications n
		WHERE n.user_id = ?
		ORDER BY n.created_at DESC
		LIMIT 100
	`, userID)
	if err != nil {
		log.Printf("Failed to get notifications: %v", err)
		return nil, err
	}
	defer rows.Close()

	var notifications []types.NotificationWithActor
	for rows.Next() {
		var notification types.Notification
		var actorID sql.NullString
		err = rows.Scan(&notification.ID, &notification.UserID, &notification.Type,
			&notification.EntityID, &actorID, &notification.Message, &notification.Read, &notification.CreatedAt)
		if err != nil {
			log.Printf("Failed to scan notification: %v", err)
			continue
		}

		var actor *types.User
		if actorID.Valid && actorID.String != "" {
			actor, err = GetUser(actorID.String)
			if err != nil {
				log.Printf("Failed to get actor: %v", err)
			}
		}

		notifications = append(notifications, types.NotificationWithActor{
			Notification: notification,
			Actor:        actor,
		})
	}
	return notifications, nil
}

func GetUnreadNotificationCount(userID string) (int, error) {
	var count int
	err := database.DB.QueryRow(`
		SELECT COUNT(*) FROM notifications
		WHERE user_id = ? AND read = 0
	`, userID).Scan(&count)
	if err != nil {
		return 0, err
	}
	return count, nil
}

func MarkNotificationAsRead(notificationID, userID string) error {
	_, err := database.DB.Exec(`
		UPDATE notifications
		SET read = 1
		WHERE id = ? AND user_id = ?
	`, notificationID, userID)
	if err != nil {
		log.Printf("Failed to mark notification as read: %v", err)
		return err
	}
	return nil
}

func MarkAllNotificationsAsRead(userID string) error {
	_, err := database.DB.Exec(`
		UPDATE notifications
		SET read = 1
		WHERE user_id = ? AND read = 0
	`, userID)
	if err != nil {
		log.Printf("Failed to mark all notifications as read: %v", err)
		return err
	}
	return nil
}

func CreatePostLikeNotification(postID, actorID string) error {
	post, err := GetPostByID(postID)
	if err != nil {
		return err
	}

	if post.Author.ID == actorID {
		return nil
	}

	actor, err := GetUser(actorID)
	if err != nil {
		return err
	}

	message := fmt.Sprintf("%s liked your post: %s", actor.Username, post.Title)
	return CreateNotification(post.Author.ID, "post_like", postID, actorID, message)
}

func CreatePostDislikeNotification(postID, actorID string) error {
	post, err := GetPostByID(postID)
	if err != nil {
		return err
	}

	if post.Author.ID == actorID {
		return nil
	}

	actor, err := GetUser(actorID)
	if err != nil {
		return err
	}

	message := fmt.Sprintf("%s disliked your post: %s", actor.Username, post.Title)
	return CreateNotification(post.Author.ID, "post_dislike", postID, actorID, message)
}

func CreateCommentLikeNotification(commentID, actorID string) error {
	comment, err := GetCommentByID(commentID)
	if err != nil {
		return err
	}

	if comment.Author.ID == actorID {
		return nil
	}

	actor, err := GetUser(actorID)
	if err != nil {
		return err
	}

	post, err := GetPostByID(comment.PostID)
	if err != nil {
		return err
	}

	message := fmt.Sprintf("%s liked your comment on: %s", actor.Username, post.Title)
	return CreateNotification(comment.Author.ID, "comment_like", commentID, actorID, message)
}

func CreateCommentDislikeNotification(commentID, actorID string) error {
	comment, err := GetCommentByID(commentID)
	if err != nil {
		return err
	}

	if comment.Author.ID == actorID {
		return nil
	}

	actor, err := GetUser(actorID)
	if err != nil {
		return err
	}

	post, err := GetPostByID(comment.PostID)
	if err != nil {
		return err
	}

	message := fmt.Sprintf("%s disliked your comment on: %s", actor.Username, post.Title)
	return CreateNotification(comment.Author.ID, "comment_dislike", commentID, actorID, message)
}

func CreateCommentNotification(postID, commentID, actorID string) error {
	post, err := GetPostByID(postID)
	if err != nil {
		return err
	}

	if post.Author.ID == actorID {
		return nil
	}

	actor, err := GetUser(actorID)
	if err != nil {
		return err
	}

	comment, err := GetCommentByID(commentID)
	if err != nil {
		return err
	}

	commentPreview := comment.Content
	if len(commentPreview) > 50 {
		commentPreview = commentPreview[:50] + "..."
	}

	message := fmt.Sprintf("%s commented on your post: %s - \"%s\"", actor.Username, post.Title, commentPreview)
	return CreateNotification(post.Author.ID, "comment", postID, actorID, message)
}

