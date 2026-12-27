package platform

import (
	"back-end/database"
	"context"
	"fmt"
	"log"
	"os/exec"

	"github.com/google/shlex"
)

type Custom struct{}

func (c Custom) Search(_ string) ([]SearchResult, error) {
	return []SearchResult{}, nil
}

func (c Custom) Launch(_ context.Context, game database.Game, _ LaunchOptions) error {
	args, err := shlex.Split(game.AppID)
	if err != nil {
		return fmt.Errorf("invalid custom command: %w", err)
	}
	if len(args) == 0 {
		return fmt.Errorf("empty custom command")
	}

	log.Printf("[launch-custom] starting title=%q command=%q args=%q", game.Title, args[0], args[1:])
	cmd := exec.Command(args[0], args[1:]...)
	if err := cmd.Start(); err != nil {
		log.Printf("[launch-custom] failed title=%q command=%q error=%v", game.Title, game.AppID, err)
		return fmt.Errorf("failed to launch custom game %q: %w", game.Title, err)
	}
	log.Printf("[launch-custom] started title=%q pid=%d", game.Title, cmd.Process.Pid)
	return nil
}
