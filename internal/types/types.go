package types

import (
	"database/sql"
	"encoding/json"
	"time"
)

type NullString struct {
	sql.NullString
}

func (ns NullString) MarshalJSON() ([]byte, error) {
	if ns.Valid {
		return json.Marshal(ns.String)
	}
	return json.Marshal("")
}

func (ns *NullString) UnmarshalJSON(data []byte) error {
	var str *string
	if err := json.Unmarshal(data, &str); err != nil {
		return err
	}
	if str != nil && *str != "" {
		ns.Valid = true
		ns.String = *str
	} else {
		ns.Valid = false
		ns.String = ""
	}
	return nil
}

type Post struct {
	ID        string    `json:"id" db:"id"`
	AuthorID  string    `json:"author_id" db:"author_id"`
	Title     string    `json:"title" db:"title"`
	Content   string    `json:"content" db:"content"`
	ImagePath string    `json:"image_path" db:"image_path"`
	Likes     int       `json:"likes" db:"likes"`
	Dislikes  int       `json:"dislikes" db:"dislikes"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
}
type Comment struct {
	ID        string    `json:"id" db:"id"`
	PostID    string    `json:"post_id" db:"post_id"`
	AuthorID  string    `json:"author_id" db:"author_id"`
	Content   string    `json:"content" db:"content"`
	Likes     int       `json:"likes" db:"likes"`
	Dislikes  int       `json:"dislikes" db:"dislikes"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
}
type User struct {
	ID            string         `json:"id" db:"id"`
	Username      string         `json:"username" db:"username"`
	Email         string         `json:"-" db:"email"`
	Password      sql.NullString `json:"-" db:"password"`
	GoogleID      sql.NullString `json:"-" db:"google_id"`
	GooglePicture NullString     `json:"google_picture,omitempty" db:"google_picture"`
	GitHubID      sql.NullString `json:"-" db:"github_id"`
	GitHubPicture NullString     `json:"github_picture,omitempty" db:"github_picture"`
	AuthProvider  string         `json:"auth_provider" db:"auth_provider"`
	Role          string         `json:"role" db:"role"`
	CreatedAt     time.Time      `json:"created_at" db:"created_at"`
}

const (
	RoleUser      = "user"
	RoleModerator = "moderator"
	RoleAdmin     = "admin"
)
type Session struct {
	ID        string    `json:"id" db:"id"`
	UserID    string    `json:"user_id" db:"user_id"`
	Token     string    `json:"token" db:"token"`
	ExpiresAt time.Time `json:"expires_at" db:"expires_at"`
}
type PostWithAuthor struct {
	Post
	Author *User `json:"author"`
}
type CommentWithAuthor struct {
	Comment
	Author *User `json:"author"`
}
type PostWithDetails struct {
	Post
	Author   *User               `json:"author"`
	Comments []CommentWithAuthor `json:"comments"`
	Topics   []Topic             `json:"topics"`
}
type Topic struct {
	ID          string    `json:"id" db:"id"`
	Name        string    `json:"name" db:"name"`
	Description string    `json:"description" db:"description"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
	PostCount   int       `json:"post_count"`
}
type PostLike struct {
	UserID string `json:"user_id" db:"user_id"`
	PostID string `json:"post_id" db:"post_id"`
	IsLike bool   `json:"is_like" db:"is_like"`
}
type CommentLike struct {
	UserID    string `json:"user_id" db:"user_id"`
	CommentID string `json:"comment_id" db:"comment_id"`
	IsLike    bool   `json:"is_like" db:"is_like"`
}
type UserStats struct {
	User
	PostCount    int `json:"post_count"`
	CommentCount int `json:"comment_count"`
	LikeCount    int `json:"like_count"`
}
type PostWithTopics struct {
	Post
	Topics []Topic `json:"topics"`
}
type PostWithAuthorAndTopics struct {
	Post
	Author *User   `json:"author"`
	Topics []Topic `json:"topics"`
}
type PostWithAuthorTopicsAndComments struct {
	Post
	Author   *User               `json:"author"`
	Topics   []Topic             `json:"topics"`
	Comments []CommentWithAuthor `json:"comments"`
}
type Response struct {
	Error   string      `json:"error,omitempty"`
	Success string      `json:"success,omitempty"`
	Data    interface{} `json:"data,omitempty"`
}
type Notification struct {
	ID        string    `json:"id" db:"id"`
	UserID    string    `json:"user_id" db:"user_id"`
	Type      string    `json:"type" db:"type"`
	EntityID  string    `json:"entity_id" db:"entity_id"`
	ActorID   string    `json:"actor_id" db:"actor_id"`
	Message   string    `json:"message" db:"message"`
	Read      bool      `json:"read" db:"read"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}
type NotificationWithActor struct {
	Notification
	Actor *User `json:"actor"`
}
type ActivityItem struct {
	Type      string    `json:"type"`
	Post      *Post     `json:"post,omitempty"`
	Comment   *Comment  `json:"comment,omitempty"`
	PostTitle string    `json:"post_title,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}
type ModeratorRequest struct {
	ID            string    `json:"id" db:"id"`
	UserID        string    `json:"user_id" db:"user_id"`
	Status        string    `json:"status" db:"status"`
	AdminID       string    `json:"admin_id" db:"admin_id"`
	AdminResponse string    `json:"admin_response" db:"admin_response"`
	CreatedAt     time.Time `json:"created_at" db:"created_at"`
	ProcessedAt   time.Time `json:"processed_at" db:"processed_at"`
}
type ModeratorRequestWithUser struct {
	ModeratorRequest
	User  *User `json:"user"`
	Admin *User `json:"admin,omitempty"`
}
type Report struct {
	ID            string    `json:"id" db:"id"`
	ReporterID    string    `json:"reporter_id" db:"reporter_id"`
	EntityType    string    `json:"entity_type" db:"entity_type"`
	EntityID      string    `json:"entity_id" db:"entity_id"`
	Reason        string    `json:"reason" db:"reason"`
	Description   string    `json:"description" db:"description"`
	Status        string    `json:"status" db:"status"`
	AdminID       string    `json:"admin_id" db:"admin_id"`
	AdminResponse string    `json:"admin_response" db:"admin_response"`
	CreatedAt     time.Time `json:"created_at" db:"created_at"`
	ProcessedAt   time.Time `json:"processed_at" db:"processed_at"`
}
type ReportWithDetails struct {
	Report
	Reporter *User `json:"reporter"`
	Admin    *User `json:"admin,omitempty"`
}
