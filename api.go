package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

func fetchLocations(url string, c *Config) error {
	if url == " " {
		return fmt.Errorf("URL is empty")
	}

	data, exists := cache.Get(url)
	if exists {
		fmt.Println("Using cached data")

		err := json.Unmarshal(data, &c)
		if err != nil {
			return fmt.Errorf("ERROR TO DECODING CACHE: %w", err)
		}

		for _, location := range c.Results {
			fmt.Println(location.Name)
		}

		return nil
	}

	res, err := http.Get(url)
	if err != nil {
		return fmt.Errorf("ERROR TO FETCH DATA: %w", err)
	}
	defer res.Body.Close()

	decoder := json.NewDecoder(res.Body)
	err = decoder.Decode(&c)
	if err != nil {
		return fmt.Errorf("ERROR TO DECODING: %w", err)
	}

	jsonData, err := json.Marshal(c)
	if err != nil {
		return fmt.Errorf("ERROR TO MARSHAL: %w", err)
	}
	cache.Add(url, jsonData)

	for _, location := range c.Results {
		fmt.Println(location.Name)
	}

	return nil
}

func fetchLocationArea(areaName string) (*LocationArea, error) {
	var locationArea LocationArea

	url := "https://pokeapi.co/api/v2/location-area/" + areaName

	data, exists := cache.Get(areaName)
	if exists {
		err := json.Unmarshal(data, &locationArea)
		if err != nil {
			return nil, fmt.Errorf("ERROR TO DECODING CACHE: %w", err)
		}
		return &locationArea, nil
	}

	res, err := http.Get(url)
	if err != nil {
		return &LocationArea{}, fmt.Errorf("ERROR TO FETCH DATA: %w", err)
	}

	defer res.Body.Close()

	if res.StatusCode == 404 {
		return nil, fmt.Errorf("location area not found")
	}
	if res.StatusCode != 200 {
		return nil, fmt.Errorf("bad status code: %d", res.StatusCode)
	}

	decoder := json.NewDecoder(res.Body)
	err = decoder.Decode(&locationArea)
	if err != nil {
		return &LocationArea{}, fmt.Errorf("ERROR TO DECODING: %w", err)
	}

	jsonData, err := json.Marshal(locationArea)
	if err != nil {
		return &LocationArea{}, fmt.Errorf("ERROR TO MARSHAL: %w", err)
	}
	cache.Add(areaName, jsonData)

	return &locationArea, nil
}

func fetchPokemon(pokemonName string) (*Pokemon, error) {
	var pokemon Pokemon
	url := fmt.Sprintf("https://pokeapi.co/api/v2/pokemon/%s", pokemonName)

	pokemonData, exists := cache.Get(pokemonName)
	if exists {
		err := json.Unmarshal(pokemonData, &pokemon)
		if err != nil {
			return &Pokemon{}, fmt.Errorf("ERROR TO DECODING CACHE: %w", err)
		}

		return &pokemon, nil
	}

	res, err := http.Get(url)
	if err != nil {
		return &Pokemon{}, fmt.Errorf("ERROR: %w", err)
	}
	defer res.Body.Close()

	if res.StatusCode == 404 {
		return &Pokemon{}, fmt.Errorf("Pokemon not found")
	}
	if res.StatusCode != 200 {
		return &Pokemon{}, fmt.Errorf("BAD REQUEST")
	}

	decoder := json.NewDecoder(res.Body)
	err = decoder.Decode(&pokemon)
	if err != nil {
		return &Pokemon{}, fmt.Errorf("ERROR TO DECODING: %w", err)
	}

	jsonData, err := json.Marshal(pokemon)
	if err != nil {
		return &Pokemon{}, fmt.Errorf("ERROR TO MARSHAL: %w", err)
	}
	cache.Add(pokemonName, jsonData)

	return &pokemon, nil
}
