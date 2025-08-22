package main
import ( 
	"strings"
	"fmt"
	"os"
	"bufio"
	"encoding/json"
	"io"
	"net/http"
	"github.com/dribze/pokedexcli/internal/pokecache"
	"errors"
	"math/rand"
	
)
type cliCommand struct {
	name string
	description string
	callback func(*config, ...string) error
}
type config struct{
	cache	pokecache.Cache
	CurrentUrl string
	NextUrl *string
	PreviousUrl *string
	caughtPokemon	map[string]PokemonCatch
}

type LocationAreaResult struct {
Name string `json:"name"`
Url string `json:"url"`
}
type LocationAreaResponse struct {
Results []LocationAreaResult `json:"results"`
Next *string `json:"next"`
Previous *string `json:"previous"`
}
type LocationDetailResponse struct {
	PokemonEncounters []PokemonEncounter `json:"pokemon_encounters"`
}
type PokemonEncounter struct {
	Pokemon Pokemon `json:"pokemon"`
}
type Pokemon struct{
	Name string `json:"name"`
}
type PokemonCatch struct {
	Name			string `json:"name"`
	BaseExperience int `json:"base_experience"`
	Weight		int `json:"weight`
	Height		int `json:"height"`
	Stats []struct {
		BaseStat int `json:"base_stat"`
		Effort   int `json:"effort"`
		Stat     struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"stat"`
	} `json:"stats"`
	Types []struct {
		Slot int `json:"slot"`
		Type struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"type"`
	} `json:"types"`


}
var commands map[string]cliCommand

func init() {
    commands = map[string]cliCommand{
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
			name:		"map",
			description: "Displays next page of pokemon locations",
			callback:	commandMapf,
		},
		"mapb": {
			name:		"mapb",
			description: "Displays previous page of pokemon locations",
			callback:	commandMapb,
		},
		"explore": {
			name:	"explore",
			description:	"takes location as arguement, returns pokemon in area",
			callback: commandExplore,
		},
		"catch": {
			name: "catch",
			description: 	"lets users attept to capture pokemon",
			callback:	commandCatch,

		},
		"inspect": {
			name: "inspect",
			description:	"lets you look at your caught pokemon",
			callback:	commandInspect,
		},
		"pokedex": {
			name: "pokedex",
			description: "prints list of all caught pokemon",
			callback:	commandPokedex,
		},
    }
}
func StartRepl(cfg *config) {
    reader := bufio.NewScanner(os.Stdin)
    for {
        fmt.Print("Pokedex >")
        reader.Scan()

        words := cleanInput(reader.Text())
        if len(words) == 0 {
            continue
        }
        commandName := words[0]
		args := []string{}
		if len(words) > 1 {
			args = words[1:]
		}
        command, exists := commands[commandName]
        if exists {
            err := command.callback(cfg, args...) // Pass the config pointer here!
            if err != nil {
                fmt.Println(err)
            }
            continue
        } else {
            fmt.Println("Unknown command")
            continue
        }
    }
}

