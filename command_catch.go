package main

import (
	"errors"
	"fmt"
	"math/rand"
	"time"
)

func catchTimeout() {
	time.Sleep(1 * time.Second)
	fmt.Println("...")
	time.Sleep(1 * time.Second)
	fmt.Println("...")
	time.Sleep(1 * time.Second)
}

func commandCatch(cfg *config, args []string) error {
	if len(args) == 0 {
		return errors.New("Correct usage: catch [pokemon_name]")
	}
	pokemon := args[0]

	pokemonData, err := cfg.pokeapiClient.GetPokemon(pokemon)
	if err != nil {
		return err
	}

	const maxBaseExp = 300.0
	catchChance := max(0.05, 1.0-(float64(pokemonData.BaseExperience)/maxBaseExp))
	roll := rand.Float64()
	caught := roll < catchChance

	fmt.Printf("Chance to catch: %.2f%%\n", catchChance*100)
	fmt.Printf("Throwing a Pokeball at %s...\n", pokemon)
	catchTimeout()

	if caught {
		fmt.Printf("%s was caught!\n", pokemon)
		cfg.pokedex[pokemon] = pokemonData
	} else {
		fmt.Printf("%s escaped!\n", pokemon)
	}

	return nil
}
