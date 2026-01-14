package main

import (
	"errors"
	"fmt"
)

func commandMap(config *Config, args ...string) error {
	return listLocations(config, config.Next)
}

func commandMapBack(config *Config, args ...string) error {
	if config.Previous == nil {
		return errors.New("You are on the first page")
	}

	return listLocations(config, config.Previous)
}

func listLocations(config *Config, url *string) error {
	locations, err := config.Client.GetLocations(url)
	if err != nil {
		return err
	}

	for _, location := range locations.Results {
		fmt.Println(location.Name)
	}

	config.Next = locations.Next
	config.Previous = locations.Previous

	return nil
}
