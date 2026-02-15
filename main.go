package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"os"
	"strings"
	"time"

	pokecache "github.com/pakasfand/BootDotDev-Pokedex/internal"
)

type cliCommand struct {
	Name        string
	Description string
	Callback    func(c *config) error
}

type config struct {
	Next          *string
	Previous      *string
	Param         *string
	Cache         *pokecache.Cache
	Rng           *rand.Rand
	CaughtPokemon map[string]Pokemon
}

type LocationAreaResponse struct {
	Next     *string        `json:"next"`
	Previous *string        `json:"previous"`
	Results  []LocationArea `json:"results"`
}

type LocationAreaDetailedResponse struct {
	Next              *string            `json:"next"`
	Previous          *string            `json:"previous"`
	PokemonEncounters []PokemonEncounter `json:"pokemon_encounters"`
}

type PokemonEncounter struct {
	Pokemon Pokemon `json:"pokemon"`
}

type Pokemon struct {
	Name           string `json:"name"`
	BaseExperience int    `json:"base_experience"`
}

type LocationArea struct {
	Name string `json:"name"`
}

var commands map[string]cliCommand

var locationAreaEndPoint = "https://pokeapi.co/api/v2/location-area"
var pokemonEndpoint = "https://pokeapi.co/api/v2/pokemon"

func cleanInput(text string) []string {
	return strings.Fields(strings.TrimSpace(strings.ToLower(text)))
}

func commandExit(c *config) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commandHelp(c *config) error {
	fmt.Println("Welcome to the Pokedex!")
	fmt.Println("Usage:")
	fmt.Println("")
	for _, cmd := range commands {
		fmt.Printf("%s: %s\n", cmd.Name, cmd.Description)
	}
	return nil
}

func commandMap(c *config) error {
	var endpoint *string
	if c.Next == nil {
		endpoint = &locationAreaEndPoint
	} else {
		endpoint = c.Next
	}

	data, exists := c.Cache.Get(*endpoint)
	if !exists {
		res, _ := http.Get(*endpoint)
		data, _ = io.ReadAll(res.Body)
	}
	var locationAreaResponse LocationAreaResponse
	json.Unmarshal(data, &locationAreaResponse)

	c.Next = locationAreaResponse.Next
	c.Previous = locationAreaResponse.Previous

	for _, locationArea := range locationAreaResponse.Results {
		fmt.Println(locationArea.Name)
	}
	return nil
}

func commandMapBack(c *config) error {
	if c.Previous == nil {
		fmt.Println("you're on the first page")
		return nil
	}

	endpoint := c.Previous
	data, exists := c.Cache.Get(*endpoint)
	if !exists {
		res, _ := http.Get(*endpoint)
		data, _ = io.ReadAll(res.Body)
	}
	var locationAreaResponse LocationAreaResponse
	json.Unmarshal(data, &locationAreaResponse)

	c.Next = locationAreaResponse.Next
	c.Previous = locationAreaResponse.Previous

	for _, locationArea := range locationAreaResponse.Results {
		fmt.Println(locationArea.Name)
	}
	return nil
}

func commandExplore(c *config) error {
	if c.Param == nil {
		fmt.Println("Must pass in a location area name!")
		return nil
	}

	endPoint := fmt.Sprintf("%s/%s", locationAreaEndPoint, *c.Param)
	data, exists := c.Cache.Get(endPoint)
	if !exists {
		res, _ := http.Get(endPoint)
		data, _ = io.ReadAll(res.Body)
	}
	var locationAreaDetailedResponse LocationAreaDetailedResponse
	json.Unmarshal(data, &locationAreaDetailedResponse)

	fmt.Printf("Exploring %s...\n", *c.Param)
	fmt.Println("Found Pokemon:")
	for _, pokemonEncounter := range locationAreaDetailedResponse.PokemonEncounters {
		fmt.Printf(" - %s\n", pokemonEncounter.Pokemon.Name)
	}

	return nil
}

