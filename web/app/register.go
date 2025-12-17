package app

import (
	"log"
	"net/http"

	"forum/api"
	"forum/internal/types"
	"forum/internal/utils"
)
func Register(w http.ResponseWriter, r *http.Request) {
	if r.Method == "POST" {
		username := r.FormValue("username")
		email := r.FormValue("email")
		password := r.FormValue("password")
		confirmPassword := r.FormValue("confirm-password")
		
		// Validation
		if err := utils.ValidateUsername(username); err != nil {
			RenderPage(w, r, "register.html", types.Response{
				Success: "",
				Error:   err.Error(),
			})
			return
		}
		
		if err := utils.ValidateEmail(email); err != nil {
			RenderPage(w, r, "register.html", types.Response{
				Success: "",
				Error:   err.Error(),
			})
			return
		}
		
		if err := utils.ValidatePassword(password); err != nil {
			RenderPage(w, r, "register.html", types.Response{
				Success: "",
				Error:   err.Error(),
			})
			return
		}
		
		if password != confirmPassword {
			RenderPage(w, r, "register.html", types.Response{
				Success: "",
				Error:   "Passwords do not match",
			})
			return
		}
		
		err := api.CreateUser(username, email, password)
		if err != nil {
			RenderPage(w, r, "register.html", types.Response{
				Success: "",
				Error:   err.Error(),
			})
			return
		}
		RenderPage(w, r, "register.html", types.Response{
			Success: "User created successfully",
			Error:   "",
		})
		return
	}
	err := RenderPage(w, r, "register.html", types.Response{
		Success: "",
		Error:   "",
	})
	if err != nil {
		log.Printf("Failed to render register page: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
}
