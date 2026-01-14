package main

import (
	"errors"
	"fmt"
)

func commandExplore(config *Config, args ...string) error {
	if len(args) < 1 {
		return errors.New("No location given to explore")
	}

	location := args[0]

	fmt.Printf("Exploring %s...\n", location)

	pokemon, err := config.Client.GetPokemonAtLocation(location)
	if err != nil {
		return err
	}

	fmt.Println("Found Pokemon:")

	for _, p := range pokemon {
		fmt.Println(" - " + p.Name)
	}

	return nil
}
