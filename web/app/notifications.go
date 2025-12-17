package app

import (
	"forum/api"
	"forum/internal/context"
	"forum/internal/types"
	"net/http"
)

func Notifications(w http.ResponseWriter, r *http.Request) {
	user := context.GetUserFromContext(r)
	if user == nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	notifications, err := api.GetUserNotifications(user.ID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	unreadCount, err := api.GetUnreadNotificationCount(user.ID)
	if err != nil {
		unreadCount = 0
	}

	err = RenderPage(w, r, "notifications.html", struct {
		Notifications []types.NotificationWithActor
		UnreadCount   int
		User          *types.User
	}{
		Notifications: notifications,
		UnreadCount:   unreadCount,
		User:          user,
	})
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

func MarkNotificationRead(w http.ResponseWriter, r *http.Request) {
	user := context.GetUserFromContext(r)
	if user == nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	notificationID := r.FormValue("notification_id")
	if notificationID == "" {
		http.Error(w, "Notification ID required", http.StatusBadRequest)
		return
	}

	err := api.MarkNotificationAsRead(notificationID, user.ID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/notifications", http.StatusSeeOther)
}

func MarkAllNotificationsRead(w http.ResponseWriter, r *http.Request) {
	user := context.GetUserFromContext(r)
	if user == nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	err := api.MarkAllNotificationsAsRead(user.ID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/notifications", http.StatusSeeOther)
}

