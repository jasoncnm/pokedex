package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/jasoncnm/go-pokedex-api/internal/pokeapi"
)

type cliCommand struct {
	name        string
	description string
	callBack    func(*config, ...string) error
}

type config struct {
	commands      map[string]cliCommand
	pokeApiClient pokeapi.Client
	nextURL       *string
	prevURL       *string
	caughtPokemon map[string]pokeapi.Pokemon
}

func cleanInput(text string) []string {

	result := strings.Fields(strings.ToLower(text))
	return result
}

func getCommands() map[string]cliCommand {
	return map[string]cliCommand{
		"help": {
			name:        "help",
			description: "Display a help message",
			callBack:    commandHelp,
		},
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callBack:    commandExit,
		},
		"map": {
			name:        "map",
			description: "Displaying the name of next 20 location areas",
			callBack:    commandMap,
		},
		"mapb": {
			name:        "mapb",
			description: "Displaying the name of previous 20 location areas",
			callBack:    commandMapB,
		},
		"explore": {
			name:        "explore <location name>",
			description: "Display the names of all Pokémon found in the area",
			callBack:    commandExplore,
		},
		"catch": {
			name:        "catch <pokemon name>",
			description: "Attempt to catch a Pokemon",
			callBack:    commandCatch,
		},
		"inspect": {
			name:        "inspect <pokemon name>",
			description: "Inspect a caught pokemon",
			callBack:    commandInspect,
		},
		"pokedex": {
			name:        "pokedex",
			description: "List all pokemon caughted",
			callBack:    commandPodex,
		},
	}
}

func startRepl(cfg *config) {
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("Pokedex > ")

		scanner.Scan()
		input := cleanInput(scanner.Text())
		if len(input) == 0 {
			continue
		}

		args := []string{}
		if len(input) > 1 {
			args = input[1:]
		}

		if command, ok := cfg.commands[input[0]]; ok {
			err := command.callBack(cfg, args...)
			if err != nil {
				fmt.Printf("%s\n", err)
			}
		} else {
			fmt.Println("Unknown command")
		}

	}

}
