package main

import (
	"fmt"
	"os"

	"github.com/Sasakiai/pokedexcli/pokeapi"
)

func commandExit(cfg *pokeapi.Config) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)

	return nil
}
