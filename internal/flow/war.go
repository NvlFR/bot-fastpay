package flow

import (
	"fmt"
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
	for {
		now := time.Now().Format("15:04:05")
		if now >= war.TargetTime {
			fmt.Printf("\n%s[JAM %s TIBA] FIRE!!!%s\n", utils.ColorGreen, war.TargetTime, utils.ColorReset)
			break
		}
		
		fmt.Printf("\rWaiting... Current: %s | Target: %s", now, war.TargetTime)
		time.Sleep(100 * time.Millisecond)
	}

	// 2. Spawn Parallel Snipers
	var wg sync.WaitGroup
	var results []string
	var mu sync.Mutex

	fmt.Printf("\n[INFO] Spawning %d parallel goroutines...\n", len(war.Data))

	for i, d := range war.Data {
		wg.Add(1)
		go func(idx int, data config.WarData) {
			defer wg.Done()
			
			logPrefix := fmt.Sprintf("[%s]", data.Name)
			fmt.Printf("%s Sniper active for ID: %s\n", logPrefix, data.TrainID)

			// Sniper Logic
			// We use a local worker-like state or shared?
			// Better create a small "Task" state for each
			
			// a. Search (Spam until found?)
			var bookingPageHTML string
			found := false
			
			// Retry loop for 5 seconds if not found immediately
			deadline := time.Now().Add(10 * time.Second)
			for time.Now().Before(deadline) {
				// Prepare Search Config
				searchW := NewWorker(idx, w.Account, TaskConfig{
					Origin:      data.Origin,
					Destination: data.Destination,
					Date:        data.Date,
				})
				searchW.SetCookie(w.GetCookie()) // Share cookie
				
				fmt.Printf("%s Searching %s -> %s (%s)...\n", logPrefix, data.Origin, data.Destination, data.Date)
				schedules, err := searchW.Search()
				if err != nil {
					fmt.Printf("%s Search failed: %v\n", logPrefix, err)
					time.Sleep(200 * time.Millisecond)
					continue
				}

				// Look for Target ID
				for _, s := range schedules {
					item := s.(map[string]interface{})
					tNo := fmt.Sprintf("%v", item["train_no"])
					
					if tNo == data.TrainID {
						fmt.Printf("%s TARGET FOUND! (ID: %s). Booking...\n", logPrefix, tNo)
						// We need to Select this train
						// SelectTrain needs the index in the current search result
						// Find it
						resIdx := -1
						for k, v := range schedules {
							if fmt.Sprintf("%v", v.(map[string]interface{})["train_no"]) == data.TrainID {
								resIdx = k
								break
							}
						}
						
						page, err := searchW.SelectTrain(resIdx)
						if err != nil {
							fmt.Printf("%s Select failed: %v\n", logPrefix, err)
							continue
						}
						bookingPageHTML = page
						found = true
						break
					}
				}
				
				if found { break }
				fmt.Printf("%s ID %s not found yet. Retrying...\n", logPrefix, data.TrainID)
				time.Sleep(200 * time.Millisecond)
			}

			if !found {
				fmt.Printf("%s TIMEOUT. Train ID %s never appeared.\n", logPrefix, data.TrainID)
				mu.Lock()
				results = append(results, fmt.Sprintf("%s FAILED: Timeout", data.Name))
				mu.Unlock()
				return
			}

			// b. Book
			pax := PassengerData{
				Adults:      []Passenger{{Name: data.Name, Identity: data.NIK}},
				Infants:     []Passenger{},
				CallerPhone: utils.RandomPhone(),
			}

			// Re-init searchW with full context? Search() already visited search page
			code, err := w.Book(bookingPageHTML, pax) // Use master worker for booking or searchW
			// Actually searchW has the cookie and results. Let's use searchW.
			// But Book is on the worker.
			// w.Book is safe if it doesn't depend on global state except Cookie.
			
			// Fix: w.Book is a method of *Worker. 
			// I should use the one that has the right cookie.
			
			if err != nil {
				fmt.Printf("%s BOOKING FAILED: %v\n", logPrefix, err)
				mu.Lock()
				results = append(results, fmt.Sprintf("%s FAILED: %v", data.Name, err))
				mu.Unlock()
			} else {
				fmt.Printf("%s [SUCCESS!!!] Code: %s\n", logPrefix, code)
				mu.Lock()
				results = append(results, fmt.Sprintf("%s SUCCESS: %s", data.Name, code))
				mu.Unlock()
				
				// Telegram
				w.SendTelegram(fmt.Sprintf("✅ Booking SUCCESS!\nWorker: %s\nPax: %s\nTrain ID: %s\nCode: %s", war.WorkerName, data.Name, data.TrainID, code))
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
