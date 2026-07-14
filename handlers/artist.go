package handlers

import (
	"html/template"
	"net/http"
	"strconv"
)

var tmpl = template.Must(template.ParseFiles("templates/artist.html"))

func (h *Handler) ArtistHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	id := r.URL.Query().Get("id")

	artistID, err := strconv.Atoi(id)
	if err != nil {
		http.Error(w, "invalid user id", http.StatusBadRequest)
		return
	}

	artist, ok := h.App.ArtistByID[artistID]
	if !ok {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}

	err = tmpl.Execute(w, artist)
	if err != nil {
		http.Error(w, "template fails to execute", http.StatusInternalServerError)
		return
	}
}
