package pokemon

import (
	"encoding/json"
)

const (
	LOCATION_AREA = BASE_URL + "/location-area/"
)

type LocationAreas struct {
	Count    int        `json:"count"`
	Next     *string    `json:"next"`
	Previous *string    `json:"previous"`
	Results  []Location `json:"results"`
}

type Pokemon struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

type PokemonEncounters struct {
	Pokemon Pokemon `json:"pokemon"`
}

type LocationArea struct {
	ID                int                 `json:"id"`
	Name              string              `json:"name"`
	Location          Location            `json:"location"`
	PokemonEncounters []PokemonEncounters `json:"pokemon_encounters"`
}

type Location struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

func (c Client) GetLocations(url *string) (LocationAreas, error) {
	var endpoint string

	if url != nil {
		endpoint = *url
	} else {
		endpoint = LOCATION_AREA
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

func (c Client) GetPokemonAtLocation(location string) ([]Pokemon, error) {
	endpoint := LOCATION_AREA + location

	var location_area LocationArea
	var pokemon []Pokemon

	data, err := c.Get(endpoint)
	if err != nil {
		return pokemon, err
	}

	if err := json.Unmarshal(data, &location_area); err != nil {
		return pokemon, err
	}

	for _, encounter := range location_area.PokemonEncounters {
		pokemon = append(pokemon, encounter.Pokemon)
	}

	return pokemon, nil
}
