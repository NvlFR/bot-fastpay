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
	
	// 1. Passenger Contact Info
	passengers := flow.PassengerData{}
	
	// Random Caller
	passengers.CallerName = utils.RandomName()
	passengers.CallerPhone = "08" + utils.RandomDigits(10)

	fmt.Printf("nama pemesan :: %s\n", passengers.CallerName)
	fmt.Printf("nomor hp     :: %s\n", passengers.CallerPhone)
	
	// Manual Email Input
	fmt.Printf("email        :: %s", utils.ColorYellow)
	scanner.Scan(); passengers.CallerEmail = strings.TrimSpace(scanner.Text())
	fmt.Printf("%s\n", utils.ColorReset)
	
	if passengers.CallerEmail == "" { 
		passengers.CallerEmail = cfg.Email 
		if passengers.CallerEmail == "" { passengers.CallerEmail = "botolbarokah@gmail.com" }
	}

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
	
	fmt.Printf("mau jalan di background?(y/n): ")
	scanner.Scan(); bgMode := strings.TrimSpace(scanner.Text())
	
	// 4. Initialize Worker
	// We need to load cookie
	cookieBytes, _ := ioutil.ReadFile("active_cookie.txt")
	cookieStr := string(cookieBytes)
	acc := config.Account{Email: cfg.Email} // Dummy account struct
	worker := flow.NewWorker(1, acc, cfg)
	worker.SetCookie(cookieStr)
	worker.Passengers = passengers

	// 5. Silent Search & Match
	// We need to find the schedule that matches config
	fmt.Println("\nPreparing target train...")
	schedules, err := worker.Search()
	if err != nil {
		fmt.Printf("Search Failed: %v\n", err)
		return
	}
	
	var targetSchedule map[string]interface{}
	
	// Filter Logic
	for _, s := range schedules {
		sched := s.(map[string]interface{})
		tName := fmt.Sprintf("%v", sched["TRANSPORTER_NAME"])
		tNo := fmt.Sprintf("%v", sched["TRANSPORTER_NO"])
		tClass := fmt.Sprintf("%v", sched["CLASS"])
		tSub := fmt.Sprintf("%v", sched["SUBCLASS"])

		// Loose matching: If config Code/Class strings are contained in the schedule info
		match := true
		if cfg.TrainCode != "" && !strings.Contains(strings.ToUpper(tNo), strings.ToUpper(cfg.TrainCode)) && !strings.Contains(strings.ToUpper(tName), strings.ToUpper(cfg.TrainCode)) {
			// Also check if User input an INDEX?
			match = false
		}
		if cfg.TrainClass != "" && !strings.Contains(strings.ToUpper(tClass), strings.ToUpper(cfg.TrainClass)) {
			match = false
		}
		if cfg.TrainSubClass != "" && !strings.Contains(strings.ToUpper(tSub), strings.ToUpper(cfg.TrainSubClass)) {
			match = false
		}
		
		if match {
			targetSchedule = sched
			fmt.Printf("Target Lock: [%s] %s (%s %s)\n", tNo, tName, tClass, tSub)
			break
		}
	}
	
	if targetSchedule == nil {
		// Fallback: If no match found, maybe user gave index? Or just fail.
		// Let's print list and ask user to confirm? 
		// "War Mode" assumes precision. Let's just pick first if loose?
		// Or if user input "81" as index.
		idx, err := strconv.Atoi(cfg.TrainCode)
		if err == nil && idx >= 0 && idx < len(schedules) {
			targetSchedule = schedules[idx].(map[string]interface{})
			fmt.Printf("Target Lock (Index %d): found\n", idx)
		} else {
			fmt.Printf("CRITICAL: Target Train Not Found matching Code='%s', Class='%s', Sub='%s'.\n", cfg.TrainCode, cfg.TrainClass, cfg.TrainSubClass)
			fmt.Println("Showing available:")
			for i, s := range schedules {
				sched := s.(map[string]interface{})
				fmt.Printf("[%d] %s (%s %s)\n", i, sched["TRANSPORTER_NAME"], sched["CLASS"], sched["SUBCLASS"])
			}
			return
		}
	}
	
	worker.SelectedSchedule = targetSchedule

	// 6. Wait for Timer
	if bgMode == "y" {
		fmt.Println("Background mode not fully implemented yet in OS. Running here...")
		// Placeholder for true backgrounding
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
			
			// If target is in past (e.g. 00:00 vs Now 14:00), assume tomorrow? 
			// Or just assume user meant it passed and we run immediately?
			// Usually War is for upcoming time.
			// If target < now, maybe add 1 day?
			// Let's stick to "wait until time". If passed, assume immediate.
			
			if now.After(targetDate) {
				// Already passed today
				// fmt.Println("Time passed. Starting...")
				break
			}
			
			timeLeft := targetDate.Sub(now)
			fmt.Printf("\rCountdown: %v   ", timeLeft.Round(time.Second))
			time.Sleep(500 * time.Millisecond)
		}
		fmt.Println("")
	}

	// 7. Start Spam
	fmt.Printf("[%s] worker %s mulai spam\n", time.Now().Format("15:04:05"), cfg.WorkerName)
	worker.RunBookingLoop()
	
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
