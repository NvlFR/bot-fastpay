package ui

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"bot_kai/internal/config"
	"bot_kai/internal/flow"
	"bot_kai/pkg/utils"
)

func RunWorker(cfg flow.TaskConfig) {
	fmt.Printf("\n=== TAB WORKER %s ===\n", cfg.WorkerName)
	
	// Check Date Validity
	if t, err := time.Parse("02/01/2006", cfg.Date); err == nil {
		now := time.Now()
		// Compare checks if Date is strictly before Today (ignoring time)
		today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
		if t.Before(today) {
			utils.Eco(fmt.Sprintf("\n%s[WARNING] TANGGAL %s SUDAH LEWAT!%s\n", utils.ColorRed, cfg.Date, utils.ColorReset), 0)
			utils.Eco(fmt.Sprintf("%sJadwal kemungkinan besar KOSONG/TIDAK DITEMUKAN.%s\n\n", utils.ColorRed, utils.ColorReset), 0)
		}
	}
	
	// 1. Passenger Contact Info
	passengers := flow.PassengerData{}
	
	// Random Caller
	passengers.CallerName = utils.RandomName()
	passengers.CallerPhone = "08" + utils.RandomDigits(10)

	fmt.Printf("nama pemesan :: %s\n", passengers.CallerName)
	fmt.Printf("nomor hp     :: %s\n", passengers.CallerPhone)
	
	// Manual Email Input (Passed from Manager)
	passengers.CallerEmail = cfg.Email
	if passengers.CallerEmail == "" { passengers.CallerEmail = "botolbarokah@gmail.com" }
	
	fmt.Printf("email        :: %s%s%s\n", utils.ColorYellow, passengers.CallerEmail, utils.ColorReset)

	fmt.Println("\n==========================================")
	
	// 2. Passenger Data Input
	fmt.Printf("mohon masukan %d data penumpang\n\n", cfg.AdultQuantity + cfg.InfantQuantity)
	
	for i := 0; i < cfg.AdultQuantity; i++ {
		p := flow.Passenger{}
		fmt.Printf("nama penumpang (Dewasa %d): ", i+1)
		scanner.Scan(); p.Name = strings.TrimSpace(scanner.Text())
		
		fmt.Printf("nik penumpang (Dewasa %d): ", i+1)
		scanner.Scan(); p.Identity = strings.TrimSpace(scanner.Text())
		fmt.Println("")
		passengers.Adults = append(passengers.Adults, p)
	}
	
	for i := 0; i < cfg.InfantQuantity; i++ {
		p := flow.Passenger{}
		fmt.Printf("nama penumpang (Anak %d): ", i+1)
		scanner.Scan(); p.Name = strings.TrimSpace(scanner.Text())
		
		fmt.Printf("nik penumpang (Anak %d): ", i+1)
		scanner.Scan(); p.Identity = strings.TrimSpace(scanner.Text())
		fmt.Println("")
		passengers.Infants = append(passengers.Infants, p)
	}
	
	fmt.Println("==========================================")
	
	// 3. Timer Setup
	fmt.Printf("masukan jam booking (e.g. 00:00:00): ")
	scanner.Scan(); targetTimeStr := strings.TrimSpace(scanner.Text())

	fmt.Printf("masukan jeda spam (detik, e.g. 0): ")
	scanner.Scan(); delayStr := strings.TrimSpace(scanner.Text())
	if delayVal, err := strconv.Atoi(delayStr); err == nil {
		cfg.Delay = delayVal
	} else {
		cfg.Delay = 0
	}
	
	fmt.Printf("add to list(y/n): ")
	scanner.Scan(); saveList := strings.TrimSpace(scanner.Text())
	if saveList == "y" {
		state := struct{
			Config flow.TaskConfig
			Passengers flow.PassengerData
			TargetTime string
		}{
			Config: cfg,
			Passengers: passengers,
			TargetTime: targetTimeStr,
		}
		
		fName := fmt.Sprintf("worker_%s.json", cfg.WorkerName)
		data, _ := json.MarshalIndent(state, "", "  ")
		ioutil.WriteFile(fName, data, 0644)
		fmt.Printf("saved to %s\n", cfg.WorkerName)
	}

	fmt.Printf("mau jalan di background?(y/n): ")
	scanner.Scan(); bgMode := strings.TrimSpace(scanner.Text())
	
	// 5. Initialize Worker
	// We need to load cookie
	cookieBytes, _ := ioutil.ReadFile("active_cookie.txt")
	cookieStr := string(cookieBytes)
	acc := config.Account{Email: cfg.Email} // Dummy account struct
	worker := flow.NewWorker(1, acc, cfg)
	worker.SetCookie(cookieStr)
	worker.Passengers = passengers

	// 6. Wait for Timer
	if bgMode == "y" {
		fmt.Println("Background mode not fully implemented yet in OS. Running here...")
	}

	if targetTimeStr != "" {
		fmt.Printf("menunggu untuk jam booking %s....\n", targetTimeStr)
		// Parse target time
		for {
			now := time.Now()
			// Parse HH:mm:ss for TODAY
			target, err := time.Parse("15:04:05", targetTimeStr)
			if err != nil {
				fmt.Println("Invalid time format. Starting immediately.")
				break
			}
			targetDate := time.Date(now.Year(), now.Month(), now.Day(), target.Hour(), target.Minute(), target.Second(), 0, now.Location())
			
			if now.After(targetDate) {
				break
			}
			
			timeLeft := targetDate.Sub(now)
			fmt.Printf("\rCountdown: %v   ", timeLeft.Round(time.Second))
			time.Sleep(500 * time.Millisecond)
		}
		fmt.Println("")
	}

	// 7. Start Spam (H-46 Mode: Search & Book Loop)
	fmt.Printf("[%s] worker %s START SPAM SEARCH\n", time.Now().Format("15:04:05"), cfg.WorkerName)
	worker.RunSearchAndBookLoop()
	
	// Keep window open if loop breaks
	// worker.RunBookingLoop contains infinite loop, so this is unreachable usually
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
