package database

import (
	"database/sql"
	_ "embed"
	"fmt"
	"log"
	"strings"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

//go:embed schema.sql
var schemaSQL string

var DB *sql.DB

func InitDB(filepath string) error {
	var err error
	DB, err = sql.Open("sqlite3", filepath)
	if err != nil {
		return err
	}

	_, err = DB.Exec("PRAGMA foreign_keys = ON;")
	if err != nil {
		return err
	}

	if err = DB.Ping(); err != nil {
		return err
	}

	if err = createTables(); err != nil {
		return err
	}

	if err = migrateDatabase(); err != nil {
		return err
	}

	if err = initializeDefaultTopics(); err != nil {
		return err
	}

	if err = cleanupExpiredSessions(); err != nil {
		log.Printf("Warning: Could not cleanup expired sessions: %v", err)
	}

	log.Println("Database initialized successfully")
	return nil
}

func createTables() error {
	statements := strings.Split(schemaSQL, ";")
	for _, stmt := range statements {
		stmt = strings.TrimSpace(stmt)
		if stmt == "" {
			continue
		}
		if _, err := DB.Exec(stmt); err != nil {
			return err
		}
	}
	return nil
}

func migrateDatabase() error {
	var count int
	err := DB.QueryRow(`
		SELECT COUNT(*) FROM pragma_table_info('users') 
		WHERE name = 'role'
	`).Scan(&count)
	
	if err != nil {
		log.Printf("Warning: Could not check for 'role' column, attempting to add it: %v", err)
		_, err = DB.Exec("ALTER TABLE users ADD COLUMN role TEXT DEFAULT 'user'")
		if err != nil {
			if strings.Contains(err.Error(), "duplicate column") || strings.Contains(err.Error(), "already exists") {
				log.Println("'role' column already exists in users table")
			} else {
				return fmt.Errorf("failed to add 'role' column: %v", err)
			}
		} else {
			log.Println("Added 'role' column to users table")
		}
		return nil
	}

	if count == 0 {
		_, err = DB.Exec("ALTER TABLE users ADD COLUMN role TEXT DEFAULT 'user'")
		if err != nil {
			if strings.Contains(err.Error(), "duplicate column") || strings.Contains(err.Error(), "already exists") {
				log.Println("'role' column already exists in users table")
			} else {
				return fmt.Errorf("failed to add 'role' column: %v", err)
			}
		} else {
			log.Println("Added 'role' column to users table")
			_, err = DB.Exec("UPDATE users SET role = 'user' WHERE role IS NULL")
			if err != nil {
				log.Printf("Warning: Could not update existing users' roles: %v", err)
			}
		}
	} else {
		_, err = DB.Exec("UPDATE users SET role = 'user' WHERE role IS NULL")
		if err != nil {
			log.Printf("Warning: Could not update existing users' roles: %v", err)
		}
	}

	return nil
}

func initializeDefaultTopics() error {
	defaultTopics := []struct {
		name        string
		description string
	}{
		{"Interface & Design", "Discussion about the iconic Windows 95 user interface"},
		{"Classic Games", "Minesweeper, Solitaire, Pinball and other built-in games"},
		{"Multimedia", "CD Player, Media Player, sound recorder"},
		{"System & Performance", "Memory management, multitasking, system stability"},
		{"Network & Internet", "Network connections, TCP/IP, Internet Explorer"},
		{"Built-in Programs", "Notepad, Paint, Calculator, WordPad"},
		{"Customization", "Themes, wallpapers, system sounds"},
		{"Troubleshooting", "Problem solving, BSOD, system repair"},
		{"Hardware", "Compatibility, drivers, peripherals"},
		{"Nostalgia", "Memories, anecdotes, emotions related to Win95"},
		{"Emulation", "Virtualization, reverse engineering, preservation"},
		{"Community", "Meetups, events, community projects"},
	}

	validTopicNames := make(map[string]bool)
	for _, topic := range defaultTopics {
		validTopicNames[topic.name] = true
	}

	var topicCount int
	err := DB.QueryRow("SELECT COUNT(*) FROM topics").Scan(&topicCount)
	if err != nil {
		log.Printf("Warning: Could not count topics: %v", err)
	} else if topicCount > 0 {
		rows, err := DB.Query("SELECT name FROM topics")
		if err != nil {
			log.Printf("Warning: Could not fetch existing topics: %v", err)
		} else {
			defer rows.Close()
			topicsToDelete := []string{}
			for rows.Next() {
				var topicName string
				if err := rows.Scan(&topicName); err != nil {
					continue
				}
				if !validTopicNames[topicName] {
					topicsToDelete = append(topicsToDelete, topicName)
				}
			}

			if len(topicsToDelete) > 0 {
				log.Printf("Removing %d old topics that are not Windows 95 topics...", len(topicsToDelete))
				placeholders := strings.Repeat("?,", len(topicsToDelete))
				placeholders = placeholders[:len(placeholders)-1]
				deleteQuery := fmt.Sprintf("DELETE FROM topics WHERE name IN (%s)", placeholders)
				args := make([]interface{}, len(topicsToDelete))
				for i, name := range topicsToDelete {
					args[i] = name
				}
				_, err = DB.Exec(deleteQuery, args...)
				if err != nil {
					log.Printf("Warning: Could not delete old topics: %v", err)
				} else {
					log.Printf("Deleted %d old topics successfully", len(topicsToDelete))
				}
			}
		}
	}

	for _, topic := range defaultTopics {
		var exists int
		err = DB.QueryRow("SELECT COUNT(*) FROM topics WHERE name = ?", topic.name).Scan(&exists)
		if err != nil {
			log.Printf("Warning: Could not check if topic '%s' exists: %v", topic.name, err)
			continue
		}

		if exists == 0 {
			_, err = DB.Exec(`
				INSERT INTO topics (id, name, description, created_at) 
				VALUES (?, ?, ?, datetime('now'))
			`, generateID(), topic.name, topic.description)
			if err != nil {
				log.Printf("Warning: Could not create topic '%s': %v", topic.name, err)
				continue
			}
			log.Printf("Created topic: %s", topic.name)
		}
	}

	log.Println("Windows 95 topics initialized successfully")
	return nil
}

func generateID() string {
	return fmt.Sprintf("topic-%d", time.Now().UnixNano())
}

func cleanupExpiredSessions() error {
	_, err := DB.Exec("DELETE FROM sessions WHERE expires_at < datetime('now')")
	if err != nil {
		return fmt.Errorf("failed to cleanup expired sessions: %v", err)
	}
	return nil
}

func CloseDB() error {
	if DB != nil {
		return DB.Close()
	}
	return nil
}
