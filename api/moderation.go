package api

import (
	"database/sql"
	"fmt"
	"log"

	"forum/internal/database"
	"forum/internal/types"

	"github.com/google/uuid"
)

func IsAdmin(userID string) (bool, error) {
	user, err := GetUser(userID)
	if err != nil {
		return false, err
	}
	return user.Role == types.RoleAdmin, nil
}

func IsModerator(userID string) (bool, error) {
	user, err := GetUser(userID)
	if err != nil {
		return false, err
	}
	return user.Role == types.RoleModerator || user.Role == types.RoleAdmin, nil
}

func RequestModeratorRole(userID string) error {
	var count int
	err := database.DB.QueryRow(`
		SELECT COUNT(*) FROM moderator_requests 
		WHERE user_id = ? AND status = 'pending'
	`, userID).Scan(&count)
	if err != nil {
		return err
	}
	if count > 0 {
		return fmt.Errorf("you already have a pending moderator request")
	}

	user, err := GetUser(userID)
	if err != nil {
		return err
	}
	if user.Role == types.RoleModerator || user.Role == types.RoleAdmin {
		return fmt.Errorf("you are already a moderator or admin")
	}

	requestID := uuid.New().String()
	_, err = database.DB.Exec(`
		INSERT INTO moderator_requests (id, user_id, status, created_at)
		VALUES (?, ?, 'pending', datetime('now'))
	`, requestID, userID)
	if err != nil {
		log.Printf("Failed to create moderator request: %v", err)
		return err
	}
	return nil
}

func GetModeratorRequests() ([]types.ModeratorRequestWithUser, error) {
	rows, err := database.DB.Query(`
		SELECT id, user_id, status, admin_id, admin_response, created_at, processed_at
		FROM moderator_requests
		ORDER BY created_at DESC
	`)
	if err != nil {
		log.Printf("Failed to get moderator requests: %v", err)
		return nil, err
	}
	defer rows.Close()

	var requests []types.ModeratorRequestWithUser
	for rows.Next() {
		var request types.ModeratorRequest
		var adminID sql.NullString
		var processedAt sql.NullTime
		err = rows.Scan(&request.ID, &request.UserID, &request.Status, &adminID, &request.AdminResponse,
			&request.CreatedAt, &processedAt)
		if err != nil {
			log.Printf("Failed to scan moderator request: %v", err)
			continue
		}
		if processedAt.Valid {
			request.ProcessedAt = processedAt.Time
		}

		user, err := GetUser(request.UserID)
		if err != nil {
			log.Printf("Failed to get user: %v", err)
			continue
		}

		var admin *types.User
		if adminID.Valid && adminID.String != "" {
			admin, err = GetUser(adminID.String)
			if err != nil {
				log.Printf("Failed to get admin: %v", err)
			}
		}

		requests = append(requests, types.ModeratorRequestWithUser{
			ModeratorRequest: request,
			User:             user,
			Admin:            admin,
		})
	}
	return requests, nil
}

func ProcessModeratorRequest(requestID, adminID, status, response string) error {
	if status != "approved" && status != "rejected" {
		return fmt.Errorf("invalid status: must be 'approved' or 'rejected'")
	}

	var userID string
	err := database.DB.QueryRow(`
		SELECT user_id FROM moderator_requests WHERE id = ?
	`, requestID).Scan(&userID)
	if err != nil {
		return fmt.Errorf("request not found")
	}

	_, err = database.DB.Exec(`
		UPDATE moderator_requests 
		SET status = ?, admin_id = ?, admin_response = ?, processed_at = datetime('now')
		WHERE id = ?
	`, status, adminID, response, requestID)
	if err != nil {
		log.Printf("Failed to process moderator request: %v", err)
		return err
	}

	if status == "approved" {
		_, err = database.DB.Exec(`
			UPDATE users SET role = ? WHERE id = ?
		`, types.RoleModerator, userID)
		if err != nil {
			log.Printf("Failed to update user role: %v", err)
			return err
		}
	}

	return nil
}

func PromoteToModerator(userID, adminID string) error {
	user, err := GetUser(userID)
	if err != nil {
		return err
	}
	if user.Role == types.RoleModerator {
		return fmt.Errorf("user is already a moderator")
	}
	if user.Role == types.RoleAdmin {
		return fmt.Errorf("cannot change admin role")
	}

	_, err = database.DB.Exec(`
		UPDATE users SET role = ? WHERE id = ?
	`, types.RoleModerator, userID)
	if err != nil {
		log.Printf("Failed to promote user: %v", err)
		return err
	}
	return nil
}

