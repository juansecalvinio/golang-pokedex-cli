package main

import (
	"juansecalvinio/pokedex-cli/internal/pokeapi"
	"time"
)

type config struct {
	pokeapiClient       pokeapi.HttpClient
	nextLocationAreaURL *string
	prevLocationAreaURL *string
	caughtPokemons      map[string]pokeapi.Pokemon
}

func main() {
	cfg := config{
		pokeapiClient:  pokeapi.NewHttpClient(time.Hour),
		caughtPokemons: make(map[string]pokeapi.Pokemon),
	}
	startRepl(&cfg)
}
