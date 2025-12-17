package testing
import (
	"net/http"
	"testing"
)
func TestCreatePostSuccess(t *testing.T) {
	server := SetupTestServer(t)
	defer server.CleanupTestServer()
	testUser, err := server.DB.CreateTestUser("testuser", "test@example.com", "password123")
	if err != nil {
		t.Fatalf("Failed to create test user: %v", err)
	}
	formData := map[string]string{
		"title":   "Test Post Title",
		"content": "This is a test post content",
	}
	headers := map[string]string{
		"X-Session-Token": testUser.Token,
	}
	response, err := server.MakeFormRequest("/create-post", formData, headers)
	if err != nil {
		t.Fatalf("Failed to make request: %v", err)
	}
	defer response.Body.Close()
	AssertResponseStatus(t, response, http.StatusSeeOther)
	server.DB.AssertDatabaseHasPost(t, "Test Post Title", "This is a test post content")
}
func TestCreatePostWithoutSession(t *testing.T) {
	server := SetupTestServer(t)
	defer server.CleanupTestServer()
	formData := map[string]string{
		"title":   "Test Post Title",
		"content": "This is a test post content",
	}
	response, err := server.MakeFormRequest("/create-post", formData, nil)
	if err != nil {
		t.Fatalf("Failed to make request: %v", err)
	}
	defer response.Body.Close()
	AssertResponseStatus(t, response, http.StatusSeeOther)
}
func TestCreatePostEmptyFields(t *testing.T) {
	server := SetupTestServer(t)
	defer server.CleanupTestServer()
	testUser, err := server.DB.CreateTestUser("testuser", "test@example.com", "password123")
	if err != nil {
		t.Fatalf("Failed to create test user: %v", err)
	}
	formData := map[string]string{
		"title":   "",
		"content": "",
	}
	headers := map[string]string{
		"X-Session-Token": testUser.Token,
	}
	response, err := server.MakeFormRequest("/create-post", formData, headers)
	if err != nil {
		t.Fatalf("Failed to make request: %v", err)
	}
	defer response.Body.Close()
	AssertResponseStatus(t, response, http.StatusOK)
	AssertResponseBodyNotContains(t, response, "Post created successfully")
}
func TestCreatePostLongContent(t *testing.T) {
	server := SetupTestServer(t)
	defer server.CleanupTestServer()
	testUser, err := server.DB.CreateTestUser("testuser", "test@example.com", "password123")
	if err != nil {
		t.Fatalf("Failed to create test user: %v", err)
	}
	longContent := ""
	for i := 0; i < 1000; i++ {
		longContent += "This is a very long content line. "
	}
	formData := map[string]string{
		"title":   "Test Post with Long Content",
		"content": longContent,
	}
	headers := map[string]string{
		"X-Session-Token": testUser.Token,
	}
	response, err := server.MakeFormRequest("/create-post", formData, headers)
	if err != nil {
		t.Fatalf("Failed to make request: %v", err)
	}
	defer response.Body.Close()
	AssertResponseStatus(t, response, http.StatusSeeOther)
	server.DB.AssertDatabaseHasPost(t, "Test Post with Long Content", longContent)
}
func TestCreatePostInTopicSuccess(t *testing.T) {
	server := SetupTestServer(t)
	defer server.CleanupTestServer()
	testUser, err := server.DB.CreateTestUser("testuser", "test@example.com", "password123")
	if err != nil {
		t.Fatalf("Failed to create test user: %v", err)
	}
	testTopic, err := server.DB.CreateTestTopic("Test Topic", "This is a test topic")
	if err != nil {
		t.Fatalf("Failed to create test topic: %v", err)
	}
	formData := map[string]string{
		"title":    "Test Post in Topic",
		"content":  "This is a test post in a specific topic",
		"topic_id": testTopic.ID,
	}
	headers := map[string]string{
		"X-Session-Token": testUser.Token,
	}
	response, err := server.MakeFormRequest("/create-post-in-topic", formData, headers)
	if err != nil {
		t.Fatalf("Failed to make request: %v", err)
	}
	defer response.Body.Close()
	AssertResponseStatus(t, response, http.StatusSeeOther)
	server.DB.AssertDatabaseHasPost(t, "Test Post in Topic", "This is a test post in a specific topic")
}
func TestDeletePostSuccess(t *testing.T) {
	server := SetupTestServer(t)
	defer server.CleanupTestServer()
	testUser, err := server.DB.CreateTestUser("testuser", "test@example.com", "password123")
	if err != nil {
		t.Fatalf("Failed to create test user: %v", err)
	}
	testPost, err := server.DB.CreateTestPost(testUser.ID, "Test Post to Delete", "This post will be deleted")
	if err != nil {
		t.Fatalf("Failed to create test post: %v", err)
	}
	formData := map[string]string{
		"post_id": testPost.ID,
	}
	headers := map[string]string{
		"X-Session-Token": testUser.Token,
	}
	response, err := server.MakeFormRequest("/delete-post", formData, headers)
	if err != nil {
		t.Fatalf("Failed to make request: %v", err)
	}
	defer response.Body.Close()
	AssertResponseStatus(t, response, http.StatusSeeOther)
	var count int
	err = server.DB.DB.QueryRow("SELECT COUNT(*) FROM posts WHERE id = ?", testPost.ID).Scan(&count)
	if err != nil {
		t.Errorf("Failed to query database: %v", err)
	}
	if count != 0 {
		t.Error("Expected post to be deleted from database")
	}
}
func TestDeletePostWithoutPermission(t *testing.T) {
	server := SetupTestServer(t)
	defer server.CleanupTestServer()
	testUser, err := server.DB.CreateTestUser("testuser", "test@example.com", "password123")
	if err != nil {
		t.Fatalf("Failed to create test user: %v", err)
	}
	otherUser, err := server.DB.CreateTestUser("otheruser", "other@example.com", "password123")
	if err != nil {
		t.Fatalf("Failed to create other user: %v", err)
	}
	testPost, err := server.DB.CreateTestPost(otherUser.ID, "Other User's Post", "This post belongs to another user")
	if err != nil {
		t.Fatalf("Failed to create test post: %v", err)
	}
	formData := map[string]string{
		"post_id": testPost.ID,
	}
	headers := map[string]string{
		"X-Session-Token": testUser.Token,
	}
	response, err := server.MakeFormRequest("/delete-post", formData, headers)
	if err != nil {
		t.Fatalf("Failed to make request: %v", err)
	}
	defer response.Body.Close()
	AssertResponseStatus(t, response, http.StatusForbidden)
	server.DB.AssertDatabaseHasPost(t, "Other User's Post", "This post belongs to another user")
}
func TestDeletePostWithoutSession(t *testing.T) {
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
	response, err := server.MakeFormRequest("/delete-post", formData, nil)
	if err != nil {
		t.Fatalf("Failed to make request: %v", err)
	}
	defer response.Body.Close()
	AssertResponseStatus(t, response, http.StatusSeeOther)
	server.DB.AssertDatabaseHasPost(t, "Test Post", "This is a test post")
}
