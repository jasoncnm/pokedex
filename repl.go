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
	callBack    func(cfg *config) error
}

type config struct {
	commands      map[string]cliCommand
	pokeApiClient pokeapi.Client
	nextURL       *string
	prevURL       *string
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

		if command, ok := cfg.commands[input[0]]; ok {
			err := command.callBack(cfg)
			if err != nil {
				fmt.Printf("%s: %s\n", command.name, err)
			}
		} else {
			fmt.Println("Unknown command")
		}

	}

}
