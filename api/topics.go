package api

import (
	"database/sql"
	"forum/internal/database"
	"forum/internal/types"
	"log"

	"github.com/google/uuid"
)
func GetTopics() ([]types.Topic, error) {
	rows, err := database.DB.Query(`
		SELECT t.id, t.name, t.description, t.created_at, 
		       COUNT(DISTINCT pt.post_id) as post_count
		FROM topics t
		LEFT JOIN post_topics pt ON t.id = pt.topic_id
		GROUP BY t.id, t.name, t.description, t.created_at
		ORDER BY t.created_at DESC
	`)
	if err != nil {
		log.Printf("Failed to get topics: %v", err)
		return nil, err
	}
	defer rows.Close()
	var topics []types.Topic
	for rows.Next() {
		var topic types.Topic
		err = rows.Scan(&topic.ID, &topic.Name, &topic.Description, &topic.CreatedAt, &topic.PostCount)
		if err != nil {
			return nil, err
		}
		topics = append(topics, topic)
	}
	return topics, nil
}
func GetTopic(id string) (*types.Topic, error) {
	row := database.DB.QueryRow(`
		SELECT t.id, t.name, t.description, t.created_at,
		       COUNT(DISTINCT pt.post_id) as post_count
		FROM topics t
		LEFT JOIN post_topics pt ON t.id = pt.topic_id
		WHERE t.id = ?
		GROUP BY t.id, t.name, t.description, t.created_at
	`, id)
	var topic types.Topic
	err := row.Scan(&topic.ID, &topic.Name, &topic.Description, &topic.CreatedAt, &topic.PostCount)
	if err != nil {
		return nil, err
	}
	return &topic, nil
}
func CreateTopic(name, description string) error {
	_, err := database.DB.Exec(
		"INSERT INTO topics (id, name, description, created_at) VALUES (?, ?, ?, datetime('now'))",
		uuid.New().String(), name, description,
	)
	if err != nil {
		log.Printf("Failed to create topic: %v", err)
		return err
	}
	return nil
}
func GetPostsByTopic(topicID string) ([]types.PostWithAuthorTopicsAndComments, error) {
	rows, err := database.DB.Query(`
		SELECT p.id, p.author_id, p.title, p.content, p.image_path, p.likes, p.dislikes, p.created_at, p.updated_at
		FROM posts p
		INNER JOIN post_topics pt ON p.id = pt.post_id
		WHERE pt.topic_id = ?
		ORDER BY p.created_at DESC
	`, topicID)
	if err != nil {
		log.Printf("Failed to get posts by topic: %v", err)
		return nil, err
	}
	defer rows.Close()
	var posts []types.PostWithAuthorTopicsAndComments
	for rows.Next() {
		var post types.Post
		var imagePath sql.NullString
		err = rows.Scan(&post.ID, &post.AuthorID, &post.Title, &post.Content, &imagePath, &post.Likes, &post.Dislikes, &post.CreatedAt, &post.UpdatedAt)
		if err != nil {
			return nil, err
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
			return nil, err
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
func GetTopicsForPost(postID string) ([]types.Topic, error) {
	rows, err := database.DB.Query(`
		SELECT t.id, t.name, t.description, t.created_at
		FROM topics t
		INNER JOIN post_topics pt ON t.id = pt.topic_id
		WHERE pt.post_id = ?
	`, postID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var topics []types.Topic
	for rows.Next() {
		var topic types.Topic
		err = rows.Scan(&topic.ID, &topic.Name, &topic.Description, &topic.CreatedAt)
		if err != nil {
			return nil, err
		}
		topics = append(topics, topic)
	}
	return topics, nil
}
func AssignPostToTopic(postID, topicID string) error {
	_, err := database.DB.Exec(
		"INSERT INTO post_topics (post_id, topic_id) VALUES (?, ?)",
		postID, topicID,
	)
	if err != nil {
		log.Printf("Failed to assign post to topic: %v", err)
		return err
	}
	return nil
}
