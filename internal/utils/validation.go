package utils

import (
	"fmt"
	"regexp"
	"strings"
	"unicode"
)

const (
	MinUsernameLength = 3
	MaxUsernameLength = 50
	MinPasswordLength = 8
	MaxPasswordLength = 128
	MinTitleLength    = 1
	MaxTitleLength    = 200
	MinContentLength  = 1
	MaxContentLength  = 10000
	MinCommentLength  = 1
	MaxCommentLength  = 5000
	MaxEmailLength    = 255
)

var (
	emailRegex = regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)
	usernameRegex = regexp.MustCompile(`^[a-zA-Z0-9_]+$`)
)

func ValidateUsername(username string) error {
	username = strings.TrimSpace(username)
	
	if username == "" {
		return fmt.Errorf("username is required")
	}
	
	if len(username) < MinUsernameLength {
		return fmt.Errorf("username must be at least %d characters long", MinUsernameLength)
	}
	
	if len(username) > MaxUsernameLength {
		return fmt.Errorf("username must be at most %d characters long", MaxUsernameLength)
	}
	
	if !usernameRegex.MatchString(username) {
		return fmt.Errorf("username can only contain letters, numbers, and underscores")
	}
	
	return nil
}

func ValidateEmail(email string) error {
	email = strings.TrimSpace(email)
	
	if email == "" {
		return fmt.Errorf("email is required")
	}
	
	if len(email) > MaxEmailLength {
		return fmt.Errorf("email must be at most %d characters long", MaxEmailLength)
	}
	
	if !emailRegex.MatchString(email) {
		return fmt.Errorf("invalid email format")
	}
	
	return nil
}

func ValidatePassword(password string) error {
	if password == "" {
		return fmt.Errorf("password is required")
	}
	
	if len(password) < MinPasswordLength {
		return fmt.Errorf("password must be at least %d characters long", MinPasswordLength)
	}
	
	if len(password) > MaxPasswordLength {
		return fmt.Errorf("password must be at most %d characters long", MaxPasswordLength)
	}
	
	var hasUpper, hasLower, hasNumber bool
	for _, char := range password {
		switch {
		case unicode.IsUpper(char):
			hasUpper = true
		case unicode.IsLower(char):
			hasLower = true
		case unicode.IsNumber(char):
			hasNumber = true
		}
	}
	
	if !hasUpper || !hasLower || !hasNumber {
		return fmt.Errorf("password must contain at least one uppercase letter, one lowercase letter, and one number")
	}
	
	return nil
}

func ValidateTitle(title string) error {
	title = strings.TrimSpace(title)
	
	if title == "" {
		return fmt.Errorf("title is required")
	}
	
	if len(title) < MinTitleLength {
		return fmt.Errorf("title must be at least %d characters long", MinTitleLength)
	}
	
	if len(title) > MaxTitleLength {
		return fmt.Errorf("title must be at most %d characters long", MaxTitleLength)
	}
	
	return nil
}

func ValidateContent(content string) error {
	content = strings.TrimSpace(content)
	
	if content == "" {
		return fmt.Errorf("content is required")
	}
	
	if len(content) < MinContentLength {
		return fmt.Errorf("content must be at least %d characters long", MinContentLength)
	}
	
	if len(content) > MaxContentLength {
		return fmt.Errorf("content must be at most %d characters long", MaxContentLength)
	}
	
	return nil
}

func ValidateComment(content string) error {
	content = strings.TrimSpace(content)
	
	if content == "" {
		return fmt.Errorf("comment is required")
	}
	
	if len(content) < MinCommentLength {
		return fmt.Errorf("comment must be at least %d characters long", MinCommentLength)
	}
	
	if len(content) > MaxCommentLength {
		return fmt.Errorf("comment must be at most %d characters long", MaxCommentLength)
	}
	
	return nil
}

func SanitizeInput(input string, maxLength int) string {
	input = strings.TrimSpace(input)
	if len(input) > maxLength {
		return input[:maxLength]
	}
	return input
}
