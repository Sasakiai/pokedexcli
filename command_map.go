package main

import (
	"fmt"

	"github.com/Sasakiai/pokedexcli/pokeapi"
)

func commandMap() error {
	locationAreaBatch, err := pokeapi.GetLocationAreaBatch("")
	if err != nil {
		return err
	}

	for _, location := range locationAreaBatch.Results {
		fmt.Println(location.Name)
	}

	return nil
}
