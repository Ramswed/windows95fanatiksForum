package testing
import (
	"net/http"
	"testing"
)
func TestCreateCommentSuccess(t *testing.T) {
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
		"content": "This is a test comment",
	}
	headers := map[string]string{
		"X-Session-Token": testUser.Token,
	}
	response, err := server.MakeFormRequest("/create-comment", formData, headers)
	if err != nil {
		t.Fatalf("Failed to make request: %v", err)
	}
	defer response.Body.Close()
	AssertResponseStatus(t, response, http.StatusSeeOther)
	server.DB.AssertDatabaseHasComment(t, testPost.ID, "This is a test comment")
}
func TestCreateCommentWithoutSession(t *testing.T) {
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
		"content": "This is a test comment",
	}
	response, err := server.MakeFormRequest("/create-comment", formData, nil)
	if err != nil {
		t.Fatalf("Failed to make request: %v", err)
	}
	defer response.Body.Close()
	AssertResponseStatus(t, response, http.StatusSeeOther)
}
func TestCreateCommentEmptyContent(t *testing.T) {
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
		"content": "",
	}
	headers := map[string]string{
		"X-Session-Token": testUser.Token,
	}
	response, err := server.MakeFormRequest("/create-comment", formData, headers)
	if err != nil {
		t.Fatalf("Failed to make request: %v", err)
	}
	defer response.Body.Close()
	AssertResponseStatus(t, response, http.StatusOK)
	AssertResponseBodyNotContains(t, response, "Comment created successfully")
}
func TestCreateCommentLongContent(t *testing.T) {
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
	longContent := ""
	for i := 0; i < 500; i++ {
		longContent += "This is a very long comment line. "
	}
	formData := map[string]string{
		"post_id": testPost.ID,
		"content": longContent,
	}
	headers := map[string]string{
		"X-Session-Token": testUser.Token,
	}
	response, err := server.MakeFormRequest("/create-comment", formData, headers)
	if err != nil {
		t.Fatalf("Failed to make request: %v", err)
	}
	defer response.Body.Close()
	AssertResponseStatus(t, response, http.StatusSeeOther)
	server.DB.AssertDatabaseHasComment(t, testPost.ID, longContent)
}
func TestCreateCommentOnNonexistentPost(t *testing.T) {
	server := SetupTestServer(t)
	defer server.CleanupTestServer()
	testUser, err := server.DB.CreateTestUser("testuser", "test@example.com", "password123")
	if err != nil {
		t.Fatalf("Failed to create test user: %v", err)
	}
	formData := map[string]string{
		"post_id": "nonexistent-post-id",
		"content": "This is a test comment",
	}
	headers := map[string]string{
		"X-Session-Token": testUser.Token,
	}
	response, err := server.MakeFormRequest("/create-comment", formData, headers)
	if err != nil {
		t.Fatalf("Failed to make request: %v", err)
	}
	defer response.Body.Close()
	AssertResponseStatus(t, response, http.StatusNotFound)
}
func TestCreateMultipleCommentsOnSamePost(t *testing.T) {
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
	comments := []string{
		"First comment",
		"Second comment",
		"Third comment",
	}
	for i, commentContent := range comments {
		formData := map[string]string{
			"post_id": testPost.ID,
			"content": commentContent,
		}
		response, err := server.MakeFormRequest("/create-comment", formData, headers)
		if err != nil {
			t.Fatalf("Failed to make request for comment %d: %v", i+1, err)
		}
		response.Body.Close()
		AssertResponseStatus(t, response, http.StatusSeeOther)
		server.DB.AssertDatabaseHasComment(t, testPost.ID, commentContent)
	}
}
func TestCreateCommentWithSpecialCharacters(t *testing.T) {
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
	specialContent := "Comment with special chars: !@#$%^&*()_+-=[]{}|;':\",./<>?`~"
	formData := map[string]string{
		"post_id": testPost.ID,
		"content": specialContent,
	}
	headers := map[string]string{
		"X-Session-Token": testUser.Token,
	}
	response, err := server.MakeFormRequest("/create-comment", formData, headers)
	if err != nil {
		t.Fatalf("Failed to make request: %v", err)
	}
	defer response.Body.Close()
	AssertResponseStatus(t, response, http.StatusSeeOther)
	server.DB.AssertDatabaseHasComment(t, testPost.ID, specialContent)
}
func TestCreateCommentWithUnicode(t *testing.T) {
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
	unicodeContent := "Comment with unicode: 🚀🌟💻🎉 Hello 世界 مرحبا"
	formData := map[string]string{
		"post_id": testPost.ID,
		"content": unicodeContent,
	}
	headers := map[string]string{
		"X-Session-Token": testUser.Token,
	}
	response, err := server.MakeFormRequest("/create-comment", formData, headers)
	if err != nil {
		t.Fatalf("Failed to make request: %v", err)
	}
	defer response.Body.Close()
	AssertResponseStatus(t, response, http.StatusSeeOther)
	server.DB.AssertDatabaseHasComment(t, testPost.ID, unicodeContent)
}
