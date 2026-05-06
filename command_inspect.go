package main

import (
	"errors"
	"fmt"

	"github.com/Sasakiai/pokedexcli/internal/pokeapi"
)

func printPokemonInfo(pokemon pokeapi.Pokemon) {
	name := pokemon.Name
	weight := pokemon.Weight
	stats := pokemon.Stats
	types := pokemon.Types

	fmt.Printf("Name: %s\n", name)
	fmt.Printf("Weight: %v\n", weight)

	fmt.Println("Stats:")
	for _, stat := range stats {
		fmt.Printf("  - %s: %v\n", stat.Stat.Name, stat.BaseStat)
	}

	fmt.Println("Types:")
	for _, pType := range types {
		fmt.Printf("  - %s\n", pType.Type.Name)
	}
}

func commandInspect(cfg *config, args []string) error {
	if len(args) == 0 {
		return errors.New("Correct usage: inspect [pokemon_name]")
	}

	pokemon := args[0]

	pokemonData, ok := cfg.pokedex[pokemon]
	if !ok {
		return errors.New("you have not caught that pokemon")
	}

	printPokemonInfo(pokemonData)

	return nil
}
