package main

import "fmt"

func commandMap(cfg *config, args ...string) error {

	respLocations, err := cfg.pokeApiClient.ListLocations(cfg.nextURL)
	if err != nil {
		return err
	}
	for _, location := range respLocations.Results {
		fmt.Println(location.Name)
	}

	cfg.prevURL = &respLocations.Previous
	cfg.nextURL = &respLocations.Next

	return nil
}

func commandMapB(cfg *config, args ...string) error {

	if cfg.prevURL == nil || *cfg.prevURL == "" {
		return fmt.Errorf("you're on the first page")
	}

	respLocations, err := cfg.pokeApiClient.ListLocations(cfg.prevURL)
	if err != nil {
		return err
	}

	for _, location := range respLocations.Results {
		println(location.Name)
	}

	cfg.prevURL = &respLocations.Previous
	cfg.nextURL = &respLocations.Next

	return nil
}
