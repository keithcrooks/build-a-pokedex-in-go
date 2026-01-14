package pokemon

import (
	"errors"
	"io"
	"net/http"
	"time"

	"github.com/keithcrooks/build-a-pokedex-in-go/internal/pokecache"
)

const BASE_URL = "https://pokeapi.co/api/v2"

type Client struct {
	httpClient http.Client
	cache      *pokecache.Cache
}

func (c *Client) Get(url string) ([]byte, error) {
	if data, exists := c.cache.Get(url); exists {
		return data, nil
	}

	res, err := c.httpClient.Get(url)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()

	if res.StatusCode != 200 {
		return nil, errors.New("That Pokemon does not exist!")
	}

	data, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, err
	}

	c.cache.Add(url, data)

	return data, nil
}

func NewClient(timeout time.Duration) Client {
	return Client{
		httpClient: http.Client{
			Timeout: timeout,
		},
		cache: pokecache.NewCache(5 * time.Second),
	}
}
