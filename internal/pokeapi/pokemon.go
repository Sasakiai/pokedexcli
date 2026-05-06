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

	if val, ok := c.cache.Get(pageURL); ok {
		pokemonData, err := decodePokemon(val)
		if err != nil {
			return Pokemon{}, err
		}

		return pokemonData, nil
	}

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
		return Pokemon{}, err
	}

	pokemonData, err := decodePokemon(data)
	if err != nil {
		return Pokemon{}, err
	}

	c.cache.Add(pageURL, data)

	return pokemonData, nil
}
