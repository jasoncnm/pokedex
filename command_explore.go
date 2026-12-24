package main

import (
	"errors"
	"fmt"
)

func commandExplore(cfg *config, args ...string) error {

	if len(args) != 1 {
		return errors.New("you must provide a location name")
	}

	location := args[0]
	fmt.Printf("Exploring: %s...\n", location)

	locationInfo, err := cfg.pokeApiClient.GetLocation(location)
	if err != nil {
		return err
	}

	fmt.Println("Found Pokemon:")
	for _, encounter := range locationInfo.PokemonEncounters {
		name := encounter.Pokemon.Name
		fmt.Printf(" - %s\n", name)
	}

	return nil
}
