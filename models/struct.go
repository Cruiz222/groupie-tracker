package models

type Artist struct {
	Name         string   `json:"name"`
	ID           int      `json:"id"`
	Image        string   `json:"image"`
	FirstAlbum   string   `json:"firstAlbum"`
	CreationDate int      `json:"creationDate"`
	Members      []string `json:"members"`
}

type ArtistDetails struct {
	Name         string              `json:"name"`
	ID           int                 `json:"id"`
	Image        string              `json:"image"`
	CreationDate int                 `json:"creationDate"`
	Members      []string            `json:"members"`
	Dates        []string            `json:"dates"`
	Locations    []string            `json:"locations"`
	Relations    map[string][]string `json:"relations"`
	FirstAlbum   string              `json:"firstAlbum"`
}

type LocationResponse struct {
	Index []Location `json:"index"`
}

type Location struct {
	ID        int      `json:"id"`
	Locations []string `json:"locations"`
}

type DateResponse struct {
	Index []Date `json:"index"`
}

type Date struct {
	ID    int      `json:"id"`
	Dates []string `json:"dates"`
}

type RelationResponse struct {
	Index []Relation `json:"index"`
}

type Relation struct {
	ID             int                 `json:"id"`
	DatesLocations map[string][]string `json:"datesLocations"`
}

type DataStore struct {
	Artist    []Artist
	Dates     DateResponse
	Locations LocationResponse
	Relations RelationResponse
}

type AppData struct {
	Artists    []ArtistDetails
	ArtistByID map[int]ArtistDetails
}

type HomePageData struct {
	Artists []ArtistDetails
	Query   string
}
