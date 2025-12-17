package main

import (
	"bufio"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"forum/internal/context"
	"forum/internal/database"
	"forum/internal/security"
	"forum/web/app"
)

func main() {
	setUpEnv()
	
	dbPath := os.Getenv("DB_PATH")
	if dbPath == "" {
		dbPath = "./internal/database/forum.db"
	}
	
	if err := database.InitDB(dbPath); err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer database.CloseDB()

	rateLimiter := security.NewRateLimiter()
	defer rateLimiter.Stop()

	// Créer une fonction helper pour appliquer tous les middlewares
	withSecurity := func(handler http.HandlerFunc) http.HandlerFunc {
		handler = security.SecurityHeadersMiddleware()(handler)
		handler = security.DDoSProtectionMiddleware()(handler)
		handler = security.RateLimitMiddleware(rateLimiter)(handler)
		return handler
	}
	mux := http.NewServeMux()
	
	mux.HandleFunc("/profile/", withSecurity(context.WithContext(app.Profile)))
	mux.HandleFunc("/my-posts", withSecurity(context.WithContext(app.MyPosts)))
	mux.HandleFunc("/liked-posts", withSecurity(context.WithContext(app.LikedPosts)))
	mux.HandleFunc("/topics", withSecurity(context.WithContext(app.Topics)))
	mux.HandleFunc("/topic/", withSecurity(context.WithContext(app.TopicDetail)))
	mux.HandleFunc("/create-topic", withSecurity(context.WithContext(app.CreateTopic)))
	mux.HandleFunc("/create-post", withSecurity(context.WithContext(app.CreatePostFromMyPosts)))
	mux.HandleFunc("/create-post-in-topic", withSecurity(context.WithContext(app.CreatePostInTopic)))
	mux.HandleFunc("/like-post", withSecurity(context.WithContext(app.LikePost)))
	mux.HandleFunc("/dislike-post", withSecurity(context.WithContext(app.DislikePost)))
	mux.HandleFunc("/like-comment", withSecurity(context.WithContext(app.LikeComment)))
	mux.HandleFunc("/dislike-comment", withSecurity(context.WithContext(app.DislikeComment)))
	mux.HandleFunc("/create-comment", withSecurity(context.WithContext(app.CreateComment)))
	mux.HandleFunc("/delete-comment", withSecurity(context.WithContext(app.DeleteComment)))
	mux.HandleFunc("/delete-post", withSecurity(context.WithContext(app.DeletePost)))
	mux.HandleFunc("/edit-post", withSecurity(context.WithContext(app.EditPost)))
	mux.HandleFunc("/edit-comment", withSecurity(context.WithContext(app.EditComment)))
	mux.HandleFunc("/notifications", withSecurity(context.WithContext(app.Notifications)))
	mux.HandleFunc("/mark-notification-read", withSecurity(context.WithContext(app.MarkNotificationRead)))
	mux.HandleFunc("/mark-all-notifications-read", withSecurity(context.WithContext(app.MarkAllNotificationsRead)))
	mux.HandleFunc("/activity", withSecurity(context.WithContext(app.Activity)))
	mux.HandleFunc("/admin", withSecurity(context.WithContext(app.AdminPanel)))
	mux.HandleFunc("/request-moderator", withSecurity(context.WithContext(app.RequestModeratorRole)))
	mux.HandleFunc("/process-moderator-request", withSecurity(context.WithContext(app.ProcessModeratorRequest)))
	mux.HandleFunc("/promote-moderator", withSecurity(context.WithContext(app.PromoteToModerator)))
	mux.HandleFunc("/demote-moderator", withSecurity(context.WithContext(app.DemoteFromModerator)))
	mux.HandleFunc("/create-report", withSecurity(context.WithContext(app.CreateReport)))
	mux.HandleFunc("/respond-report", withSecurity(context.WithContext(app.RespondToReport)))
	mux.HandleFunc("/delete-topic-admin", withSecurity(context.WithContext(app.DeleteTopicAdmin)))
	mux.HandleFunc("/register", withSecurity(context.WithContext(app.Register)))
	mux.HandleFunc("/login/", withSecurity(context.WithContext(app.Login)))
	mux.HandleFunc("/logout", withSecurity(context.WithContext(app.Logout)))
	mux.HandleFunc("/", withSecurity(context.WithContext(app.Home)))
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("web/static"))))
	mux.Handle("/uploads/", http.StripPrefix("/uploads/", http.FileServer(http.Dir("web/static/uploads"))))
	
	notFoundHandler := withSecurity(context.WithContext(app.NotFound))
	
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.Path
		
		validRoutes := []string{
			"/profile/", "/my-posts", "/liked-posts", "/topics", "/topic/",
			"/create-topic", "/create-post", "/create-post-in-topic",
			"/like-post", "/dislike-post", "/like-comment", "/dislike-comment",
			"/create-comment", "/delete-comment", "/delete-post",
			"/edit-post", "/edit-comment", "/notifications",
			"/mark-notification-read", "/mark-all-notifications-read",
			"/activity", "/admin", "/request-moderator",
			"/process-moderator-request", "/promote-moderator", "/demote-moderator",
			"/create-report", "/respond-report", "/delete-topic-admin",
			"/register", "/login/", "/logout", "/",
		}
		
		isValidRoute := false
		
		if strings.HasPrefix(path, "/static/") || strings.HasPrefix(path, "/uploads/") {
			isValidRoute = true
		} else {
			for _, route := range validRoutes {
				if route == "/" && path == "/" {
					isValidRoute = true
					break
				} else if route != "/" && strings.HasPrefix(path, route) {
					isValidRoute = true
					break
				}
			}
		}
		
		if !isValidRoute {
			notFoundHandler(w, r)
			return
		}
		
		mux.ServeHTTP(w, r)
	})
	
	// Utiliser PORT depuis .env ou valeur par défaut
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	if !strings.HasPrefix(port, ":") {
		port = ":" + port
	}

	server := &http.Server{
		Addr:         port,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
		Handler:      handler,
	}

	log.Printf("Server starting on http://localhost%s\n", port)
	log.Printf("Server timeouts configured: ReadTimeout=15s, WriteTimeout=15s, IdleTimeout=60s\n")
	if err := server.ListenAndServe(); err != nil {
		log.Fatalf("Error starting server: %v\n", err)
	}
}

func setUpEnv() {
	file, err := os.Open(".env")
	if err != nil {
		log.Fatalf(`❌ Error: Cannot open .env file

Please create a .env file in the root of the project.
You can use env.example as a template:

    cp env.example .env

Then edit .env and fill in your configuration values.
See docs/PROJECT_DOCUMENTATION.md for more details.`)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		if strings.HasPrefix(line, "#") {
			continue
		}
		parts := strings.Split(line, "=")
		if len(parts) != 2 {
			continue
		}
		os.Setenv(parts[0], parts[1])
	}
	if err := scanner.Err(); err != nil {
		log.Fatalf("Error reading .env file: %v", err)
	}
	log.Println("Environment variables loaded successfully")
}
