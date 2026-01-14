package pokemon

import (
	"io"
	"net/http"
	"time"
)

const BASE_URL = "https://pokeapi.co/api/v2"

type Client struct {
	httpClient http.Client
}

func (c Client) Get(url string) ([]byte, error) {
	res, err := c.httpClient.Get(url)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()

	data, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, err
	}

	return data, nil
}

func NewClient(timeout time.Duration) Client {
	return Client{
		httpClient: http.Client{
			Timeout: timeout,
		},
	}
}
