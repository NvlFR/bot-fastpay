package flow

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"bot_kai/internal/config"
	"bot_kai/pkg/utils"
)

// RunWar handles the scheduled parallel booking for Multiple Data
func (w *Worker) RunWar(war config.WarWorker) {
	fmt.Printf("\n%s=== WAR H-45: %s ===%s\n", utils.ColorPurple, war.WorkerName, utils.ColorReset)
	fmt.Printf("Data Count: %d | Target Time: %s\n", len(war.Data), war.TargetTime)

	// 1. Wait until Target Time
	lastPing := time.Now()
	for {
		now := time.Now()
		nowStr := now.Format("15:04:05")
		
		if nowStr >= war.TargetTime {
			fmt.Printf("\n%s[JAM %s TIBA] FIRE!!!%s\n", utils.ColorGreen, war.TargetTime, utils.ColorReset)
			break
		}
		
		// Heartbeat every 60s
		if time.Since(lastPing) > 60*time.Second {
			// fmt.Printf("\n[INFO] Keep-Alive Ping (Pre-War)...\n")
			// We can use w.Account context or just searchW placeholder?
			// Actually w (Master Worker) has the session.
			if err := w.VisitDashboard(); err != nil {
				// fmt.Printf("[WARN] Keep-Alive Failed: %v\n", err)
			}
			lastPing = time.Now()
			// Redraw waiting line
		}
		
		fmt.Printf("\rWaiting... Current: %s | Target: %s", nowStr, war.TargetTime)
		time.Sleep(100 * time.Millisecond)
	}

	// 2. Spawn Parallel Snipers
	var wg sync.WaitGroup
	var results []string
	var mu sync.Mutex

	// fmt.Printf("\n[INFO] Spawning %d parallel goroutines...\n", len(war.Data))

	for i, d := range war.Data {
		wg.Add(1)
		go func(idx int, data config.WarData) {
			defer wg.Done()
			
			// Log Prefix Helper
			log := func(msg string) {
				ts := time.Now().Format("15:04:05")
				logMsg := fmt.Sprintf("[%s][%s] %s", ts, data.Label, msg)
				fmt.Println(logMsg)
				
				// Write to file for history
				utils.AppendLog("logs/war_debug.log", logMsg)
			}
			
			// Prepare Search Config (Once)
			originVal := data.Origin
			destVal := data.Destination
			if w.Stations != nil {
				if val, ok := w.Stations[strings.ToUpper(data.Origin)]; ok { originVal = val }
				if val, ok := w.Stations[strings.ToUpper(data.Destination)]; ok { destVal = val }
			}

			// Init Loop Vars
			var bookingPageHTML string

			found := false
			
			log(fmt.Sprintf("Sniper active. Target: %s -> %s (%s)", originVal, destVal, data.Date))

			// Search Config...
			searchW := NewWorker(idx, w.Account, TaskConfig{
				Origin:      originVal,
				Destination: destVal,
				Date:        data.Date,
				AdultQuantity: data.AdultCount, 
				InfantQuantity: data.InfantCount,
			})
			searchW.SetCookie(w.GetCookie()) // Initial Cookie Share
			searchW.Stations = w.Stations
			
			// 0. Setup Spam Interval
			spamInterval := 200
			if war.SpamInterval > 0 { spamInterval = war.SpamInterval }

			// Retry loop
			deadline := time.Now().Add(10 * time.Minute)
			for time.Now().Before(deadline) {
				// log(fmt.Sprintf("Searching...")) // Too spammy? Maybe only on error/found
				
				schedules, err := searchW.Search() // Reuses searchW state (cookies)
				if err != nil {
					if strings.Contains(err.Error(), "SESSION_LOCKED") {
						log("Session Locked! Attempting to fix...")
						if err := searchW.BridgeLogin(); err != nil {
							log(fmt.Sprintf("Relogin failed: %v", err))
						} else {
							log("Relogin success! Retrying search...")
						}
					} else {
						log(fmt.Sprintf("Search failed: %v", err))
					}
					time.Sleep(time.Duration(spamInterval) * time.Millisecond)
					continue
				}

				// Look for Target ID
				var availableCount int
				
				for _, s := range schedules {
					item := s.(map[string]interface{})
					tNo := fmt.Sprintf("%v", item["train_no"])
					availableCount++

					isMatch := false
					if data.Mode == "FILTER" {
						isMatch = matchesFilter(item, data.Filter)
					} else {
						isMatch = (tNo == data.TrainID)
					}

					if isMatch {
						log(fmt.Sprintf("TARGET FOUND! (ID: %s). Booking...", tNo))
						
						resIdx := -1
						for k, v := range schedules {
							if fmt.Sprintf("%v", v.(map[string]interface{})["train_no"]) == tNo {
								resIdx = k
								break
							}
						}
						

						page, err := searchW.SelectTrain(resIdx)
						// token = t // Removed
						if err != nil {
							log(fmt.Sprintf("Select failed: %v", err))
							continue
						}
						bookingPageHTML = page
						// Store token temporarily in data structure or closure?
						// Since we are inside loop, we can store it in a variable outside loop if needed,
						// BUT `Book` is called OUTSIDE this inner loop?
						// Wait, `found = true` breaks the inner loop.
						// We need to store `token` in a variable accessible by `Book` call.
						// Define `var token string` before loop.
						data.TrainID = tNo 
						found = true
						break
					}
				}
				
				if found { break }
				
				// Log Status (One line update instead of multi-line)
				// Use \r for cleaner look or just simple log
				// User wants: [01:00:00][Name] Sniper active...
				// log(fmt.Sprintf("Target not found. (Matches: %d). Retrying...", availableCount))
				
				// Optional: Only log if matches > 0 to reduce spam
				if availableCount > 0 {
					log(fmt.Sprintf("Target not found yet (%d trains visible). Retrying...", availableCount))
				} else {
					log("No trains found (0 Matches). Retrying...")
				}
				
				time.Sleep(time.Duration(spamInterval) * time.Millisecond)
				
				if found { break }
			}

			if !found {
				log("TIMEOUT. Target never appeared.")
				mu.Lock()
				results = append(results, fmt.Sprintf("%s FAILED: Timeout", data.Label))
				mu.Unlock()
				return
			}

			// b. Book
			var adultPax []Passenger
			for _, p := range data.Passengers {
				adultPax = append(adultPax, Passenger{Name: p.Name, Identity: p.NIK})
			}

			pax := PassengerData{
				Adults:      adultPax,
				Infants:     []Passenger{},
				CallerPhone: utils.RandomPhone(),
			}

			// War Context for Notification
			wc := WarContext{
				WorkerName:     war.WorkerName,
				WorkerName1:    fmt.Sprintf("%d", idx), // "Nama Wroker 1" -> Maybe ID or Index? Or Name + Index?
				SearchInterval: fmt.Sprintf("%d ms", spamInterval),
				TargetTime:     war.TargetTime,
				IsWar:          true,
			}

			code, err := searchW.Book(bookingPageHTML, pax, wc) 
			
			if err != nil {
				log(fmt.Sprintf("BOOKING FAILED: %v", err))
				mu.Lock()
				results = append(results, fmt.Sprintf("%s FAILED: %v", data.Label, err))
				mu.Unlock()
			} else {
				log(fmt.Sprintf("[SUCCESS!!!] Code: %s", code))
				mu.Lock()
				results = append(results, fmt.Sprintf("%s SUCCESS: %s", data.Label, code))
				mu.Unlock()
				
				// Telegram
				w.SendTelegram(fmt.Sprintf("✅ Booking SUCCESS!\nWorker: %s\nLabel: %s\nTrain ID: %s\nCode: %s", war.WorkerName, data.Label, data.TrainID, code))
			}
		}(i, d)
	}

	wg.Wait()

	fmt.Printf("\n%s=== WAR COMPLETED ===%s\n", utils.ColorPurple, utils.ColorReset)
	successCount := 0
	for _, res := range results {
		fmt.Println(res)
		if strings.Contains(res, "SUCCESS") { successCount++ }
	}
	

	fmt.Printf("\nSummary: %d Success, %d Failed.\n", successCount, len(war.Data)-successCount)
	
	// If it was a real worker, we could save the log back to the JSON.
	// We'll handle that in the UI layer.
}

