package pokeapi

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

func (c *Client) GetPokemon(name string) (Pokemon, error) {
	url := baseURL + "/pokemon/" + name

	dat, ok := c.pokeCache.Get(url)
	if !ok {
		req, err := http.NewRequest("GET", url, nil)
		if err != nil {
			return Pokemon{}, err
		}

		resp, err := c.httpClient.Do(req)
		if err != nil {
			return Pokemon{}, err
		}
		defer resp.Body.Close()
		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			return Pokemon{}, fmt.Errorf("unexpected status: %s", resp.Status)
		}

		dat, err = io.ReadAll(resp.Body)
		if err != nil {
			return Pokemon{}, err
		}
		c.pokeCache.Add(url, dat)
	}

	pokemon := Pokemon{}
	err := json.Unmarshal(dat, &pokemon)
	if err != nil {
		return Pokemon{}, err
	}
	return pokemon, nil

}
