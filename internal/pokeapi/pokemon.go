package pokeapi

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

func decodePokemon(data []byte) (Pokemon, error) {
	pokemon := Pokemon{}
	err := json.Unmarshal(data, &pokemon)
	if err != nil {
		return Pokemon{}, err
	}

	return pokemon, nil
}

func (c *Client) GetPokemon(pokemon string) (Pokemon, error) {
	pageURL := fmt.Sprintf("%s/%s", pokemonUrl, pokemon)

	req, err := http.NewRequest("GET", pageURL, nil)
	if err != nil {
		return Pokemon{}, err
	}

	res, err := c.httpClient.Do(req)
	if err != nil {
		return Pokemon{}, err
	}
	defer res.Body.Close()

	data, err := io.ReadAll(res.Body)
	if err != nil {
		return Pokemon{}, nil
	}

	pokemonData, err := decodePokemon(data)
	if err != nil {
		return Pokemon{}, nil
	}

	return pokemonData, nil
}
