package main

import (
	"time"

	"github.com/Sasakiai/pokedexcli/internal/pokeapi"
)

func main() {
	client := pokeapi.NewClient(5*time.Second, 5*time.Minute)
	config := &config{
		pokeapiClient:    client,
		nextLocationsURL: nil,
		prevLocationsURL: nil,
		pokedex:          make(map[string]pokeapi.Pokemon),
	}

	startRepl(config)
}
