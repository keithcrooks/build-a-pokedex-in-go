package pokemon

import "encoding/json"

const (
	POKEMON = BASE_URL + "/pokemon/"
)

type Pokemon struct {
	Name           string  `json:"name"`
	BaseExperience int     `json:"base_experience,omitempty"`
	Height         int     `json:"height,omitempty"`
	Weight         int     `json:"weight,omitempty"`
	Stats          []Stats `json:"stats,omitempty"`
	Types          []Types `json:"types,omitempty"`
	URL            string  `json:"url,omitempty"`
}

type Stat struct {
	Name string `json:"name,omitempty"`
	URL  string `json:"url,omitempty"`
}

type Stats struct {
	BaseStat int  `json:"base_stat,omitempty"`
	Effort   int  `json:"effort,omitempty"`
	Stat     Stat `json:"stat,omitempty"`
}

type Type struct {
	Name string `json:"name,omitempty"`
	URL  string `json:"url,omitempty"`
}

type Types struct {
	Slot int  `json:"slot,omitempty"`
	Type Type `json:"type,omitempty"`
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
