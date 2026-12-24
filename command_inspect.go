package main

import (
	"errors"
	"fmt"
)

func commandInspect(cfg *config, args ...string) error {
	if len(args) != 1 {
		return errors.New("you must provide a pokemon name")
	}

	name := args[0]
	if pokemon, ok := cfg.caughtPokemon[name]; ok {
		fmt.Printf("Name: %s\n", pokemon.Name)
		fmt.Printf("Height: %v\n", pokemon.Height)
		fmt.Printf("Weight: %v\n", pokemon.Weight)
		fmt.Println("Stats:")
		for _, stat := range pokemon.Stats {
			statName := stat.Stat.Name
			statLv := stat.BaseStat
			fmt.Printf("  -%s: %v\n", statName, statLv)
		}
		fmt.Println("Types")
		for _, typ := range pokemon.Types {
			fmt.Printf("  - %s\n", typ.Type.Name)
		}
		return nil
	}
	return errors.New("you have not caught that pokemon\n")
}
