package main

import (
	"fmt"
)

func commandMapBack(cfg *config, args []string) error {
	if cfg.prevLocationsURL == nil {
		fmt.Println("You're on the first page.")
		return nil
	}

	locations, err := cfg.pokeapiClient.ListLocations(cfg.prevLocationsURL)
	if err != nil {
		return err
	}

	for _, location := range locations.Results {
		fmt.Println(location.Name)
	}

	cfg.nextLocationsURL = locations.Next
	cfg.prevLocationsURL = locations.Previous

	return nil
}
