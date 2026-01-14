package main

import (
	"errors"
	"fmt"
)

func commandPokedex(config *Config, args ...string) error {
	if len(config.Pokedex.Pokemon) == 0 {
		return errors.New("Your Pokedex is currently empty")
	}

	fmt.Println("Your Pokedex:")

	for name := range config.Pokedex.Pokemon {
		fmt.Println(" - " + name)
	}

	return nil
}
