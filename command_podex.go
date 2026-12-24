package main

import "fmt"

func commandPodex(cfg *config, args ...string) error {
	fmt.Println("Your Pokedex:")
	for _, val := range cfg.caughtPokemon {
		fmt.Printf("  %s\n", val.Name)
	}
	return nil
}