func catchSuccess(exp int) bool {
	baseChance := 80
	factor := 0.05

	chance := float64(baseChance) - float64(exp)*factor

	// clamp between 5% and 95%
	if chance < 5 {
		chance = 5
	}
	if chance > 95 {
		chance = 95
	}

	return rand.Intn(100) < int(chance)
}

func commandCatch(c *config) error {
	if c.Param == nil {
		fmt.Println("Must pass in a pokemon name!")
		return nil
	}

	endPoint := fmt.Sprintf("%s/%s", pokemonEndpoint, *c.Param)
	data, exists := c.Cache.Get(endPoint)
	if !exists {
		res, _ := http.Get(endPoint)
		data, _ = io.ReadAll(res.Body)
	}
	var pokemon Pokemon
	json.Unmarshal(data, &pokemon)

	fmt.Printf("Throwing a Pokeball at %s...\n", pokemon.Name)
	if catchSuccess(pokemon.BaseExperience) {
		fmt.Printf("%s was caught!\n", pokemon.Name)
		c.CaughtPokemon[pokemon.Name] = pokemon
	} else {
		fmt.Printf("%s escaped!\n", pokemon.Name)
	}

	return nil
}

func commandInspect(c *config) error {
	if c.Param == nil {
		fmt.Println("Must pass in a pokemon name!")
		return nil
	}

	pokemon, exists := c.CaughtPokemon[*c.Param]
	if !exists {
		fmt.Printf("%s not caught!\n", *c.Param)
		return nil
	}

	fmt.Printf("Name: %s\n", pokemon.Name)
	fmt.Printf("Base Experience: %d\n", pokemon.BaseExperience)
	return nil
}

func commandPokedex(c *config) error {
	fmt.Println("Your Pokdex:")

	for _, pokemon := range c.CaughtPokemon {
		fmt.Printf(" - %s\n", pokemon.Name)
	}

	return nil
}

func main() {
	configData := config{
		Next:          nil,
		Previous:      nil,
		Cache:         pokecache.NewCache(5 * time.Second),
		Rng:           rand.New(rand.NewSource(time.Now().UnixNano())),
		CaughtPokemon: make(map[string]Pokemon),
	}

	commands = map[string]cliCommand{
		"exit": {
			Name:        "exit",
			Description: "Exit the Pokedex",
			Callback:    commandExit,
		},
		"help": {
			Name:        "help",
			Description: "Display a help message",
			Callback:    commandHelp,
		},
		"map": {
			Name:        "map",
			Description: "Display names of location areas in the Pokemon world",
			Callback:    commandMap,
		},
		"mapb": {
			Name:        "mapb",
			Description: "Display names of previous location areas in the Pokemon world",
			Callback:    commandMapBack,
		},
		"explore": {
			Name:        "explore",
			Description: "Explore a location area in the Pokemon world",
			Callback:    commandExplore,
		},
		"catch": {
			Name:        "catch",
			Description: "Catch em all!",
			Callback:    commandCatch,
		},
		"inspect": {
			Name:        "inspect",
			Description: "Inspect caught Pokemon",
			Callback:    commandInspect,
		},
		"pokedex": {
			Name:        "pokedex",
			Description: "List all caught pokemons",
			Callback:    commandPokedex,
		},
	}
	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("Pokedex > ")
		if scanner.Scan() {
			userInput := scanner.Text()
			userInput = strings.TrimSpace(strings.ToLower(userInput))

			userCommand := strings.Fields(userInput)[0]
			hasCmdParam := len(strings.Fields(userInput)) > 1
			if hasCmdParam {
				configData.Param = &strings.Fields(userInput)[1]
			}

			cmd, exists := commands[userCommand]
			if exists {
				cmd.Callback(&configData)
			} else {
				fmt.Println("Unknown command")
			}
		}
	}
}
