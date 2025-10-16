package main

import (
	"errors"
	"fmt"
)

func callbackMap(cfg *config, args ...string) error {
	locationAreasResponse, err := cfg.pokeapiClient.ListLocationAreas(cfg.nextLocationAreaURL)
	if err != nil {
		return err
	}

	fmt.Println("Location areas:")
	for _, locationArea := range locationAreasResponse.Results {
		fmt.Printf(" - %s\n", locationArea.Name)
	}

	cfg.nextLocationAreaURL = locationAreasResponse.Next
	cfg.prevLocationAreaURL = locationAreasResponse.Previous
	return nil
}

func callbackMapBack(cfg *config, args ...string) error {
	if cfg.prevLocationAreaURL == nil {
		return errors.New("you're on the first page")
	}

	locationAreasResponse, err := cfg.pokeapiClient.ListLocationAreas(cfg.prevLocationAreaURL)
	if err != nil {
		return err
	}

	fmt.Println("Location areas:")
	for _, locationArea := range locationAreasResponse.Results {
		fmt.Printf(" - %s\n", locationArea.Name)
	}

	cfg.nextLocationAreaURL = locationAreasResponse.Next
	cfg.prevLocationAreaURL = locationAreasResponse.Previous
	return nil
}