func DemoteFromModerator(userID, adminID string) error {
	user, err := GetUser(userID)
	if err != nil {
		return err
	}
	if user.Role != types.RoleModerator {
		return fmt.Errorf("user is not a moderator")
	}

	_, err = database.DB.Exec(`
		UPDATE users SET role = ? WHERE id = ?
	`, types.RoleUser, userID)
	if err != nil {
		log.Printf("Failed to demote user: %v", err)
		return err
	}
	return nil
}

func CreateReport(reporterID, entityType, entityID, reason, description string) error {
	isMod, err := IsModerator(reporterID)
	if err != nil {
		return err
	}
	if !isMod {
		return fmt.Errorf("only moderators and admins can create reports")
	}

	if entityType != "post" && entityType != "comment" {
		return fmt.Errorf("invalid entity type: must be 'post' or 'comment'")
	}

	validReasons := []string{"irrelevant", "obscene", "illegal", "insulting"}
	validReason := false
	for _, r := range validReasons {
		if reason == r {
			validReason = true
			break
		}
	}
	if !validReason {
		return fmt.Errorf("invalid reason: must be one of: irrelevant, obscene, illegal, insulting")
	}

	reportID := uuid.New().String()
	_, err = database.DB.Exec(`
		INSERT INTO reports (id, reporter_id, entity_type, entity_id, reason, description, status, created_at)
		VALUES (?, ?, ?, ?, ?, ?, 'pending', datetime('now'))
	`, reportID, reporterID, entityType, entityID, reason, description)
	if err != nil {
		log.Printf("Failed to create report: %v", err)
		return err
	}
	return nil
}

func GetReports() ([]types.ReportWithDetails, error) {
	rows, err := database.DB.Query(`
		SELECT id, reporter_id, entity_type, entity_id, reason, description, status, 
		       admin_id, admin_response, created_at, processed_at
		FROM reports
		ORDER BY created_at DESC
	`)
	if err != nil {
		log.Printf("Failed to get reports: %v", err)
		return nil, err
	}
	defer rows.Close()

	var reports []types.ReportWithDetails
	for rows.Next() {
		var report types.Report
		var adminID sql.NullString
		var processedAt sql.NullTime
		err = rows.Scan(&report.ID, &report.ReporterID, &report.EntityType, &report.EntityID,
			&report.Reason, &report.Description, &report.Status, &adminID, &report.AdminResponse,
			&report.CreatedAt, &processedAt)
		if err != nil {
			log.Printf("Failed to scan report: %v", err)
			continue
		}
		if processedAt.Valid {
			report.ProcessedAt = processedAt.Time
		}

		reporter, err := GetUser(report.ReporterID)
		if err != nil {
			log.Printf("Failed to get reporter: %v", err)
			continue
		}

		var admin *types.User
		if adminID.Valid && adminID.String != "" {
			admin, err = GetUser(adminID.String)
			if err != nil {
				log.Printf("Failed to get admin: %v", err)
			}
		}

		reports = append(reports, types.ReportWithDetails{
			Report:   report,
			Reporter: reporter,
			Admin:    admin,
		})
	}
	return reports, nil
}

func RespondToReport(reportID, adminID, status, response string) error {
	if status != "reviewed" && status != "resolved" {
		return fmt.Errorf("invalid status: must be 'reviewed' or 'resolved'")
	}

	_, err := database.DB.Exec(`
		UPDATE reports 
		SET status = ?, admin_id = ?, admin_response = ?, processed_at = datetime('now')
		WHERE id = ?
	`, status, adminID, response, reportID)
	if err != nil {
		log.Printf("Failed to respond to report: %v", err)
		return err
	}
	return nil
}

func DeleteTopic(topicID string) error {
	_, err := database.DB.Exec("DELETE FROM post_topics WHERE topic_id = ?", topicID)
	if err != nil {
		log.Printf("Failed to delete post topics: %v", err)
		return err
	}

	_, err = database.DB.Exec("DELETE FROM topics WHERE id = ?", topicID)
	if err != nil {
		log.Printf("Failed to delete topic: %v", err)
		return err
	}
	return nil
}

