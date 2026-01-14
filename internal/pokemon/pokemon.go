package pokemon

import "encoding/json"

const (
	POKEMON = BASE_URL + "/pokemon/"
)

type Pokemon struct {
	Name           string `json:"name"`
	BaseExperience int    `json:"base_experience,omitempty"`
	URL            string `json:"url,omitempty"`
}

type Pokedex struct {
	Pokemon map[string]Pokemon
}

type PokemonEncounters struct {
	Pokemon Pokemon `json:"pokemon"`
}

func (c *Client) GetPokemon(name string) (Pokemon, error) {
	var pokemon Pokemon

	endpoint := POKEMON + name
	data, err := c.Get(endpoint)
	if err != nil {
		return pokemon, err
	}

	if err := json.Unmarshal(data, &pokemon); err != nil {
		return pokemon, err
	}

	return pokemon, nil
}