func commandExit(cfg *config, args ...string) error{
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}
func commandHelp(cfg *config, args ...string) error{
fmt.Println("Welcome to the Pokedex!")
fmt.Println("Usage:")
fmt.Println()
for _, cmd := range commands{
	fmt.Printf("%s: %s \n", cmd.name, cmd.description)
}
fmt.Println()
return nil
}
func commandMapf(cfg *config, args ...string) error {
	if cfg.NextUrl == nil{
		fmt.Println("You are on the final URL!")
		return nil
	}
	cachedData, found := cfg.cache.Get(*cfg.NextUrl)
	var body []byte
	if found {
		fmt.Println("using cached data!")
		body = cachedData
	} else {
	resp, err := http.Get(*cfg.NextUrl)
	if err != nil{
		return err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil{
		return err
	}

	cfg.cache.Add(*cfg.NextUrl, body)
}
	var apiResp LocationAreaResponse
	if err := json.Unmarshal(body, &apiResp); err != nil{
		return err
	}
	for _, area := range apiResp.Results{
		fmt.Println(area.Name)
	}
	cfg.CurrentUrl = *cfg.NextUrl
	cfg.NextUrl = apiResp.Next
	cfg.PreviousUrl = apiResp.Previous
	return nil

}
func commandMapb(cfg *config, args ...string) error {
	if cfg.PreviousUrl == nil{
		fmt.Println("You are on the first URL!")
		return nil
	}
	cachedData, found := cfg.cache.Get(*cfg.PreviousUrl)
    
    var body []byte
    
    if found {
        
        fmt.Println("Using cached data!") 
        body = cachedData
    } else {

	resp, err := http.Get(*cfg.PreviousUrl)
	if err != nil{
		return err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil{
		return err
	}
	cfg.cache.Add(*cfg.PreviousUrl, body)
}
	var apiResp LocationAreaResponse
	if err := json.Unmarshal(body, &apiResp); err != nil{
		return err
	}
	for _, area :=  range apiResp.Results{
		fmt.Println(area.Name)
	}
	cfg.CurrentUrl = *cfg.PreviousUrl
	cfg.NextUrl = apiResp.Next
	cfg.PreviousUrl = apiResp.Previous
	return nil

}
func commandExplore(cfg *config, args ...string) error {
	
	if len(args) != 1{
		return errors.New("location name must be provided")
	}
	name :=args[0]
	
	cachedData, found := cfg.cache.Get("https://pokeapi.co/api/v2/location-area/" + name)
    
    var body []byte
    
    if found {
        
        fmt.Println("Using cached data!") 
        body = cachedData

	}else {
	resp, err := http.Get("https://pokeapi.co/api/v2/location-area/" + name)
	if err != nil{
		return err
	}
	defer resp.Body.Close()
	body, err = io.ReadAll(resp.Body)
	if err != nil{
		return err
	}
	cfg.cache.Add("https://pokeapi.co/api/v2/location-area/" + name, body)
	
}
	
	var apiResp LocationDetailResponse
	if err := json.Unmarshal(body, &apiResp); err != nil{
		return err
	}
	 	
	for _, encounter := range apiResp.PokemonEncounters {
    fmt.Printf(" - %s\n", encounter.Pokemon.Name)
}

return nil
	}

func commandCatch (cfg *config, args ...string) error {
	if len(args) != 1{
		return errors.New("Pokemon name must be provided")
	}
	name := args[0]
	cachedData, found := cfg.cache.Get("https://pokeapi.co/api/v2/pokemon/" + name )
    
    var body []byte
    
    if found {
        
        fmt.Println("Using cached data!") 
        body = cachedData

	}else {
	resp, err := http.Get("https://pokeapi.co/api/v2/pokemon/" + name)
	if err != nil{
		return err
	}
	defer resp.Body.Close()
	body, err = io.ReadAll(resp.Body)
	if err != nil{
		return err
	}
	cfg.cache.Add("https://pokeapi.co/api/v2/pokemon/" + name, body)
}
	var pokemon PokemonCatch
	if err := json.Unmarshal(body, &pokemon); err != nil{
		return err
	}
	randomNumber := rand.Intn(401)
	fmt.Printf("Throwing a Pokeball at %s...", pokemon.Name)
	if randomNumber > pokemon.BaseExperience{
		fmt.Printf("%s was caught!\n", pokemon.Name)
		cfg.caughtPokemon[pokemon.Name] = pokemon
	}else{
		fmt.Printf("%s escaped!\n", pokemon.Name)
	}
	return nil
}

func commandInspect(cfg *config, args ...string) error {
if len(args) != 1 {
		return errors.New("you must provide a pokemon name")
	}

	name := args[0]
	pokemon, ok := cfg.caughtPokemon[name]
	if !ok {
		return errors.New("you have not caught that pokemon")
	}

	fmt.Println("Name:", pokemon.Name)
	fmt.Println("Height:", pokemon.Height)
	fmt.Println("Weight:", pokemon.Weight)
	fmt.Println("Stats:")
	for _, stat := range pokemon.Stats {
		fmt.Printf("  -%s: %v\n", stat.Stat.Name, stat.BaseStat)
	}
	fmt.Println("Types:")
	for _, typeInfo := range pokemon.Types {
		fmt.Println("  -", typeInfo.Type.Name)
	}
	return nil
}

func commandPokedex(cfg *config, args ...string) error {
	fmt.Println("Your Pokedex:")
	for _, pokemon := range cfg.caughtPokemon{
		fmt.Println("-" + pokemon.Name)
	}
	return nil
}






func cleanInput(text string) []string {

words  := strings.Fields(strings.ToLower(text))
return words
}

