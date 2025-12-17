package utils

import (
	"net/http"
	"net/url"
	"strings"
)

func SafeRedirect(w http.ResponseWriter, r *http.Request, fallback string) {
	referer := r.Header.Get("Referer")
	if referer == "" {
		http.Redirect(w, r, fallback, http.StatusSeeOther)
		return
	}

	refererURL, err := url.Parse(referer)
	if err != nil {
		http.Redirect(w, r, fallback, http.StatusSeeOther)
		return
	}

	if refererURL.Host == "" {
		if strings.HasPrefix(refererURL.Path, "/") {
			redirectPath := refererURL.Path
			if refererURL.RawQuery != "" {
				redirectPath += "?" + refererURL.RawQuery
			}
			http.Redirect(w, r, redirectPath, http.StatusSeeOther)
			return
		}
		http.Redirect(w, r, fallback, http.StatusSeeOther)
		return
	}

	if refererURL.Host != r.Host {
		http.Redirect(w, r, fallback, http.StatusSeeOther)
		return
	}

	redirectPath := refererURL.Path
	if refererURL.RawQuery != "" {
		redirectPath += "?" + refererURL.RawQuery
	}

	if !strings.HasPrefix(redirectPath, "/") {
		redirectPath = fallback
	}

	http.Redirect(w, r, redirectPath, http.StatusSeeOther)
}
