package main

import (
	"fmt"
	"math/rand/v2"
	"os"
)

func getCommands() map[string]CLICommand {
	return map[string]CLICommand{
		"exit": {
			Name:        "exit",
			Description: "Exit the Pokedex",
			Callback:    commandExit,
		},
		"help": {
			Name:        "help",
			Description: "Displays a help message",
			Callback:    commandHelp,
		},
		"map": {
			Name:        "map",
			Description: "Displays the names of 20 location areas in the Pokemon",
			Callback:    commandMap,
		},
		"mapb": {
			Name:        "mapb",
			Description: "Displays the previous 20 locations",
			Callback:    commandMapb,
		},
		"explore": {
			Name:        "explore",
			Description: "Explore a location area to see Pokemon",
			Callback:    commandExplore,
		},
		"catch": {
			Name:        "catch",
			Description: "attempts to catch a Pokémon by name and add it to your Pokédex",
			Callback:    commandCatch,
		},
		"inspect": {
			Name:        "inspect",
			Description: "Displays information about a Pokémon that has been caught.",
			Callback:    commandInspect,
		},
		"pokedex": {
			Name:        "pokedex",
			Description: "Explore ist of all the names of the Pokemon that has caught.",
			Callback:    commandPokedex,
		},
	}
}

func commandExit(c *Config) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commandHelp(c *Config) error {
	fmt.Println("Welcome to the Pokedex!")
	for _, cmd := range getCommands() {
		fmt.Printf("%s: %s\n", cmd.Name, cmd.Description)
	}
	return nil
}

func commandMap(c *Config) error {
	return fetchLocations(c.Next, c)
}

func commandMapb(c *Config) error {

	if c.Previous == "" {
		fmt.Println("you're on the first page")
		return nil
	}

	return fetchLocations(c.Previous, c)
}

func commandExplore(c *Config) error {
	if len(c.Args) == 0 {
		return fmt.Errorf("please provide a location area name")
	}

	areaName := c.Args[0]

	locationArea, err := fetchLocationArea(areaName)
	if err != nil {
		return err
	}

	fmt.Printf("Exploring %s...\n", areaName)
	fmt.Println("Found Pokemon: ")
	for _, encounter := range locationArea.PokemonEncounters {
		fmt.Printf("- %s\n", encounter.Pokemon.Name)
	}
	return nil
}

func commandCatch(c *Config) error {

	if len(c.Args) == 0 {
		return fmt.Errorf("please provide a location area name")
	}

	pokemonName := c.Args[0]
	fmt.Printf("Throwing a Pokeball at %s...\n", pokemonName)

	pokemonData, err := fetchPokemon(pokemonName)
	if err != nil {
		return err
	}

	randNum := rand.IntN(101)

	chance := int(100 / (float64(pokemonData.BaseExperience) / 50))

	if randNum <= chance {
		fmt.Printf("%s was caught!\n", pokemonName)

		pokemons[pokemonName] = Pokemon{
			Name:   pokemonData.Name,
			Height: pokemonData.Height,
			Weight: pokemonData.Weight,
			Stats:  pokemonData.Stats,
			Types:  pokemonData.Types,
		}
	} else {
		fmt.Printf("%s escaped!\n", pokemonName)

	}
	return nil
}

func commandInspect(c *Config) error {

	if len(c.Args) == 0 {
		return fmt.Errorf("please provide a pokemon name")
	}
	pokemonName := c.Args[0]
	val, exists := pokemons[pokemonName]
	if !exists {
		fmt.Println("you have not caught that pokemon")
		return nil
	}

	fmt.Printf("Name: %s\n", val.Name)
	fmt.Printf("Height: %d\n", val.Height)
	fmt.Printf("Weight: %d\n", val.Weight)

	fmt.Println("Stats:")
	for _, stat := range val.Stats {
		fmt.Printf("- %s: %d\n", stat.Stat.Name, stat.BaseStat)
	}

	fmt.Println("Types:")
	for _, t := range val.Types {
		fmt.Printf("- %s\n", t.Type.Name)
	}

	return nil
}

func commandPokedex(c *Config) error {
	if len(pokemons) == 0 {
		fmt.Println("you have not caught that pokemon")
		return nil
	}
	fmt.Println("Your Pokedex:")

	for _, pokemon := range pokemons {
		fmt.Printf("- %s\n", pokemon.Name)
	}

	return nil
}