func matchesFilter(item map[string]interface{}, f config.TrainFilter) bool {
	// 1. Check Name
	name := fmt.Sprintf("%v", item["train_name"])
	if !strings.Contains(strings.ToUpper(name), f.TrainNameKeyword) {
		// fmt.Printf("[FILTER] Name Mismatch: '%s' vs '%s'\n", name, f.TrainNameKeyword)
		return false
	}
	
	// 2. Check Class (if set)
	if f.Class != "" {
		// Use Contains to allow partial match
		// SMART MAPPING: Map "EKO" -> "K" and "EKS" -> "E" to match FastPay codes
		filterClass := f.Class
		if strings.HasPrefix(filterClass, "EKO") { 
			filterClass = "K" 
		} else if strings.HasPrefix(filterClass, "EKS") || strings.HasPrefix(filterClass, "EXE") { 
			filterClass = "E" 
		}

		itemClass := strings.ToUpper(fmt.Sprintf("%v", item["class"]))
		
		// Fix: Use Contains for looser matching
		// Now if user types "EKO", filterClass="K", matching itemClass="K" -> True.
		if !strings.Contains(itemClass, filterClass) {
			// fmt.Printf("[FILTER] Class Mismatch: '%s' vs '%s' (User Input: %s)\n", itemClass, filterClass, f.Class)
			return false
		}
	}
	
	// 3. Check Subclass (if set)
	if f.Subclass != "" {
		itemSubclass := strings.ToUpper(fmt.Sprintf("%v", item["subclass"]))
		if itemSubclass != f.Subclass {
			// fmt.Printf("[FILTER] Subclass Mismatch: '%s' vs '%s'\n", itemSubclass, f.Subclass)
			return false
		}
	}
	
	// 3. Check Time
	// Format HH:MM
	depTime := fmt.Sprintf("%v", item["dep_time"])
	if f.MinTime != "" && depTime < f.MinTime { 
		fmt.Printf("[FILTER] Time Too Early: %s < %s\n", depTime, f.MinTime)
		return false 
	}
	if f.MaxTime != "" && depTime > f.MaxTime { 
		fmt.Printf("[FILTER] Time Too Late: %s > %s\n", depTime, f.MaxTime)
		return false 
	}
	
	// 4. Check Price
	priceStr := fmt.Sprintf("%v", item["price"])
	price := parsePrice(priceStr)
	
	if f.MinPrice > 0 && price < f.MinPrice { 
		fmt.Printf("[FILTER] Price Too Low: %d < %d\n", price, f.MinPrice)
		return false 
	}
	if f.MaxPrice > 0 && price > f.MaxPrice { 
		// fmt.Printf("[FILTER] Price Too High: %d > %d\n", price, f.MaxPrice)
		return false 
	}
	
	return true
}

func parsePrice(p string) int {
	// Remove non-digits
	reg := regexp.MustCompile("[^0-9]+")
	numericStr := reg.ReplaceAllString(p, "")
	val, _ := strconv.Atoi(numericStr)
	return val
}
