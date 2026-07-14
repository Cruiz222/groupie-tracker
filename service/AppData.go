package service

import (
	"groupie-tracker/models"
)

func LoadAppData() (*models.AppData, error) {
	app := &models.AppData{}

	data, err := LoadData()
	if err != nil {
		return nil, err
	}

	details, artistMap := BuildArtistDetail(data)
	app.Artists = details
	app.ArtistByID = artistMap

	return app, nil
}
