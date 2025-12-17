package app

import (
	"forum/internal/context"
	"forum/internal/types"
	"html/template"
	"net/http"
	"path/filepath"
)
const (
	TemplateDir = "web/template"
)

func GetTopicIcon(topicName string) string {
	iconMap := map[string]string{
		"Community":              "/static/icons/fortopics/Earth Rating Document.ico",
		"Emulation":              "/static/icons/fortopics/Laptop Input.ico",
		"Nostalgia":              "/static/icons/fortopics/Box with files.ico",
		"Hardware":               "/static/icons/fortopics/Chip.ico",
		"Troubleshooting":        "/static/icons/fortopics/Book Disc.ico",
		"Customization":          "/static/icons/fortopics/Chemistry with phone.ico",
		"Built-in Programs":      "/static/icons/fortopics/Paint.ico",
		"Network & Internet":     "/static/icons/fortopics/Network Drive.ico",
		"System & Performance":   "/static/icons/fortopics/Program manager.ico",
		"Multimedia":             "/static/icons/fortopics/Projector.ico",
		"Classic Games":          "/static/icons/fortopics/Constructor.ico",
		"Interface & Design":     "/static/icons/fortopics/Flying Windows.ico",
	}
	
	if icon, exists := iconMap[topicName]; exists {
		return icon
	}
	return "/static/icons/icon4.ico"
}

func RenderPage(w http.ResponseWriter, r *http.Request, templateName string, data interface{}) error {
	layoutPath := filepath.Join(TemplateDir, "layout.html")
	contentPath := filepath.Join(TemplateDir, templateName)
	
	funcMap := template.FuncMap{
		"getTopicIcon": GetTopicIcon,
	}
	
	tmpl, err := template.New("").Funcs(funcMap).ParseFiles(layoutPath, contentPath)
	if err != nil {
		return err
	}
	
	user := context.GetUserFromContext(r)
	templateData := struct {
		Data interface{}
		User *types.User
	}{
		Data: data,
		User: user,
	}
	return tmpl.ExecuteTemplate(w, "layout", templateData)
}
