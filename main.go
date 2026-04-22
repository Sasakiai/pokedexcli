package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("Pokedex > ")
		ok := scanner.Scan()
		if !ok {
			log.Fatalf("input read error")
		}

		input := cleanInput(scanner.Text())
		command := input[0]
		fmt.Println("Your command was:", command)
	}
}
