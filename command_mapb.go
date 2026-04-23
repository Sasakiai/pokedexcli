package main

import (
	"fmt"

	"github.com/Sasakiai/pokedexcli/pokeapi"
)

func commandMapBack(cfg *pokeapi.Config) error {
	if cfg.Previous == nil {
		fmt.Println("You're on the first page.")
		return nil
	}

	locationAreaBatch, err := pokeapi.GetLocationAreaBatch(*cfg.Previous)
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
