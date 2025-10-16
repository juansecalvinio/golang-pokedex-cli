package pokeapi

import (
	"juansecalvinio/pokedex-cli/internal/pokecache"
	"net/http"
	"time"
)

const baseURL = "https://pokeapi.co/api/v2"

type HttpClient struct {
	cache      pokecache.PokeCache
	httpClient http.Client
}

func NewHttpClient(cacheInterval time.Duration) HttpClient {
	return HttpClient{
		cache: pokecache.NewCache(cacheInterval),
		httpClient: http.Client{
			Timeout: time.Minute,
		},
	}
}
