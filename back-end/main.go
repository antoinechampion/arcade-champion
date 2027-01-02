package main

import (
	"back-end/database"
	"back-end/handlers"
	"back-end/input"
	"io"
	"log"
	"net/http"
	"os"
	"strconv"
	"syscall"
	"time"

	"github.com/gorilla/mux"
)

func cors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == "OPTIONS" {
			return
		}
		next.ServeHTTP(w, r)
	})
}

func restartKiosk() {
	pid, err := strconv.Atoi(os.Getenv("ARCADE_KIOSK_SUPERVISOR_PID"))
	if err != nil || pid <= 1 {
		log.Print("[reset] no kiosk supervisor configured")
		return
	}
	if err := syscall.Kill(pid, syscall.SIGUSR1); err != nil {
		log.Printf("[reset] could not request kiosk restart: %v", err)
		return
	}
	log.Print("[reset] Start+Select held, requested kiosk restart")
}

func main() {
	logPath, err := database.LogPath()
	if err != nil {
		log.Fatal(err)
	}
	logFile, err := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0644)
	if err != nil {
		log.Fatal(err)
	}
	defer logFile.Close()
	log.SetOutput(io.MultiWriter(os.Stderr, logFile))
	log.Printf("[startup] logging to %s", logPath)
	log.Printf(
		"[startup] session DISPLAY=%q WAYLAND_DISPLAY=%q XAUTHORITY=%q XDG_RUNTIME_DIR=%q DBUS_SESSION_BUS_ADDRESS configured=%t",
		os.Getenv("DISPLAY"),
		os.Getenv("WAYLAND_DISPLAY"),
		os.Getenv("XAUTHORITY"),
		os.Getenv("XDG_RUNTIME_DIR"),
		os.Getenv("DBUS_SESSION_BUS_ADDRESS") != "",
	)

	db, err := database.Open()
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	imagesDir, err := database.ImagesDir()
	if err != nil {
		log.Fatal(err)
	}

	input.WatchStartSelectHold(5*time.Second, restartKiosk)

	r := mux.NewRouter()
	r.HandleFunc("/api/games/recent", handlers.RecentlyPlayedHandler(db)).
		Methods("GET")
	r.HandleFunc("/api/games", handlers.ListGamesHandler(db)).
		Methods("GET")
	r.HandleFunc("/api/games", handlers.CreateGameHandler(db)).
		Methods("POST")
	r.HandleFunc("/api/games/{id}", handlers.GetGameHandler(db)).
		Methods("GET")
	r.HandleFunc("/api/games/{id}", handlers.UpdateGameHandler(db)).
		Methods("PUT")
	r.HandleFunc("/api/games/{id}", handlers.DeleteGameHandler(db)).
		Methods("DELETE")
	r.HandleFunc("/api/search", handlers.SearchQueryHandler(db)).
		Methods("GET")
	r.HandleFunc("/api/settings", handlers.SettingsHandler(db)).
		Methods("GET", "PUT")
	r.HandleFunc("/api/launch", handlers.LaunchGameHandler(db)).
		Methods("POST")
	r.HandleFunc("/api/proxy-image", handlers.ProxyImageHandler()).
		Methods("GET")
	r.PathPrefix("/images/").Handler(
		http.StripPrefix("/images/", http.FileServer(http.Dir(imagesDir))),
	)

	log.Fatal(http.ListenAndServe(":8080", cors(r)))
}
