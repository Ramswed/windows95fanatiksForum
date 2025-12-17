package api

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"forum/internal/database"
	"forum/internal/types"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

func CreateUser(username, email, password string) error {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		log.Printf("Failed to hash password: %v", err)
		return err
	}
	_, err = database.DB.Exec("INSERT INTO users (id, username, email, password, auth_provider, role) VALUES (?, ?, ?, ?, ?, ?)", uuid.New().String(), username, email, string(hashedPassword), "local", types.RoleUser)
	if err != nil {
		log.Printf("Failed to create user: %v", err)
		if err.Error() == "UNIQUE constraint failed: users.email" {
			return fmt.Errorf("email is already taken")
		}
		if err.Error() == "UNIQUE constraint failed: users.username" {
			return fmt.Errorf("username is already taken")
		}
		return err
	}
	return nil
}

func GetUser(id string) (*types.User, error) {
	row := database.DB.QueryRow("SELECT id, username, email, password, google_id, google_picture, github_id, github_picture, auth_provider, role, created_at FROM users WHERE id = ?", id)
	if err := row.Err(); err != nil {
		log.Printf("Failed to get user: %v", err)
		return nil, err
	}
	var user types.User
	err := row.Scan(&user.ID, &user.Username, &user.Email, &user.Password, &user.GoogleID, &user.GooglePicture, &user.GitHubID, &user.GitHubPicture, &user.AuthProvider, &user.Role, &user.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func GetUserByUsername(username string) (*types.User, error) {
	row := database.DB.QueryRow("SELECT id, username, email, password, google_id, google_picture, github_id, github_picture, auth_provider, role, created_at FROM users WHERE username = ?", username)
	if err := row.Err(); err != nil {
		return nil, err
	}
	var user types.User
	err := row.Scan(&user.ID, &user.Username, &user.Email, &user.Password, &user.GoogleID, &user.GooglePicture, &user.GitHubID, &user.GitHubPicture, &user.AuthProvider, &user.Role, &user.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func GetUserByEmail(email string) (*types.User, error) {
	row := database.DB.QueryRow("SELECT id, username, email, password, google_id, google_picture, github_id, github_picture, auth_provider, role, created_at FROM users WHERE email = ?", email)
	if err := row.Err(); err != nil {
		return nil, err
	}
	var user types.User
	err := row.Scan(&user.ID, &user.Username, &user.Email, &user.Password, &user.GoogleID, &user.GooglePicture, &user.GitHubID, &user.GitHubPicture, &user.AuthProvider, &user.Role, &user.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func Login(username, password string) (string, error) {
	user, err := GetUserByUsername(username)
	if err != nil {
		log.Printf("Failed to get user: %v", err)
		return "", fmt.Errorf("invalid username or password")
	}

	if !user.Password.Valid || user.Password.String == "" {
		if user.AuthProvider == "google" {
			return "", fmt.Errorf("this account is linked to Google. Please use 'Sign in with Google'")
		}
		if user.AuthProvider == "github" {
			return "", fmt.Errorf("this account is linked to GitHub. Please use 'Sign in with GitHub'")
		}
		return "", fmt.Errorf("no password set for this account. Please use OAuth to login")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password.String), []byte(password)); err != nil {
		log.Printf("Failed to compare password: %v", err)
		return "", fmt.Errorf("invalid username or password")
	}

	return user.ID, nil
}

func CreateSession(userID string) (string, error) {
	_, err := database.DB.Exec("DELETE FROM sessions WHERE user_id = ?", userID)
	if err != nil {
		log.Printf("Failed to delete existing sessions: %v", err)
	}
	
	sessionID := uuid.New().String()
	expiresAt := time.Now().Add(24 * time.Hour)
	_, err = database.DB.Exec("INSERT INTO sessions (id, user_id, expires_at) VALUES (?, ?, ?)", sessionID, userID, expiresAt)
	if err != nil {
		return "", err
	}
	return sessionID, nil
}

func DeleteSession(sessionID string) error {
	_, err := database.DB.Exec("DELETE FROM sessions WHERE id = ?", sessionID)
	if err != nil {
		return err
	}
	return nil
}

func getOAuthRedirectBaseURL() string {
	baseURL := os.Getenv("OAUTH_REDIRECT_BASE_URL")
	if baseURL == "" {
		baseURL = "http://localhost:8080"
	}
	return baseURL
}

func GetGoogleAuthURL() (string, error) {
	redirectURI := getOAuthRedirectBaseURL() + "/login/google/callback"

	authURL := "https://accounts.google.com/o/oauth2/auth"
	authURL += "?client_id=" + url.QueryEscape(os.Getenv("GOOGLE_CLIENT_ID"))
	authURL += "&redirect_uri=" + url.QueryEscape(redirectURI)
	authURL += "&response_type=code"
	authURL += "&scope=email profile"
	return authURL, nil
}

func GetGitHubAuthURL() (string, error) {
	redirectURI := getOAuthRedirectBaseURL() + "/login/github/callback"

	authURL := "https://github.com/login/oauth/authorize"
	authURL += "?client_id=" + url.QueryEscape(os.Getenv("GITHUB_CLIENT_ID"))
	authURL += "&redirect_uri=" + url.QueryEscape(redirectURI)
	authURL += "&scope=user:email"
	return authURL, nil
}

func GoogleAuthCallback(code string) (string, error) {
	redirectURI := getOAuthRedirectBaseURL() + "/login/google/callback"
	tokenURL := "https://oauth2.googleapis.com/token"
	data := url.Values{
		"client_id":     {os.Getenv("GOOGLE_CLIENT_ID")},
		"client_secret": {os.Getenv("GOOGLE_CLIENT_SECRET")},
		"code":          {code},
		"grant_type":    {"authorization_code"},
		"redirect_uri":  {redirectURI},
	}
	resp, err := http.PostForm(tokenURL, data)
	if err != nil {
		return "", fmt.Errorf("failed to exchange code for token: %v", err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read token response: %v", err)
	}

	var tokenData struct {
		AccessToken string `json:"access_token"`
		TokenType   string `json:"token_type"`
		ExpiresIn   int    `json:"expires_in"`
	}
	err = json.Unmarshal(body, &tokenData)
	if err != nil {
		return "", fmt.Errorf("failed to parse token response: %v", err)
	}

	userInfoURL := "https://www.googleapis.com/oauth2/v2/userinfo"
	req, err := http.NewRequest("GET", userInfoURL, nil)
	if err != nil {
		return "", fmt.Errorf("failed to create user info request: %v", err)
	}
	req.Header.Set("Authorization", "Bearer "+tokenData.AccessToken)

	client := &http.Client{}
	userResp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to fetch user info: %v", err)
	}
	defer userResp.Body.Close()

	userBody, err := io.ReadAll(userResp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read user info: %v", err)
	}

	var googleUser struct {
		ID            string `json:"id"`
		Email         string `json:"email"`
		VerifiedEmail bool   `json:"verified_email"`
		Name          string `json:"name"`
		GivenName     string `json:"given_name"`
		FamilyName    string `json:"family_name"`
		Picture       string `json:"picture"`
	}
	err = json.Unmarshal(userBody, &googleUser)
	if err != nil {
		return "", fmt.Errorf("failed to parse user info: %v", err)
	}

	existingUser, err := GetUserByEmail(googleUser.Email)
	if err == nil {
		authProvider := updateAuthProvider(existingUser.AuthProvider, "google")
		_, err = database.DB.Exec(
			"UPDATE users SET google_id = ?, google_picture = ?, auth_provider = ? WHERE id = ?",
			googleUser.ID, googleUser.Picture, authProvider, existingUser.ID,
		)
		if err != nil {
			return "", fmt.Errorf("failed to link Google account: %v", err)
		}
		return existingUser.ID, nil
	}

	username := generateUniqueUsername(googleUser.Name, googleUser.Email)
	userID := uuid.New().String()
	_, err = database.DB.Exec(
		"INSERT INTO users (id, username, email, password, google_id, google_picture, auth_provider, role) VALUES (?, ?, ?, ?, ?, ?, ?, ?)",
		userID, username, googleUser.Email, "", googleUser.ID, googleUser.Picture, "google", types.RoleUser,
	)
	if err != nil {
		return "", fmt.Errorf("failed to create user: %v", err)
	}

	return userID, nil
}

func generateUniqueUsername(name, email string) string {
	baseUsername := name
	if baseUsername == "" {
		baseUsername = email[:len(email)-len("@gmail.com")]
	}

	cleanUsername := ""
	for _, char := range baseUsername {
		if (char >= 'a' && char <= 'z') || (char >= 'A' && char <= 'Z') || (char >= '0' && char <= '9') {
			cleanUsername += string(char)
		}
	}
	cleanUsername = fmt.Sprintf("%s", cleanUsername)

	username := cleanUsername
	counter := 1
	for {
		_, err := GetUserByUsername(username)
		if err != nil {
			break
		}
		username = fmt.Sprintf("%s%d", cleanUsername, counter)
		counter++
	}

	return username
}

func GitHubAuthCallback(code string) (string, error) {
	redirectURI := getOAuthRedirectBaseURL() + "/login/github/callback"
	tokenURL := "https://github.com/login/oauth/access_token"
	data := url.Values{
		"client_id":     {os.Getenv("GITHUB_CLIENT_ID")},
		"client_secret": {os.Getenv("GITHUB_CLIENT_SECRET")},
		"code":          {code},
		"redirect_uri":  {redirectURI},
	}

	req, err := http.NewRequest("POST", tokenURL, nil)
	if err != nil {
		return "", fmt.Errorf("failed to create token request: %v", err)
	}
	req.URL.RawQuery = data.Encode()
	req.Header.Set("Accept", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to exchange code for token: %v", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read token response: %v", err)
	}

	var tokenData struct {
		AccessToken string `json:"access_token"`
		TokenType   string `json:"token_type"`
		Scope       string `json:"scope"`
	}
	err = json.Unmarshal(body, &tokenData)
	if err != nil {
		return "", fmt.Errorf("failed to parse token response: %v", err)
	}

	userInfoURL := "https://api.github.com/user"
	userReq, err := http.NewRequest("GET", userInfoURL, nil)
	if err != nil {
		return "", fmt.Errorf("failed to create user info request: %v", err)
	}
	userReq.Header.Set("Authorization", "Bearer "+tokenData.AccessToken)
	userReq.Header.Set("Accept", "application/json")

	userResp, err := client.Do(userReq)
	if err != nil {
		return "", fmt.Errorf("failed to fetch user info: %v", err)
	}
	defer userResp.Body.Close()

	userBody, err := io.ReadAll(userResp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read user info: %v", err)
	}

	var githubUser struct {
		ID        int64  `json:"id"`
		Login     string `json:"login"`
		Email     string `json:"email"`
		Name      string `json:"name"`
		AvatarURL string `json:"avatar_url"`
	}
	err = json.Unmarshal(userBody, &githubUser)
	if err != nil {
		return "", fmt.Errorf("failed to parse user info: %v", err)
	}

	if githubUser.Email == "" {
		emailsURL := "https://api.github.com/user/emails"
		emailReq, err := http.NewRequest("GET", emailsURL, nil)
		if err != nil {
			return "", fmt.Errorf("failed to create emails request: %v", err)
		}
		emailReq.Header.Set("Authorization", "Bearer "+tokenData.AccessToken)
		emailReq.Header.Set("Accept", "application/json")

		emailResp, err := client.Do(emailReq)
		if err != nil {
			return "", fmt.Errorf("failed to fetch emails: %v", err)
		}
		defer emailResp.Body.Close()

		emailBody, err := io.ReadAll(emailResp.Body)
		if err != nil {
			return "", fmt.Errorf("failed to read emails: %v", err)
		}

		var emails []struct {
			Email    string `json:"email"`
			Primary  bool   `json:"primary"`
			Verified bool   `json:"verified"`
		}
		err = json.Unmarshal(emailBody, &emails)
		if err != nil {
			return "", fmt.Errorf("failed to parse emails: %v", err)
		}

		for _, email := range emails {
			if email.Primary && email.Verified {
				githubUser.Email = email.Email
				break
			}
		}

		if githubUser.Email == "" {
			for _, email := range emails {
				if email.Verified {
					githubUser.Email = email.Email
					break
				}
			}
		}
	}

	if githubUser.Email == "" {
		return "", fmt.Errorf("could not retrieve email from GitHub account")
	}

	existingUser, err := GetUserByEmail(githubUser.Email)
	if err == nil {
		authProvider := updateAuthProvider(existingUser.AuthProvider, "github")
		_, err = database.DB.Exec(
			"UPDATE users SET github_id = ?, github_picture = ?, auth_provider = ? WHERE id = ?",
			fmt.Sprintf("%d", githubUser.ID), githubUser.AvatarURL, authProvider, existingUser.ID,
		)
		if err != nil {
			return "", fmt.Errorf("failed to link GitHub account: %v", err)
		}
		return existingUser.ID, nil
	}

	username := generateUniqueUsername(githubUser.Login, githubUser.Email)
	if username == "" {
		username = generateUniqueUsername(githubUser.Name, githubUser.Email)
	}
	userID := uuid.New().String()
	_, err = database.DB.Exec(
		"INSERT INTO users (id, username, email, password, github_id, github_picture, auth_provider, role) VALUES (?, ?, ?, ?, ?, ?, ?, ?)",
		userID, username, githubUser.Email, "", fmt.Sprintf("%d", githubUser.ID), githubUser.AvatarURL, "github", types.RoleUser,
	)
	if err != nil {
		return "", fmt.Errorf("failed to create user: %v", err)
	}

	return userID, nil
}

func updateAuthProvider(current, newProvider string) string {
	if current == "" || current == "local" {
		if current == "" {
			return newProvider
		}
		return "local," + newProvider
	}

	if strings.Contains(current, newProvider) {
		return current
	}

	return current + "," + newProvider
}

func GetAllUsers() ([]types.User, error) {
	rows, err := database.DB.Query(`
		SELECT id, username, email, password, google_id, google_picture, github_id, github_picture, auth_provider, role, created_at
		FROM users
		ORDER BY created_at DESC
	`)
	if err != nil {
		log.Printf("Failed to get users: %v", err)
		return nil, err
	}
	defer rows.Close()

	var users []types.User
	for rows.Next() {
		var user types.User
		err = rows.Scan(&user.ID, &user.Username, &user.Email, &user.Password, &user.GoogleID, &user.GooglePicture,
			&user.GitHubID, &user.GitHubPicture, &user.AuthProvider, &user.Role, &user.CreatedAt)
		if err != nil {
			log.Printf("Failed to scan user: %v", err)
			continue
		}
		users = append(users, user)
	}
	return users, nil
}
