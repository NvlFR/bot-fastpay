package ui

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
	"os"
	"sort"
	"strings"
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
	
	// Load Cookie
	cookieBytes, _ := ioutil.ReadFile("logs/active_cookie.txt")
	cookieStr := string(cookieBytes)
	
	acc := config.Account{Email: cfg.Email} 
	// Initialize Worker
	worker := flow.NewWorker(1, acc, cfg)
	
	// Load Stations Map
	if err := worker.LoadStations("data/stations.json"); err != nil {
		fmt.Printf("Warning: Failed to load data/stations.json: %v. Search might fail.\n", err)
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
	Code string `json:"station_code"`
	Name string `json:"station_name"`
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
	var cookieStr string
	var uaStr string

	sessionBytes, err := ioutil.ReadFile("logs/active_session.json")
	if err == nil && len(sessionBytes) > 0 {
		var sessionData map[string]string
		if err := json.Unmarshal(sessionBytes, &sessionData); err == nil {
			cookieStr = sessionData["cookie"]
			uaStr = sessionData["ua"]
		}
	}

	acc := config.Account{Email: cfg.Email}
	worker := flow.NewWorker(1, acc, cfg)
	
	if cookieStr != "" { worker.SetCookie(cookieStr) }
	if uaStr != "" { worker.UserAgent = uaStr }
	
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
	// Try loading from local data/stations.json FIRST (More reliable for codes like PSE)
	if data, err := os.ReadFile("data/stations.json"); err == nil {
		var stationMap map[string]string
		if err := json.Unmarshal(data, &stationMap); err == nil {
			var stations []Station
			for code, full := range stationMap {
				// Map usually looks like: "PSE": "PSE|JAKARTA-PSE-PASAR SENEN"
				parts := strings.Split(full, "|")
				name := full
				if len(parts) > 1 {
					// Clean up name: JAKARTA-PSE-PASAR SENEN -> PASAR SENEN
					subParts := strings.Split(parts[1], "-")
					if len(subParts) > 2 {
						name = subParts[2]
					}
				}
				stations = append(stations, Station{
					Code: code,
					Name: name,
				})
			}
			sort.Slice(stations, func(i, j int) bool { return stations[i].Name < stations[j].Name })
			return stations, nil
		}
	}

	// Fallback to Pastebin if local file is missing/broken
	resp, err := http.Get("https://pastebin.com/raw/Fu0Dd5PF")
	if err != nil { return nil, err }
	defer resp.Body.Close()

	var stations []Station
	if err := json.NewDecoder(resp.Body).Decode(&stations); err != nil { return nil, err }
	
	sort.Slice(stations, func(i, j int) bool { return stations[i].Name < stations[j].Name })
	return stations, nil
}
