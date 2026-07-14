package handlers

import (
	"groupie-tracker/models"
	"groupie-tracker/search"
	"html/template"
	"net/http"
)

func (h *Handler) SearchHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "not allowed", http.StatusMethodNotAllowed)
		return
	}

	query := r.URL.Query().Get("q")

	result := search.SearchArtist(query, h.App.Artists)

	tmpl, err := template.ParseFiles("templates/index.html")
	if err != nil {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}

	data := models.HomePageData{
		Artists: result,
		Query:   query,
	}

	err = tmpl.Execute(w, data)
	if err != nil {
		http.Error(w, "template fails to execute", http.StatusInternalServerError)
		return
	}

}
