package main

import (
	"fmt"

	"github.com/Sasakiai/pokedexcli/pokeapi"
)

func commandMap(cfg *pokeapi.Config) error {
	url := ""
	if cfg.Next != nil {
		url = *cfg.Next
	}

	locationAreaBatch, err := pokeapi.GetLocationAreaBatch(url)
	if err != nil {
		return err
	}

	for _, location := range locationAreaBatch.Results {
		fmt.Println(location.Name)
	}

	cfg.Next = locationAreaBatch.Next
	cfg.Previous = locationAreaBatch.Previous

	return nil
}
