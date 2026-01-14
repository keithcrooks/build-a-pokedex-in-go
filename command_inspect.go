package main

import (
	"errors"
	"fmt"

	"github.com/keithcrooks/build-a-pokedex-in-go/internal/pokemon"
)

func commandInspect(config *Config, args ...string) error {
	if len(args) < 1 {
		return errors.New("No name given to inspect")
	}

	name := args[0]
	pokemon, inPokedex := config.Pokedex.Pokemon[name]
	if !inPokedex {
		return errors.New("you have not caught that pokemon")
	}

	printPokemon(pokemon)

	return nil
}

func printPokemon(pokemon pokemon.Pokemon) {
	fmt.Printf("Name: %s\n", pokemon.Name)
	fmt.Printf("Height: %d\n", pokemon.Height)
	fmt.Printf("Weight: %d\n", pokemon.Weight)
	fmt.Println("Stats:")
	printStats(pokemon.Stats)
	fmt.Println("Types:")
	printTypes(pokemon.Types)
}

func printStats(stats []pokemon.Stats) {
	for _, s := range stats {
		fmt.Printf("  -%s: %d\n", s.Stat.Name, s.BaseStat)
	}
}

func printTypes(types []pokemon.Types) {
	for _, t := range types {
		fmt.Printf("  - %s\n", t.Type.Name)
	}
}
