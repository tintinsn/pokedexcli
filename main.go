package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/tintinsn/pokedexcli/internal/pokecache"
)

var cache *pokecache.Cache

var pokemons map[string]Pokemon

type CLICommand struct {
	Name        string
	Description string
	Callback    func(*Config) error
}

func cleanInput(text string) []string {
	return strings.Fields(strings.ToLower(strings.TrimSpace(text)))
}

func main() {
	cache = pokecache.NewCache(1 * time.Minute)
	scanner := bufio.NewScanner(os.Stdin)

	pokemons = make(map[string]Pokemon)

	cfg := &Config{
		Next: "https://pokeapi.co/api/v2/location-area",
	}

	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()
		input := scanner.Text()
		inputWord := cleanInput(input)

		if len(inputWord) < 1 {
			continue
		}

		cfg.Args = []string{}

		if len(inputWord) > 1 {
			cfg.Args = inputWord[1:]
		}

		command, exists := getCommands()[inputWord[0]]
		if exists {
			err := command.Callback(cfg)
			if err != nil {
				fmt.Printf("Error: %v\n", err)
			}
		} else {
			fmt.Println("Unknown command")
		}
	}

}
