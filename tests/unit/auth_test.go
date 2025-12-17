package testing
import (
	"net/http"
	"testing"
)
func TestRegisterSuccess(t *testing.T) {
	server := SetupTestServer(t)
	defer server.CleanupTestServer()
	formData := map[string]string{
		"username":         "testuser",
		"email":            "test@example.com",
		"password":         "password123",
		"confirm-password": "password123",
	}
	response, err := server.MakeFormRequest("/register", formData, nil)
	if err != nil {
		t.Fatalf("Failed to make request: %v", err)
	}
	defer response.Body.Close()
	AssertResponseStatus(t, response, http.StatusOK)
	AssertResponseBodyContains(t, response, "User created successfully")
	server.DB.AssertDatabaseHasUser(t, "testuser", "test@example.com")
}
func TestRegisterPasswordMismatch(t *testing.T) {
	server := SetupTestServer(t)
	defer server.CleanupTestServer()
	formData := map[string]string{
		"username":         "testuser",
		"email":            "test@example.com",
		"password":         "password123",
		"confirm-password": "differentpassword",
	}
	response, err := server.MakeFormRequest("/register", formData, nil)
	if err != nil {
		t.Fatalf("Failed to make request: %v", err)
	}
	defer response.Body.Close()
	AssertResponseStatus(t, response, http.StatusOK)
	AssertResponseBodyContains(t, response, "Passwords do not match")
	AssertResponseBodyNotContains(t, response, "User created successfully")
}
func TestRegisterDuplicateEmail(t *testing.T) {
	server := SetupTestServer(t)
	defer server.CleanupTestServer()
	_, err := server.DB.CreateTestUser("existinguser", "test@example.com", "password123")
	if err != nil {
		t.Fatalf("Failed to create test user: %v", err)
	}
	formData := map[string]string{
		"username":         "newuser",
		"email":            "test@example.com",
		"password":         "password123",
		"confirm-password": "password123",
	}
	response, err := server.MakeFormRequest("/register", formData, nil)
	if err != nil {
		t.Fatalf("Failed to make request: %v", err)
	}
	defer response.Body.Close()
	AssertResponseStatus(t, response, http.StatusOK)
	AssertResponseBodyContains(t, response, "email")
	AssertResponseBodyNotContains(t, response, "User created successfully")
}
func TestRegisterDuplicateUsername(t *testing.T) {
	server := SetupTestServer(t)
	defer server.CleanupTestServer()
	_, err := server.DB.CreateTestUser("testuser", "existing@example.com", "password123")
	if err != nil {
		t.Fatalf("Failed to create test user: %v", err)
	}
	formData := map[string]string{
		"username":         "testuser",
		"email":            "new@example.com",
		"password":         "password123",
		"confirm-password": "password123",
	}
	response, err := server.MakeFormRequest("/register", formData, nil)
	if err != nil {
		t.Fatalf("Failed to make request: %v", err)
	}
	defer response.Body.Close()
	AssertResponseStatus(t, response, http.StatusOK)
	AssertResponseBodyContains(t, response, "username")
	AssertResponseBodyNotContains(t, response, "User created successfully")
}
func TestRegisterEmptyFields(t *testing.T) {
	server := SetupTestServer(t)
	defer server.CleanupTestServer()
	formData := map[string]string{
		"username":         "",
		"email":            "",
		"password":         "",
		"confirm-password": "",
	}
	response, err := server.MakeFormRequest("/register", formData, nil)
	if err != nil {
		t.Fatalf("Failed to make request: %v", err)
	}
	defer response.Body.Close()
	AssertResponseStatus(t, response, http.StatusOK)
	AssertResponseBodyNotContains(t, response, "User created successfully")
}
func TestLoginSuccess(t *testing.T) {
	server := SetupTestServer(t)
	defer server.CleanupTestServer()
	testUser, err := server.DB.CreateTestUser("testuser", "test@example.com", "password123")
	if err != nil {
		t.Fatalf("Failed to create test user: %v", err)
	}
	formData := map[string]string{
		"username": "testuser",
		"password": "password123",
	}
	response, err := server.MakeFormRequest("/login", formData, nil)
	if err != nil {
		t.Fatalf("Failed to make request: %v", err)
	}
	defer response.Body.Close()
	AssertResponseStatus(t, response, http.StatusSeeOther)
	cookies := response.Cookies()
	sessionCookie := findCookie(cookies, "session")
	if sessionCookie == nil {
		t.Error("Expected session cookie to be set")
	}
	server.DB.AssertDatabaseHasSession(t, testUser.ID)
}
func TestLoginInvalidCredentials(t *testing.T) {
	server := SetupTestServer(t)
	defer server.CleanupTestServer()
	_, err := server.DB.CreateTestUser("testuser", "test@example.com", "password123")
	if err != nil {
		t.Fatalf("Failed to create test user: %v", err)
	}
	formData := map[string]string{
		"username": "testuser",
		"password": "wrongpassword",
	}
	response, err := server.MakeFormRequest("/login", formData, nil)
	if err != nil {
		t.Fatalf("Failed to make request: %v", err)
	}
	defer response.Body.Close()
	AssertResponseStatus(t, response, http.StatusOK)
	AssertResponseBodyContains(t, response, "Invalid username or password")
	cookies := response.Cookies()
	sessionCookie := findCookie(cookies, "session")
	if sessionCookie != nil {
		t.Error("Expected no session cookie to be set")
	}
}
func TestLoginNonexistentUser(t *testing.T) {
	server := SetupTestServer(t)
	defer server.CleanupTestServer()
	formData := map[string]string{
		"username": "nonexistentuser",
		"password": "password123",
	}
	response, err := server.MakeFormRequest("/login", formData, nil)
	if err != nil {
		t.Fatalf("Failed to make request: %v", err)
	}
	defer response.Body.Close()
	AssertResponseStatus(t, response, http.StatusOK)
	AssertResponseBodyContains(t, response, "Invalid username or password")
}
func TestLogoutSuccess(t *testing.T) {
	server := SetupTestServer(t)
	defer server.CleanupTestServer()
	testUser, err := server.DB.CreateTestUser("testuser", "test@example.com", "password123")
	if err != nil {
		t.Fatalf("Failed to create test user: %v", err)
	}
	headers := map[string]string{
		"X-Session-Token": testUser.Token,
	}
	response, err := server.MakeRequest("GET", "/logout", nil, headers)
	if err != nil {
		t.Fatalf("Failed to make request: %v", err)
	}
	defer response.Body.Close()
	AssertResponseStatus(t, response, http.StatusSeeOther)
	cookies := response.Cookies()
	sessionCookie := findCookie(cookies, "session")
	if sessionCookie != nil && sessionCookie.Value != "" {
		t.Error("Expected session cookie to be cleared")
	}
}
func findCookie(cookies []*http.Cookie, name string) *http.Cookie {
	for _, cookie := range cookies {
		if cookie.Name == name {
			return cookie
		}
	}
	return nil
}
