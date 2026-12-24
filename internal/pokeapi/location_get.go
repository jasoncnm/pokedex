package pokeapi

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

func (c *Client) GetLocation(location string) (Location, error) {
	url := baseURL + "/location-area/" + location

	dat, ok := c.pokeCache.Get(url)
	if !ok {
		req, err := http.NewRequest("GET", url, nil)
		if err != nil {
			return Location{}, err
		}

		resp, err := c.httpClient.Do(req)
		if err != nil {
			return Location{}, err
		}
		defer resp.Body.Close()
		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			return Location{}, fmt.Errorf("unexpected status: %s", resp.Status)
		}

		dat, err = io.ReadAll(resp.Body)
		if err != nil {
			return Location{}, err
		}
		c.pokeCache.Add(url, dat)
	}

	respLocation := Location{}
	err := json.Unmarshal(dat, &respLocation)
	if err != nil {
		return Location{}, err
	}
	return respLocation, nil
}
