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
	Next     *string
	Previous *string
}

type CliCommand struct {
	name        string
	description string
	callback    func(*Config) error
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
	config := Config{}
	config.Client = pokemon.NewClient(5 * time.Second)
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()
		input := scanner.Text()
		command, ok := cliCommands[input]
		if !ok {
			fmt.Println("Unknown command")
			continue
		}

		if err := command.callback(&config); err != nil {
			fmt.Println(err)
		}
	}
}
