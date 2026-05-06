package pokeapi

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

func decodeLocationDetails(data []byte) (LocationAreaDetails, error) {
	locationDetails := LocationAreaDetails{}
	err := json.Unmarshal(data, &locationDetails)
	if err != nil {
		return LocationAreaDetails{}, err
	}

	return locationDetails, nil
}

func (c *Client) LocationDetails(location string) (LocationAreaDetails, error) {
	pageURL := fmt.Sprintf("%s/location-area/%s", baseUrl, location)

	if val, ok := c.cache.Get(pageURL); ok {
		locationDetails, err := decodeLocationDetails(val)
		if err != nil {
			return LocationAreaDetails{}, err
		}

		return locationDetails, nil
	}

	req, err := http.NewRequest("GET", pageURL, nil)
	if err != nil {
		return LocationAreaDetails{}, err
	}

	res, err := c.httpClient.Do(req)
	if err != nil {
		return LocationAreaDetails{}, err
	}
	defer res.Body.Close()

	data, err := io.ReadAll(res.Body)
	if err != nil {
		return LocationAreaDetails{}, err
	}

	locationDetails, err := decodeLocationDetails(data)
	if err != nil {
		return LocationAreaDetails{}, err
	}

	c.cache.Add(pageURL, data)

	return locationDetails, nil
}
