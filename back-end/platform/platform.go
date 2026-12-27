package platform

import (
	"back-end/database"
	"context"
)

type LaunchOptions map[string]string

type Platform interface {
	Search(query string) ([]SearchResult, error)
	Launch(ctx context.Context, game database.Game, opts LaunchOptions) error
}

type SearchResult struct {
	Game  string `json:"game"`
	AppID string `json:"appId"`
}

func Get(platformName string, db *database.DB) Platform {
	switch platformName {
	case "Steam":
		return Steam{db: db}
	case "Fightcade":
		return Fightcade{db: db}
	case "MAME":
		return Mame{db: db}
	case "Custom":
		return Custom{}
	}
	return nil
}
