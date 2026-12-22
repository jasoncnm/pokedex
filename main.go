package main

func main() {
	cfg := config{
		commands: getCommands(),
		url:      "https://pokeapi.co/api/v2/location-area",
		nextURL:  "",
	}
	startRepl(&cfg)
}
