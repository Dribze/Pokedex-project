package main

import( 
    "time"
    "github.com/dribze/pokedexcli/internal/pokecache"
)

func main() {
    cache := pokecache.NewCache(5 * time.Minute)
    cfg := &config{
        cache: cache,
        NextUrl: ptr("https://pokeapi.co/api/v2/location-area"),
        caughtPokemon: make(map[string]PokemonCatch),
    }
    StartRepl(cfg)
}

// Helper function to get a pointer to a string
func ptr(s string) *string {
    return &s
}