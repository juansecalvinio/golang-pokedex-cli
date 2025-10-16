package pokeapi

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

func (c *HttpClient) ListLocationAreas(pageURL *string) (LocationAreasResponse, error) {
	endpoint := "/location-area/?offset=0&limit=20"
	url := baseURL + endpoint
	if pageURL != nil {
		url = *pageURL
	}

	// Check cache first
	dataCache, ok := c.cache.Get(url)
	if ok {
		// Cache hit
		fmt.Println("Cache hit!")
		locationAreasResponse := LocationAreasResponse{}
		err := json.Unmarshal(dataCache, &locationAreasResponse)
		if err != nil {
			return LocationAreasResponse{}, err
		}
		return locationAreasResponse, nil
	}
	fmt.Println("Cache miss!")

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return LocationAreasResponse{}, err
	}

	res, err := c.httpClient.Do(req)
	if err != nil {
		return LocationAreasResponse{}, nil
	}
	defer res.Body.Close()

	if res.StatusCode > 399 {
		return LocationAreasResponse{}, fmt.Errorf("bad status code: %v", res.StatusCode)
	}

	data, err := io.ReadAll(res.Body)
	if err != nil {
		return LocationAreasResponse{}, err
	}

	if len(data) == 0 {
		return LocationAreasResponse{}, fmt.Errorf("empty response from API")
	}

	locationAreasResponse := LocationAreasResponse{}
	err = json.Unmarshal(data, &locationAreasResponse)
	if err != nil {
		return LocationAreasResponse{}, err
	}

	c.cache.Add(url, data)

	return locationAreasResponse, nil
}

func (c *HttpClient) GetLocationArea(locationAreaName string) (LocationArea, error) {
	endpoint := "/location-area/" + locationAreaName
	url := baseURL + endpoint

	// Check cache first
	dataCache, ok := c.cache.Get(url)
	if ok {
		// Cache hit
		fmt.Println("Cache hit!")
		locationArea := LocationArea{}
		err := json.Unmarshal(dataCache, &locationArea)
		if err != nil {
			return LocationArea{}, err
		}
		return locationArea, nil
	}
	fmt.Println("Cache miss!")

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return LocationArea{}, err
	}

	res, err := c.httpClient.Do(req)
	if err != nil {
		return LocationArea{}, nil
	}
	defer res.Body.Close()

	if res.StatusCode > 399 {
		return LocationArea{}, fmt.Errorf("bad status code: %v", res.StatusCode)
	}

	data, err := io.ReadAll(res.Body)
	if err != nil {
		return LocationArea{}, err
	}

	if len(data) == 0 {
		return LocationArea{}, fmt.Errorf("empty response from API")
	}

	locationArea := LocationArea{}
	err = json.Unmarshal(data, &locationArea)
	if err != nil {
		return LocationArea{}, err
	}

	c.cache.Add(url, data)

	return locationArea, nil
}
