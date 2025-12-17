package testing
import (
	"bytes"
	"context"
	"database/sql"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"
	"forum/internal/database"
	"forum/internal/types"
	"forum/web/app"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)
type TestDatabase struct {
	DB   *sql.DB
	Path string
}
type TestServer struct {
	Server *httptest.Server
	DB     *TestDatabase
}
type TestUser struct {
	ID       string
	Username string
	Email    string
	Password string
	Token    string
}
func SetupTestDatabase(t *testing.T) *TestDatabase {
	tempDir := t.TempDir()
	dbPath := filepath.Join(tempDir, "test_forum.db")
	err := database.InitDB(dbPath)
	if err != nil {
		t.Fatalf("Failed to initialize test database: %v", err)
	}
	return &TestDatabase{
		DB:   database.DB,
		Path: dbPath,
	}
}
func (td *TestDatabase) CleanupTestDatabase() {
	if td.DB != nil {
		td.DB.Close()
	}
	if td.Path != "" {
		os.Remove(td.Path)
	}
}
func (td *TestDatabase) CreateTestUser(username, email, password string) (*TestUser, error) {
	userID := uuid.New().String()
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	_, err = td.DB.Exec(`
		INSERT INTO users (id, username, email, password, created_at) 
		VALUES (?, ?, ?, ?, ?)
	`, userID, username, email, string(hashedPassword), time.Now())
	if err != nil {
		return nil, err
	}
	token := uuid.New().String()
	_, err = td.DB.Exec(`
		INSERT INTO sessions (id, user_id, expires_at) 
		VALUES (?, ?, ?)
	`, token, userID, time.Now().Add(24*time.Hour))
	if err != nil {
		return nil, err
	}
	return &TestUser{
		ID:       userID,
		Username: username,
		Email:    email,
		Password: password,
		Token:    token,
	}, nil
}
func (td *TestDatabase) CreateTestPost(authorID, title, content string) (*types.Post, error) {
	postID := uuid.New().String()
	_, err := td.DB.Exec(`
		INSERT INTO posts (id, author_id, title, content, likes, dislikes, created_at, updated_at) 
		VALUES (?, ?, ?, ?, 0, 0, ?, ?)
	`, postID, authorID, title, content, time.Now(), time.Now())
	if err != nil {
		return nil, err
	}
	return &types.Post{
		ID:        postID,
		AuthorID:  authorID,
		Title:     title,
		Content:   content,
		Likes:     0,
		Dislikes:  0,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}, nil
}
func (td *TestDatabase) CreateTestComment(postID, authorID, content string) (*types.Comment, error) {
	commentID := uuid.New().String()
	_, err := td.DB.Exec(`
		INSERT INTO comments (id, post_id, author_id, content, likes, dislikes, created_at, updated_at) 
		VALUES (?, ?, ?, ?, 0, 0, ?, ?)
	`, commentID, postID, authorID, content, time.Now(), time.Now())
	if err != nil {
		return nil, err
	}
	return &types.Comment{
		ID:        commentID,
		PostID:    postID,
		AuthorID:  authorID,
		Content:   content,
		Likes:     0,
		Dislikes:  0,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}, nil
}
func (td *TestDatabase) CreateTestTopic(name, description string) (*types.Topic, error) {
	topicID := uuid.New().String()
	_, err := td.DB.Exec(`
		INSERT INTO topics (id, name, description, created_at) 
		VALUES (?, ?, ?, ?)
	`, topicID, name, description, time.Now())
	if err != nil {
		return nil, err
	}
	return &types.Topic{
		ID:          topicID,
		Name:        name,
		Description: description,
		CreatedAt:   time.Now(),
	}, nil
}
func SetupTestServer(t *testing.T) *TestServer {
	testDB := SetupTestDatabase(t)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if cookie, err := r.Cookie("session"); err == nil && cookie.Value != "" {
			var userID string
			err := testDB.DB.QueryRow("SELECT user_id FROM sessions WHERE id = ?", cookie.Value).Scan(&userID)
			if err == nil {
				var user types.User
				err = testDB.DB.QueryRow("SELECT id, username, email, created_at FROM users WHERE id = ?", userID).Scan(
					&user.ID, &user.Username, &user.Email, &user.CreatedAt)
				if err == nil {
					ctx := context.WithValue(r.Context(), "user", &user)
					r = r.WithContext(ctx)
				}
			}
		}
		switch r.URL.Path {
		case "/register":
			app.Register(w, r)
		case "/login":
			app.Login(w, r)
		case "/logout":
			app.Logout(w, r)
		case "/create-post":
			app.CreatePostFromMyPosts(w, r)
		case "/create-post-in-topic":
			app.CreatePostInTopic(w, r)
		case "/create-comment":
			app.CreateComment(w, r)
		case "/like-post":
			app.LikePost(w, r)
		case "/dislike-post":
			app.DislikePost(w, r)
		case "/like-comment":
			app.LikeComment(w, r)
		case "/dislike-comment":
			app.DislikeComment(w, r)
		case "/delete-post":
			app.DeletePost(w, r)
		default:
			http.NotFound(w, r)
		}
	}))
	return &TestServer{
		Server: server,
		DB:     testDB,
	}
}
func (ts *TestServer) CleanupTestServer() {
	ts.Server.Close()
	ts.DB.CleanupTestDatabase()
}
func (ts *TestServer) MakeRequest(method, path string, body io.Reader, headers map[string]string) (*http.Response, error) {
	req, err := http.NewRequest(method, ts.Server.URL+path, body)
	if err != nil {
		return nil, err
	}
	for key, value := range headers {
		req.Header.Set(key, value)
	}
	if sessionToken, ok := headers["X-Session-Token"]; ok {
		req.AddCookie(&http.Cookie{
			Name:  "session",
			Value: sessionToken,
		})
	}
	client := &http.Client{}
	return client.Do(req)
}
func (ts *TestServer) MakeFormRequest(path string, formData map[string]string, headers map[string]string) (*http.Response, error) {
	form := make([]byte, 0)
	for key, value := range formData {
		if len(form) > 0 {
			form = append(form, '&')
		}
		form = append(form, []byte(key+"="+value)...)
	}
	if headers == nil {
		headers = make(map[string]string)
	}
	headers["Content-Type"] = "application/x-www-form-urlencoded"
	return ts.MakeRequest("POST", path, bytes.NewReader(form), headers)
}
func AssertResponseStatus(t *testing.T, response *http.Response, expectedStatus int) {
	if response.StatusCode != expectedStatus {
		t.Errorf("Expected status %d, got %d", expectedStatus, response.StatusCode)
	}
}
func AssertResponseBodyContains(t *testing.T, response *http.Response, expectedText string) {
	body, err := io.ReadAll(response.Body)
	if err != nil {
		t.Errorf("Failed to read response body: %v", err)
		return
	}
	bodyStr := string(body)
	if !bytes.Contains(body, []byte(expectedText)) {
		t.Errorf("Expected response body to contain '%s', but got: %s", expectedText, bodyStr)
	}
}
func AssertResponseBodyNotContains(t *testing.T, response *http.Response, unexpectedText string) {
	body, err := io.ReadAll(response.Body)
	if err != nil {
		t.Errorf("Failed to read response body: %v", err)
		return
	}
	bodyStr := string(body)
	if bytes.Contains(body, []byte(unexpectedText)) {
		t.Errorf("Expected response body to NOT contain '%s', but got: %s", unexpectedText, bodyStr)
	}
}
func (td *TestDatabase) AssertDatabaseHasUser(t *testing.T, username, email string) {
	var count int
	err := td.DB.QueryRow("SELECT COUNT(*) FROM users WHERE username = ? AND email = ?", username, email).Scan(&count)
	if err != nil {
		t.Errorf("Failed to query database: %v", err)
		return
	}
	if count == 0 {
		t.Errorf("Expected user with username '%s' and email '%s' to exist in database", username, email)
	}
}
func (td *TestDatabase) AssertDatabaseHasPost(t *testing.T, title, content string) {
	var count int
	err := td.DB.QueryRow("SELECT COUNT(*) FROM posts WHERE title = ? AND content = ?", title, content).Scan(&count)
	if err != nil {
		t.Errorf("Failed to query database: %v", err)
		return
	}
	if count == 0 {
		t.Errorf("Expected post with title '%s' and content '%s' to exist in database", title, content)
	}
}
func (td *TestDatabase) AssertDatabaseHasComment(t *testing.T, postID, content string) {
	var count int
	err := td.DB.QueryRow("SELECT COUNT(*) FROM comments WHERE post_id = ? AND content = ?", postID, content).Scan(&count)
	if err != nil {
		t.Errorf("Failed to query database: %v", err)
		return
	}
	if count == 0 {
		t.Errorf("Expected comment with post_id '%s' and content '%s' to exist in database", postID, content)
	}
}
func (td *TestDatabase) AssertDatabaseHasSession(t *testing.T, userID string) {
	var count int
	err := td.DB.QueryRow("SELECT COUNT(*) FROM sessions WHERE user_id = ?", userID).Scan(&count)
	if err != nil {
		t.Errorf("Failed to query database: %v", err)
		return
	}
	if count == 0 {
		t.Errorf("Expected session for user_id '%s' to exist in database", userID)
	}
}
func (td *TestDatabase) AssertDatabasePostLikes(t *testing.T, postID string, expectedLikes, expectedDislikes int) {
	var likes, dislikes int
	err := td.DB.QueryRow("SELECT likes, dislikes FROM posts WHERE id = ?", postID).Scan(&likes, &dislikes)
	if err != nil {
		t.Errorf("Failed to query database: %v", err)
		return
	}
	if likes != expectedLikes {
		t.Errorf("Expected post %s to have %d likes, got %d", postID, expectedLikes, likes)
	}
	if dislikes != expectedDislikes {
		t.Errorf("Expected post %s to have %d dislikes, got %d", postID, expectedDislikes, dislikes)
	}
}
func (td *TestDatabase) AssertDatabaseCommentLikes(t *testing.T, commentID string, expectedLikes, expectedDislikes int) {
	var likes, dislikes int
	err := td.DB.QueryRow("SELECT likes, dislikes FROM comments WHERE id = ?", commentID).Scan(&likes, &dislikes)
	if err != nil {
		t.Errorf("Failed to query database: %v", err)
		return
	}
	if likes != expectedLikes {
		t.Errorf("Expected comment %s to have %d likes, got %d", commentID, expectedLikes, likes)
	}
	if dislikes != expectedDislikes {
		t.Errorf("Expected comment %s to have %d dislikes, got %d", commentID, expectedDislikes, dislikes)
	}
}
