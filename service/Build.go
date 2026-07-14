package service

import (
	"groupie-tracker/models"
)

func BuildArtistDetail(data *models.DataStore) ([]models.ArtistDetails, map[int]models.ArtistDetails) {
	dateMap := make(map[int][]string)
	for _, d := range data.Dates.Index {
		dateMap[d.ID] = d.Dates
	}

	locationMap := make(map[int][]string)
	for _, l := range data.Locations.Index {
		locationMap[l.ID] = l.Locations
	}

	relationMap := make(map[int]map[string][]string)
	for _, r := range data.Relations.Index {
		relationMap[r.ID] = r.DatesLocations
	}

	var artists []models.ArtistDetails
	artistMap := make(map[int]models.ArtistDetails)

	for _, artist := range data.Artist {
		details := models.ArtistDetails{
			Name:         artist.Name,
			ID:           artist.ID,
			Image:        artist.Image,
			Members:      artist.Members,
			CreationDate: artist.CreationDate,
			FirstAlbum:   artist.FirstAlbum,
			Dates:        dateMap[artist.ID],
			Locations:    locationMap[artist.ID],
			Relations:    relationMap[artist.ID],
		}
		artists = append(artists, details)
		artistMap[artist.ID] = details
	}
	return artists, artistMap
}
