package avito

import (
	"context"
	"fmt"
	"net/url"

	"hatergotchi/internal/config"
)

type Client struct {
	itemURL string
}

func New(cfg config.AvitoConfig) (*Client, error) {
	parsed, err := url.ParseRequestURI(cfg.ItemURL)
	if err != nil || parsed.Host == "" || (parsed.Scheme != "http" && parsed.Scheme != "https") {
		return nil, fmt.Errorf("AVITO_ITEM_URL должен быть абсолютной HTTP(S)-ссылкой на объявление")
	}
	return &Client{itemURL: parsed.String()}, nil
}

func (c *Client) RandomProductURL() string {
	// TODO: тут могла быть интеграция с Авито: рандомная ссылка на товар.
	return c.itemURL
}

func SellSomething(ctx context.Context, listing any) error {
	// TODO: Здесь могла быть интеграция с Авито для выставления поделки питомца на продажу.
	return nil
}
