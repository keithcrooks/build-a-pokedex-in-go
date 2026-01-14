package pokemon

import (
	"encoding/json"
)

type LocationAreas struct {
	Count    int       `json:"count"`
	Next     *string   `json:"next"`
	Previous *string   `json:"previous"`
	Results  []Results `json:"results"`
}
type Results struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

func (c Client) GetLocations(url *string) (LocationAreas, error) {
	var endpoint string

	if url != nil {
		endpoint = *url
	} else {
		endpoint = BASE_URL + "/location-area/"
	}

	var locations LocationAreas

	data, err := c.Get(endpoint)
	if err != nil {
		return locations, err
	}

	if err := json.Unmarshal(data, &locations); err != nil {
		return locations, err
	}

	return locations, nil
}
