package pokeapi

import (
	"encoding/json"
	"io"
	"net/http"
)

type Config struct {
	Next     *string `json:"next"`
	Previous *string `json:"previous"`
}

type LocationAreaBatch struct {
	Config
	Count   int `json:"count"`
	Results []struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"results"`
}

func GetApiURL() string {
	return "https://pokeapi.co/api/v2/"
}

func GetLocationAreaBatch(endpoint string) (LocationAreaBatch, error) {
	endpointURL := GetApiURL()

	if endpoint == "" {
		endpointURL += "location-area"
	} else {
		endpointURL = endpoint
	}

	res, err := http.Get(endpointURL)
	if err != nil {
		return LocationAreaBatch{}, err
	}
	defer res.Body.Close()

	data, err := io.ReadAll(res.Body)
	if err != nil {
		return LocationAreaBatch{}, err
	}

	locationAreaBatch := LocationAreaBatch{}
	err = json.Unmarshal(data, &locationAreaBatch)
	if err != nil {
		return LocationAreaBatch{}, err
	}

	return locationAreaBatch, nil
}
