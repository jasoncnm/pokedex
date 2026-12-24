package main

import (
	"time"

	"github.com/jasoncnm/go-pokedex-api/internal/pokeapi"
)

func main() {
	cfg := config{
		commands:      getCommands(),
		pokeApiClient: pokeapi.NewClient(time.Second*10, time.Minute*5),
		caughtPokemon: map[string]pokeapi.Pokemon{},
	}
	startRepl(&cfg)
}
