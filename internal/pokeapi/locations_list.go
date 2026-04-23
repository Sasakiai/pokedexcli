package pokeapi

import (
	"encoding/json"
	"io"
	"net/http"
)

func (c *Client) ListLocations(pageURL *string) (LocationAreaBatch, error) {
	url := baseUrl + "/location-area"
	if pageURL != nil {
		url = *pageURL
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return LocationAreaBatch{}, err
	}

	res, err := c.httpClient.Do(req)
	if err != nil {
		return LocationAreaBatch{}, err
	}
	defer res.Body.Close()

	data, err := io.ReadAll(res.Body)
	if err != nil {
		return LocationAreaBatch{}, err
	}

	locations := LocationAreaBatch{}
	err = json.Unmarshal(data, &locations)
	if err != nil {
		return LocationAreaBatch{}, err
	}

	return locations, nil
}
