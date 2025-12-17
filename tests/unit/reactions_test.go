package testing
import (
	"net/http"
	"testing"
)
func TestLikePostSuccess(t *testing.T) {
	server := SetupTestServer(t)
	defer server.CleanupTestServer()
	testUser, err := server.DB.CreateTestUser("testuser", "test@example.com", "password123")
	if err != nil {
		t.Fatalf("Failed to create test user: %v", err)
	}
	testPost, err := server.DB.CreateTestPost(testUser.ID, "Test Post", "This is a test post")
	if err != nil {
		t.Fatalf("Failed to create test post: %v", err)
	}
	formData := map[string]string{
		"post_id": testPost.ID,
	}
	headers := map[string]string{
		"X-Session-Token": testUser.Token,
	}
	response, err := server.MakeFormRequest("/like-post", formData, headers)
	if err != nil {
		t.Fatalf("Failed to make request: %v", err)
	}
	defer response.Body.Close()
	AssertResponseStatus(t, response, http.StatusSeeOther)
	server.DB.AssertDatabasePostLikes(t, testPost.ID, 1, 0)
}
func TestDislikePostSuccess(t *testing.T) {
	server := SetupTestServer(t)
	defer server.CleanupTestServer()
	testUser, err := server.DB.CreateTestUser("testuser", "test@example.com", "password123")
	if err != nil {
		t.Fatalf("Failed to create test user: %v", err)
	}
	testPost, err := server.DB.CreateTestPost(testUser.ID, "Test Post", "This is a test post")
	if err != nil {
		t.Fatalf("Failed to create test post: %v", err)
	}
	formData := map[string]string{
		"post_id": testPost.ID,
	}
	headers := map[string]string{
		"X-Session-Token": testUser.Token,
	}
	response, err := server.MakeFormRequest("/dislike-post", formData, headers)
	if err != nil {
		t.Fatalf("Failed to make request: %v", err)
	}
	defer response.Body.Close()
	AssertResponseStatus(t, response, http.StatusSeeOther)
	server.DB.AssertDatabasePostLikes(t, testPost.ID, 0, 1)
}
func TestLikeCommentSuccess(t *testing.T) {
	server := SetupTestServer(t)
	defer server.CleanupTestServer()
	testUser, err := server.DB.CreateTestUser("testuser", "test@example.com", "password123")
	if err != nil {
		t.Fatalf("Failed to create test user: %v", err)
	}
	testPost, err := server.DB.CreateTestPost(testUser.ID, "Test Post", "This is a test post")
	if err != nil {
		t.Fatalf("Failed to create test post: %v", err)
	}
	testComment, err := server.DB.CreateTestComment(testPost.ID, testUser.ID, "This is a test comment")
	if err != nil {
		t.Fatalf("Failed to create test comment: %v", err)
	}
	formData := map[string]string{
		"comment_id": testComment.ID,
	}
	headers := map[string]string{
		"X-Session-Token": testUser.Token,
	}
	response, err := server.MakeFormRequest("/like-comment", formData, headers)
	if err != nil {
		t.Fatalf("Failed to make request: %v", err)
	}
	defer response.Body.Close()
	AssertResponseStatus(t, response, http.StatusSeeOther)
	server.DB.AssertDatabaseCommentLikes(t, testComment.ID, 1, 0)
}
func TestDislikeCommentSuccess(t *testing.T) {
	server := SetupTestServer(t)
	defer server.CleanupTestServer()
	testUser, err := server.DB.CreateTestUser("testuser", "test@example.com", "password123")
	if err != nil {
		t.Fatalf("Failed to create test user: %v", err)
	}
	testPost, err := server.DB.CreateTestPost(testUser.ID, "Test Post", "This is a test post")
	if err != nil {
		t.Fatalf("Failed to create test post: %v", err)
	}
	testComment, err := server.DB.CreateTestComment(testPost.ID, testUser.ID, "This is a test comment")
	if err != nil {
		t.Fatalf("Failed to create test comment: %v", err)
	}
	formData := map[string]string{
		"comment_id": testComment.ID,
	}
	headers := map[string]string{
		"X-Session-Token": testUser.Token,
	}
	response, err := server.MakeFormRequest("/dislike-comment", formData, headers)
	if err != nil {
		t.Fatalf("Failed to make request: %v", err)
	}
	defer response.Body.Close()
	AssertResponseStatus(t, response, http.StatusSeeOther)
	server.DB.AssertDatabaseCommentLikes(t, testComment.ID, 0, 1)
}
func TestLikePostWithoutSession(t *testing.T) {
	server := SetupTestServer(t)
	defer server.CleanupTestServer()
	testUser, err := server.DB.CreateTestUser("testuser", "test@example.com", "password123")
	if err != nil {
		t.Fatalf("Failed to create test user: %v", err)
	}
	testPost, err := server.DB.CreateTestPost(testUser.ID, "Test Post", "This is a test post")
	if err != nil {
		t.Fatalf("Failed to create test post: %v", err)
	}
	formData := map[string]string{
		"post_id": testPost.ID,
	}
	response, err := server.MakeFormRequest("/like-post", formData, nil)
	if err != nil {
		t.Fatalf("Failed to make request: %v", err)
	}
	defer response.Body.Close()
	AssertResponseStatus(t, response, http.StatusSeeOther)
	server.DB.AssertDatabasePostLikes(t, testPost.ID, 0, 0)
}
func TestLikePostTwice(t *testing.T) {
	server := SetupTestServer(t)
	defer server.CleanupTestServer()
	testUser, err := server.DB.CreateTestUser("testuser", "test@example.com", "password123")
	if err != nil {
		t.Fatalf("Failed to create test user: %v", err)
	}
	testPost, err := server.DB.CreateTestPost(testUser.ID, "Test Post", "This is a test post")
	if err != nil {
		t.Fatalf("Failed to create test post: %v", err)
	}
	headers := map[string]string{
		"X-Session-Token": testUser.Token,
	}
	formData := map[string]string{
		"post_id": testPost.ID,
	}
	response1, err := server.MakeFormRequest("/like-post", formData, headers)
	if err != nil {
		t.Fatalf("Failed to make first like request: %v", err)
	}
	response1.Body.Close()
	response2, err := server.MakeFormRequest("/like-post", formData, headers)
	if err != nil {
		t.Fatalf("Failed to make second like request: %v", err)
	}
	defer response2.Body.Close()
	AssertResponseStatus(t, response2, http.StatusSeeOther)
	var likes int
	err = server.DB.DB.QueryRow("SELECT likes FROM posts WHERE id = ?", testPost.ID).Scan(&likes)
	if err != nil {
		t.Errorf("Failed to query database: %v", err)
	}
	if likes < 0 || likes > 1 {
		t.Errorf("Expected likes to be 0 or 1, got %d", likes)
	}
}
func TestLikeThenDislikePost(t *testing.T) {
	server := SetupTestServer(t)
	defer server.CleanupTestServer()
	testUser, err := server.DB.CreateTestUser("testuser", "test@example.com", "password123")
	if err != nil {
		t.Fatalf("Failed to create test user: %v", err)
	}
	testPost, err := server.DB.CreateTestPost(testUser.ID, "Test Post", "This is a test post")
	if err != nil {
		t.Fatalf("Failed to create test post: %v", err)
	}
	headers := map[string]string{
		"X-Session-Token": testUser.Token,
	}
	formData := map[string]string{
		"post_id": testPost.ID,
	}
	response1, err := server.MakeFormRequest("/like-post", formData, headers)
	if err != nil {
		t.Fatalf("Failed to make like request: %v", err)
	}
	response1.Body.Close()
	response2, err := server.MakeFormRequest("/dislike-post", formData, headers)
	if err != nil {
		t.Fatalf("Failed to make dislike request: %v", err)
	}
	defer response2.Body.Close()
	AssertResponseStatus(t, response2, http.StatusSeeOther)
	server.DB.AssertDatabasePostLikes(t, testPost.ID, 0, 1)
}
func TestLikeNonexistentPost(t *testing.T) {
	server := SetupTestServer(t)
	defer server.CleanupTestServer()
	testUser, err := server.DB.CreateTestUser("testuser", "test@example.com", "password123")
	if err != nil {
		t.Fatalf("Failed to create test user: %v", err)
	}
	formData := map[string]string{
		"post_id": "nonexistent-post-id",
	}
	headers := map[string]string{
		"X-Session-Token": testUser.Token,
	}
	response, err := server.MakeFormRequest("/like-post", formData, headers)
	if err != nil {
		t.Fatalf("Failed to make request: %v", err)
	}
	defer response.Body.Close()
	AssertResponseStatus(t, response, http.StatusNotFound)
}
func TestLikeNonexistentComment(t *testing.T) {
	server := SetupTestServer(t)
	defer server.CleanupTestServer()
	testUser, err := server.DB.CreateTestUser("testuser", "test@example.com", "password123")
	if err != nil {
		t.Fatalf("Failed to create test user: %v", err)
	}
	formData := map[string]string{
		"comment_id": "nonexistent-comment-id",
	}
	headers := map[string]string{
		"X-Session-Token": testUser.Token,
	}
	response, err := server.MakeFormRequest("/like-comment", formData, headers)
	if err != nil {
		t.Fatalf("Failed to make request: %v", err)
	}
	defer response.Body.Close()
	AssertResponseStatus(t, response, http.StatusNotFound)
}
func TestMultipleUsersLikeSamePost(t *testing.T) {
	server := SetupTestServer(t)
	defer server.CleanupTestServer()
	user1, err := server.DB.CreateTestUser("user1", "user1@example.com", "password123")
	if err != nil {
		t.Fatalf("Failed to create test user 1: %v", err)
	}
	user2, err := server.DB.CreateTestUser("user2", "user2@example.com", "password123")
	if err != nil {
		t.Fatalf("Failed to create test user 2: %v", err)
	}
	testPost, err := server.DB.CreateTestPost(user1.ID, "Test Post", "This is a test post")
	if err != nil {
		t.Fatalf("Failed to create test post: %v", err)
	}
	formData := map[string]string{
		"post_id": testPost.ID,
	}
	headers1 := map[string]string{
		"X-Session-Token": user1.Token,
	}
	response1, err := server.MakeFormRequest("/like-post", formData, headers1)
	if err != nil {
		t.Fatalf("Failed to make like request for user 1: %v", err)
	}
	response1.Body.Close()
	headers2 := map[string]string{
		"X-Session-Token": user2.Token,
	}
	response2, err := server.MakeFormRequest("/like-post", formData, headers2)
	if err != nil {
		t.Fatalf("Failed to make like request for user 2: %v", err)
	}
	defer response2.Body.Close()
	AssertResponseStatus(t, response2, http.StatusSeeOther)
	server.DB.AssertDatabasePostLikes(t, testPost.ID, 2, 0)
}
func TestLikeCommentWithoutSession(t *testing.T) {
	server := SetupTestServer(t)
	defer server.CleanupTestServer()
	testUser, err := server.DB.CreateTestUser("testuser", "test@example.com", "password123")
	if err != nil {
		t.Fatalf("Failed to create test user: %v", err)
	}
	testPost, err := server.DB.CreateTestPost(testUser.ID, "Test Post", "This is a test post")
	if err != nil {
		t.Fatalf("Failed to create test post: %v", err)
	}
	testComment, err := server.DB.CreateTestComment(testPost.ID, testUser.ID, "This is a test comment")
	if err != nil {
		t.Fatalf("Failed to create test comment: %v", err)
	}
	formData := map[string]string{
		"comment_id": testComment.ID,
	}
	response, err := server.MakeFormRequest("/like-comment", formData, nil)
	if err != nil {
		t.Fatalf("Failed to make request: %v", err)
	}
	defer response.Body.Close()
	AssertResponseStatus(t, response, http.StatusSeeOther)
	server.DB.AssertDatabaseCommentLikes(t, testComment.ID, 0, 0)
}
