package main

import (
	"errors"
	"fmt"
	"math/rand"
)

func commandCatch(config *Config, args ...string) error {
	if len(args) < 1 {
		return errors.New("No name given to catch")
	}

	name := args[0]

	pokemon, err := config.Client.GetPokemon(name)
	if err != nil {
		return err
	}

	fmt.Printf("Throwing a Pokeball at %s...\n", name)

	chance := getChance(pokemon.BaseExperience)
	roll := rand.Intn(100)

	if roll < chance {
		fmt.Printf("%s was caught!\n", name)
		config.Pokedex.Pokemon[name] = pokemon
	} else {
		fmt.Printf("%s escaped!\n", name)
	}

	return nil
}

func getChance(baseExp int) int {
	switch {
	case baseExp < 100:
		return 80
	case baseExp < 200:
		return 60
	default:
		return 40
	}
}
