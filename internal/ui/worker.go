package ui

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
	"sort"
	"time"

	"bot_kai/internal/config"
	"bot_kai/internal/flow"
	"bot_kai/pkg/utils"
)

func RunWorker(cfg flow.TaskConfig) {
	// Start Background Watcher
	go flow.WatchLogoutSignal()
	
	fmt.Printf("\n=== TAB WORKER %s (Interactive Mode) ===\n", cfg.WorkerName)
	
	// Check Date Validity
	if t, err := time.Parse("02/01/2006", cfg.Date); err == nil {
		now := time.Now()
		today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
		if t.Before(today) {
			utils.Eco(fmt.Sprintf("\n%s[WARNING] TANGGAL %s SUDAH LEWAT!%s\n", utils.ColorRed, cfg.Date, utils.ColorReset), 0)
		}
	}
	
	// Initializing...
	// Load Cookie
	cookieBytes, _ := ioutil.ReadFile("active_cookie.txt")
	cookieStr := string(cookieBytes)
	
	acc := config.Account{Email: cfg.Email} 
	// Initialize Worker
	worker := flow.NewWorker(1, acc, cfg)
	
	// Load Stations Map
	if err := worker.LoadStations("stations.json"); err != nil {
		fmt.Printf("Warning: Failed to load stations.json: %v. Search might fail.\n", err)
	}

	// Restore Session
	worker.SetCookie(cookieStr)
	
	// Bridge to Tiket FastPay
	if err := worker.BridgeLogin(); err != nil {
		fmt.Printf("[WARN] Bridge Login Failed (Session might be invalid): %v\n", err)
	} else {
		// Warm-up Session
		if err := worker.VisitDashboard(); err != nil {
			fmt.Printf("[WARN] Failed to visit dashboard: %v\n", err)
		}
	}
	
	// Start KeepAlive
	worker.StartKeepAlive()
	
	// Start Interactive Flow
	worker.RunInteractiveBooking()
}	


func promptOrRandom(input string, random string) string {
	if input != "" { return input }
	return random
}

type Station struct {
	Name string `json:"station_name"`
	Code string `json:"station_code"`
	City string `json:"city"`
}

func RunWorkerFromLoad(path string) {
	fmt.Printf("\n=== LOADING WORKER: %s ===\n", path)
	
	bytes, err := ioutil.ReadFile(path)
	if err != nil {
		fmt.Printf("Error loading file: %v\n", err)
		return
	}

	var state struct{
		Config flow.TaskConfig
		Passengers flow.PassengerData
		TargetTime string
	}
	
	if err := json.Unmarshal(bytes, &state); err != nil {
		fmt.Printf("Error parsing JSON: %v\n", err)
		return
	}
	
	// Display Info
	cfg := state.Config
	fmt.Printf("Worker: %s\n", cfg.WorkerName)
	fmt.Printf("Route: %s -> %s (%s)\n", cfg.Origin, cfg.Destination, cfg.Date)
	fmt.Printf("Target: %s (%s %s)\n", cfg.TrainCode, cfg.TrainClass, cfg.TrainSubClass)
	fmt.Printf("Timer: %s\n", state.TargetTime)
	
	// Initialize
	cookieBytes, _ := ioutil.ReadFile("active_cookie.txt")
	acc := config.Account{Email: cfg.Email}
	worker := flow.NewWorker(1, acc, cfg)
	worker.SetCookie(string(cookieBytes))
	worker.Passengers = state.Passengers

	// Wait Timer
	if state.TargetTime != "" {
		fmt.Printf("Resuming timer for %s...\n", state.TargetTime)
		for {
			now := time.Now()
			target, err := time.Parse("15:04:05", state.TargetTime)
			if err != nil { break }
			
			targetDate := time.Date(now.Year(), now.Month(), now.Day(), target.Hour(), target.Minute(), target.Second(), 0, now.Location())
			if now.After(targetDate) { break }
			
			timeLeft := targetDate.Sub(now)
			fmt.Printf("\rCountdown: %v   ", timeLeft.Round(time.Second))
			time.Sleep(500 * time.Millisecond)
		}
		fmt.Println("")
	}

	// Start Spam
	fmt.Printf("[%s] worker %s resume spam\n", time.Now().Format("15:04:05"), cfg.WorkerName)
	worker.RunSearchAndBookLoop()
}

func getStations() ([]Station, error) {
	// From Pastebin as per PHP
	resp, err := http.Get("https://pastebin.com/raw/Fu0Dd5PF")
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var stations []Station
	if err := json.NewDecoder(resp.Body).Decode(&stations); err != nil {
		return nil, err
	}
	
	// Sort by name
	sort.Slice(stations, func(i, j int) bool {
		return stations[i].Name < stations[j].Name
	})

	return stations, nil
}
