package platform

import (
	"back-end/database"
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestGetCustom(t *testing.T) {
	if _, ok := Get("Custom", nil).(Custom); !ok {
		t.Fatalf("expected Get(\"Custom\") to return Custom platform")
	}
}

func TestCustomLaunch(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "dir with spaces")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatalf("mkdir failed: %v", err)
	}
	marker := filepath.Join(dir, "launched")
	err := (Custom{}).Launch(context.Background(), database.Game{
		Title:    "Test Game",
		Platform: "Custom",
		AppID:    `touch "` + marker + `"`,
	}, nil)
	if err != nil {
		t.Fatalf("Launch failed: %v", err)
	}

	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if _, err := os.Stat(marker); err == nil {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("expected command to create marker file %q", marker)
}

func TestCustomLaunchInvalidCommand(t *testing.T) {
	err := (Custom{}).Launch(context.Background(), database.Game{
		Title:    "Invalid",
		Platform: "Custom",
		AppID:    `"unterminated`,
	}, nil)
	if err == nil {
		t.Fatal("expected error for invalid command")
	}
}

func TestCustomLaunchEmptyCommand(t *testing.T) {
	err := (Custom{}).Launch(context.Background(), database.Game{
		Title:    "Empty",
		Platform: "Custom",
		AppID:    "   ",
	}, nil)
	if err == nil {
		t.Fatal("expected error for empty command")
	}
}
