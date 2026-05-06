package main

import (
	"fmt"
)

func commandMap(cfg *config, args []string) error {
	locationAreaBatch, err := cfg.pokeapiClient.ListLocations(cfg.nextLocationsURL)
	if err != nil {
		return err
	}

	cfg.nextLocationsURL = locationAreaBatch.Next
	cfg.prevLocationsURL = locationAreaBatch.Previous

	for _, location := range locationAreaBatch.Results {
		fmt.Println(location.Name)
	}

	return nil
}
