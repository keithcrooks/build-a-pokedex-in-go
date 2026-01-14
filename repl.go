package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/keithcrooks/build-a-pokedex-in-go/internal/pokemon"
)

type Config struct {
	Client   pokemon.Client
	Pokedex  pokemon.Pokedex
	Next     *string
	Previous *string
}

type CliCommand struct {
	name        string
	description string
	callback    func(*Config, ...string) error
}

var cliCommands map[string]*CliCommand

func registerCommands() {
	cliCommands = map[string]*CliCommand{
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callback:    commandExit,
		},
		"help": {
			name:        "help",
			description: "Displays a help message",
			callback:    commandHelp,
		},
		"map": {
			name:        "map",
			description: "Displays the names of next 20 location areas in the Pokemon world",
			callback:    commandMap,
		},
		"mapb": {
			name:        "mapb",
			description: "Displays the names of the previous 20 location areas in the Pokemon world",
			callback:    commandMapBack,
		},
		"explore": {
			name:        "explore",
			description: "Displays a list of all Pokemon located at specified location",
			callback:    commandExplore,
		},
		"catch": {
			name:        "catch",
			description: "Attempts to catch a Pokemon",
			callback:    commandCatch,
		},
		"inspect": {
			name:        "inspect",
			description: "Displays information about a Pokemon if data exists in your Pokedex",
			callback:    commandInspect,
		},
		"pokedex": {
			name:        "pokedex",
			description: "Displays a list of all Pokemon in your Pokedex",
			callback:    commandPokedex,
		},
	}
}

func cleanInput(text string) []string {
	fields := strings.Fields(text)

	for i, field := range fields {
		fields[i] = strings.TrimSpace(strings.ToLower(field))
	}

	return fields
}

func startRepl() {
	registerCommands()
	config := Config{
		Client: pokemon.NewClient(5 * time.Second),
		Pokedex: pokemon.Pokedex{
			Pokemon: make(map[string]pokemon.Pokemon),
		},
	}

	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()
		input := cleanInput(scanner.Text())

		commandName := input[0]
		command, ok := cliCommands[commandName]
		if !ok {
			fmt.Println("Unknown command")
			continue
		}

		var args []string
		if len(input) > 1 {
			args = input[1:]
		}

		if err := command.callback(&config, args...); err != nil {
			fmt.Println(err)
		}
	}
}
