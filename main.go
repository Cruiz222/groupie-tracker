package main

import (
	"groupie-tracker/handlers"
	"groupie-tracker/service"
	"log"
	"net/http"
)

func main() {
	data, err := service.LoadAppData()
	if err != nil {
		log.Fatal(err)
	}

	h := &handlers.Handler{
		App: data,
	}

	http.HandleFunc("/", h.HomeHandler)
	http.HandleFunc("/artist", h.ArtistHandler)
	http.HandleFunc("/search", h.SearchHandler)

	log.Println("server started on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
