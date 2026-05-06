package main

import "fmt"

func commandExplore(cfg *config) error {
	locationDetails, err := cfg.pokeapiClient.LocationDetails("canalave-city-area")
	if err != nil {
		return err
	}

	fmt.Printf("Exploring %s...\n", "canalave-city-area")
	fmt.Println("Found Pokemon:")
	for _, pokemonEncounter := range locationDetails.PokemonEncounters {
		fmt.Println(pokemonEncounter.Pokemon.Name)
	}

	return nil
}
