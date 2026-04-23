package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/Sasakiai/pokedexcli/pokeapi"
)

func startRepl() {
	scanner := bufio.NewScanner(os.Stdin)
	config := &pokeapi.Config{
		Next:     nil,
		Previous: nil,
	}

	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()

		input := cleanInput(scanner.Text())
		if len(input) == 0 {
			continue
		}

		command := input[0]

		if cmd, ok := getCommands()[command]; ok {
			cmd.callback(config)
		} else {
			fmt.Println("Unknown command")
		}
	}
}

func cleanInput(text string) []string {
	output := strings.ToLower(text)
	words := strings.Fields(output)

	return words
}

type cliCommand struct {
	name        string
	description string
	callback    func(cfg *pokeapi.Config) error
}

func getCommands() map[string]cliCommand {
	return map[string]cliCommand{
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callback:    commandExit,
		},
		"help": {
			name:        "help",
			description: "Displays helpful information of Pokedex",
			callback:    commandHelp,
		},
		"map": {
			name:        "map",
			description: "Displays batch of location areas",
			callback:    commandMap,
		},
		"mapb": {
			name:        "mapb",
			description: "Displays previous batch of location areas",
			callback:    commandMapBack,
		},
	}
}
