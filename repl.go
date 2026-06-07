package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"math/rand"
	"net/http"
	"net/http/httputil"
	"os"
	"strings"
	"time"

	"github.com/alexanderlazar/pokedexcli/internal/pokecache"
)

var currentAreas = "https://pokeapi.co/api/v2/location-area/"
var previousAreas string
var Pokedex = make(map[string]Pokemon)

var cache = pokecache.NewCache(5 * time.Second)

type cliCommand struct {
	name        string
	description string
	callback    func(string) error
}

func cleanInput(text string) []string {
	return strings.Fields(strings.ToLower(text))
}

func commandExit(param string) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commandMap(param string) error {
	_, ok := cache.DataCache[currentAreas]
	if !ok {
		resp, err := http.Get(currentAreas)
		if err != nil {
			return err
		}
		dump, err := httputil.DumpResponse(resp, true)
		cache.Add(currentAreas, dump)
	}
	resp, err := http.ReadResponse(
		bufio.NewReader(bytes.NewReader(cache.DataCache[currentAreas].Val)), nil)
	if err != nil {
		return err
	}
	decoder := json.NewDecoder(resp.Body)
	var apidesc PokeApiResponseLocAr
	err = decoder.Decode(&apidesc)
	if err != nil {
		return err
	}

	areas := apidesc.Results
	currentAreas = apidesc.Next
	previousAreas = apidesc.Previous
	for _, area := range areas {
		println(area.Name)
	}
	return nil
}

func commandMapb(param string) error {
	if previousAreas == "" {
		return fmt.Errorf("you're on the first page")
	}
	_, ok := cache.DataCache[previousAreas]
	if !ok {
		resp, err := http.Get(previousAreas)
		if err != nil {
			return err
		}
		dump, err := httputil.DumpResponse(resp, true)
		cache.Add(previousAreas, dump)
	}
	resp, err := http.ReadResponse(
		bufio.NewReader(bytes.NewReader(cache.DataCache[previousAreas].Val)), nil)
	if err != nil {
		return err
	}
	decoder := json.NewDecoder(resp.Body)
	var apidesc PokeApiResponseLocAr
	err = decoder.Decode(&apidesc)
	if err != nil {
		return err
	}
	areas := apidesc.Results
	currentAreas = apidesc.Next
	previousAreas = apidesc.Previous
	for _, area := range areas {
		println(area.Name)
	}
	return nil
}

func commandExplore(name string) error {
	areaURL := "https://pokeapi.co/api/v2/location-area/" + name
	_, ok := cache.DataCache[areaURL]
	if !ok {
		resp, err := http.Get(areaURL)
		if err != nil {
			return err
		}
		dump, err := httputil.DumpResponse(resp, true)
		cache.Add(areaURL, dump)
	}
	resp, err := http.ReadResponse(
		bufio.NewReader(bytes.NewReader(cache.DataCache[areaURL].Val)), nil)
	if err != nil {
		return err
	}
	decoder := json.NewDecoder(resp.Body)
	var apidesc PokeApiResponseArea
	err = decoder.Decode(&apidesc)
	if err != nil {
		return err
	}
	fmt.Printf("Exploring %v...\n", name)
	fmt.Println("Found Pokemon:")
	for _, enc := range apidesc.Encounters {
		fmt.Printf("- %v\n", enc.Pkmon.Name)
	}

	return nil
}

func commandCatch(name string) error {
	pkmnURL := "https://pokeapi.co/api/v2/pokemon/" + name
	_, ok := cache.DataCache[pkmnURL]
	if !ok {
		resp, err := http.Get(pkmnURL)
		if err != nil {
			return err
		}
		dump, err := httputil.DumpResponse(resp, true)
		cache.Add(pkmnURL, dump)
	}
	resp, err := http.ReadResponse(
		bufio.NewReader(bytes.NewReader(cache.DataCache[pkmnURL].Val)), nil)
	if err != nil {
		return err
	}
	decoder := json.NewDecoder(resp.Body)
	var poke Pokemon
	err = decoder.Decode(&poke)
	if err != nil {
		return err
	}
	fmt.Printf("Throwing a Pokeball at %v...\n", poke.Name)
	coin := rand.ExpFloat64() / float64(poke.BaseExp)
	if coin >= 1.0/float64(poke.BaseExp) {
		return fmt.Errorf("%v escaped!", poke.Name)
	}
	Pokedex[name] = poke
	return fmt.Errorf("%v was caught!\nYou may now inspect it with the inspect command.", poke.Name)
}

func commandInspect(name string) error {
	poke, ok := Pokedex[name]
	if !ok {
		return fmt.Errorf("%v is not in your pokedex!", name)
	}
	fmt.Printf("Name: %v\n", poke.Name)
	fmt.Printf("Height: %v\n", poke.Height)
	fmt.Printf("Weight: %v\n", poke.Weight)
	fmt.Printf("Stats:\n")
	for _, st := range poke.Stats {
		fmt.Printf("	-%v: %v\n", st.St, st.BaseStat)
	}
	fmt.Printf("Types:\n")
	for _, tp := range poke.Types {
		fmt.Printf("	-%v\n", tp.Tp.Name)
	}
	return nil
}

func commandPokedex(param string) error {
	if len(Pokedex) == 0 {
		return fmt.Errorf("You haven't caught any pokemon!")
	}
	fmt.Println("Your Pokedex:")
	for _, poke := range Pokedex {
		fmt.Printf(" - %v\n", poke.Name)
	}
	return nil
}

// Define the allowed commands
var validCommands map[string]cliCommand

func init() {
	validCommands = map[string]cliCommand{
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
			description: "Displays the names of 20 location areas",
			callback:    commandMap,
		},
		"mapb": {
			name:        "mapb",
			description: "Displays the names of the 20 previous location areas",
			callback:    commandMapb,
		},
		"explore": {
			name:        "explore <area>",
			description: "Lists the pokemon in the named area",
			callback:    commandExplore,
		},
		"catch": {
			name:        "catch <pokemon>",
			description: "Attempts to catch the named pokemon and add it to the pokedex",
			callback:    commandCatch,
		},
		"inspect": {
			name:        "inspect <pokemon>",
			description: "Displays the data of a caught pokemon",
			callback:    commandInspect,
		},
		"pokedex": {
			name:        "pokedex",
			description: "Displays the pokemon in the pokedex",
			callback:    commandPokedex,
		},
	}
}

func commandHelp(param string) error {
	fmt.Printf("Welcome to the Pokedex!\nUsage:\n\n")
	for fun, desc := range validCommands {
		fmt.Printf("%v: %v\n", fun, desc.description)
	}
	return nil
}

func replMain() {

	// the REPL logic
	scanner := bufio.NewScanner(os.Stdin)
	if scanner.Err() != nil {
		fmt.Printf("Error: %v", scanner.Err())
		return
	}
	for {
		fmt.Printf("Pokedex > ")
		scanner.Scan()
		userInput := scanner.Text()
		userInputCleaned := cleanInput(userInput)
		if len(userInputCleaned) == 0 {
			continue
		}
		command := userInputCleaned[0]
		var param string
		if len(userInputCleaned) > 1 {
			param = userInputCleaned[1]
		}
		fun, ok := validCommands[command]
		if !ok {
			fmt.Println("Unknown command")
			continue
		}
		err := fun.callback(param)
		if err != nil {
			fmt.Println(err)
		}

	}
}
