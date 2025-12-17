package app

import (
	"forum/api"
	"forum/internal/context"
	"forum/internal/types"
	"forum/internal/utils"
	"log"
	"net/http"
)

func AdminPanel(w http.ResponseWriter, r *http.Request) {
	user := context.GetUserFromContext(r)
	if user == nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	isAdmin, err := api.IsAdmin(user.ID)
	if err != nil || !isAdmin {
		http.Error(w, "Forbidden: Admin access required", http.StatusForbidden)
		return
	}

	users, err := api.GetAllUsers()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	requests, err := api.GetModeratorRequests()
	if err != nil {
		log.Printf("Failed to get moderator requests: %v", err)
		requests = []types.ModeratorRequestWithUser{}
	}

	reports, err := api.GetReports()
	if err != nil {
		log.Printf("Failed to get reports: %v", err)
		reports = []types.ReportWithDetails{}
	}

	topics, err := api.GetTopics()
	if err != nil {
		log.Printf("Failed to get topics: %v", err)
		topics = []types.Topic{}
	}

	err = RenderPage(w, r, "admin-panel.html", struct {
		Users    []types.User
		Requests []types.ModeratorRequestWithUser
		Reports  []types.ReportWithDetails
		Topics   []types.Topic
		User     *types.User
	}{
		Users:    users,
		Requests: requests,
		Reports:  reports,
		Topics:   topics,
		User:     user,
	})
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

func RequestModeratorRole(w http.ResponseWriter, r *http.Request) {
	user := context.GetUserFromContext(r)
	if user == nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	err := api.RequestModeratorRole(user.ID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	http.Redirect(w, r, "/profile", http.StatusSeeOther)
}

func ProcessModeratorRequest(w http.ResponseWriter, r *http.Request) {
	user := context.GetUserFromContext(r)
	if user == nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	isAdmin, err := api.IsAdmin(user.ID)
	if err != nil || !isAdmin {
		http.Error(w, "Forbidden: Admin access required", http.StatusForbidden)
		return
	}

	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	requestID := r.FormValue("request_id")
	status := r.FormValue("status")
	response := r.FormValue("response")

	if requestID == "" || status == "" {
		http.Error(w, "Request ID and status are required", http.StatusBadRequest)
		return
	}

	err = api.ProcessModeratorRequest(requestID, user.ID, status, response)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/admin", http.StatusSeeOther)
}

func PromoteToModerator(w http.ResponseWriter, r *http.Request) {
	user := context.GetUserFromContext(r)
	if user == nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	isAdmin, err := api.IsAdmin(user.ID)
	if err != nil || !isAdmin {
		http.Error(w, "Forbidden: Admin access required", http.StatusForbidden)
		return
	}

	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	targetUserID := r.FormValue("user_id")
	if targetUserID == "" {
		http.Error(w, "User ID is required", http.StatusBadRequest)
		return
	}

	err = api.PromoteToModerator(targetUserID, user.ID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/admin", http.StatusSeeOther)
}

func DemoteFromModerator(w http.ResponseWriter, r *http.Request) {
	user := context.GetUserFromContext(r)
	if user == nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	isAdmin, err := api.IsAdmin(user.ID)
	if err != nil || !isAdmin {
		http.Error(w, "Forbidden: Admin access required", http.StatusForbidden)
		return
	}

	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	targetUserID := r.FormValue("user_id")
	if targetUserID == "" {
		http.Error(w, "User ID is required", http.StatusBadRequest)
		return
	}

	err = api.DemoteFromModerator(targetUserID, user.ID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/admin", http.StatusSeeOther)
}

func CreateReport(w http.ResponseWriter, r *http.Request) {
	user := context.GetUserFromContext(r)
	if user == nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	isMod, err := api.IsModerator(user.ID)
	if err != nil || !isMod {
		http.Error(w, "Forbidden: Moderator access required", http.StatusForbidden)
		return
	}

	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	entityType := r.FormValue("entity_type")
	entityID := r.FormValue("entity_id")
	reason := r.FormValue("reason")
	description := r.FormValue("description")

	if entityType == "" || entityID == "" || reason == "" {
		http.Error(w, "Entity type, entity ID, and reason are required", http.StatusBadRequest)
		return
	}

	err = api.CreateReport(user.ID, entityType, entityID, reason, description)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	utils.SafeRedirect(w, r, "/admin")
}

func RespondToReport(w http.ResponseWriter, r *http.Request) {
	user := context.GetUserFromContext(r)
	if user == nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	isAdmin, err := api.IsAdmin(user.ID)
	if err != nil || !isAdmin {
		http.Error(w, "Forbidden: Admin access required", http.StatusForbidden)
		return
	}

	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	reportID := r.FormValue("report_id")
	status := r.FormValue("status")
	response := r.FormValue("response")

	if reportID == "" || status == "" {
		http.Error(w, "Report ID and status are required", http.StatusBadRequest)
		return
	}

	err = api.RespondToReport(reportID, user.ID, status, response)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/admin", http.StatusSeeOther)
}

func DeleteTopicAdmin(w http.ResponseWriter, r *http.Request) {
	user := context.GetUserFromContext(r)
	if user == nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	isAdmin, err := api.IsAdmin(user.ID)
	if err != nil || !isAdmin {
		http.Error(w, "Forbidden: Admin access required", http.StatusForbidden)
		return
	}

	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	topicID := r.FormValue("topic_id")
	if topicID == "" {
		http.Error(w, "Topic ID is required", http.StatusBadRequest)
		return
	}

	err = api.DeleteTopic(topicID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/admin", http.StatusSeeOther)
}

