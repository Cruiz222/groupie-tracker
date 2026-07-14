package search

import (
	"groupie-tracker/models"
	"strings"
)

func SearchArtist(query string, artists []models.ArtistDetails) []models.ArtistDetails {
	var result []models.ArtistDetails
	input := strings.ToLower(query)

	for _, artist := range artists {
		if MatchesName(artist.Name, input) ||
			MatchesMember(artist.Members, input) ||
			MatchesAlbum(artist.FirstAlbum, input) ||
			MatchesCreationYear(artist.CreationDate, input) ||
			MatchesLocation(artist.Locations, input) {

			result = append(result, artist)
		}
	}

	return result
}
