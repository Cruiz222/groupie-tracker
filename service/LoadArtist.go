package service

import (
	"groupie-tracker/api"
	"groupie-tracker/models"
)

func LoadData() (*models.DataStore, error) {
	data := &models.DataStore{}
	BaseURL := "https://groupietrackers.herokuapp.com/api"

	err := api.FetchJSON(BaseURL+"/artists", &data.Artist)
	if err != nil {
		return nil, err
	}

	err = api.FetchJSON(BaseURL+"/dates", &data.Dates)
	if err != nil {
		return nil, err
	}

	err = api.FetchJSON(BaseURL+"/locations", &data.Locations)
	if err != nil {
		return nil, err
	}

	err = api.FetchJSON(BaseURL+"/relation", &data.Relations)
	if err != nil {
		return nil, err
	}

	return data, nil
}
