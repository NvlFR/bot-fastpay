package flow

import (
	"fmt"
	"sync"
	"time"
)

// TestConcurrency fires N simultaneous Search requests to check session locking
func (w *Worker) TestConcurrency(concurrency int) {
	fmt.Printf("\n[TESTER] Starting Concurrency Test with %d goroutines...\n", concurrency)
	
	var wg sync.WaitGroup
	successCount := 0
	failCount := 0
	mutex := sync.Mutex{}

	// Config for Test
	w.Config.Origin = "PSE"
	w.Config.Destination = "CNP"
	w.Config.Date = time.Now().AddDate(0, 0, 7).Format("02/01/2006") // H+7
	w.Config.AdultQuantity = 1

	startTime := time.Now()

	for i := 0; i < concurrency; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			
			// Small stagger to ensure true concurrency hit at server
			time.Sleep(time.Duration(id*10) * time.Millisecond)
			
			// Clone Worker? Or use same?
			// Use same to test session locking on single instance
			
			fmt.Printf("[G-%d] Sending Request...\n", id+1)
			schedules, err := w.Search()
			
			mutex.Lock()
			defer mutex.Unlock()
			
			if err != nil {
				fmt.Printf("[G-%d] FAILED: %v\n", id+1, err)
				failCount++
			} else {
				fmt.Printf("[G-%d] SUCCESS! Found %d Trains\n", id+1, len(schedules))
				successCount++
			}
		}(i)
	}

	wg.Wait()
	duration := time.Since(startTime)
	
	fmt.Printf("\n[TESTER] Result:\n")
	fmt.Printf("Total Requests: %d\n", concurrency)
	fmt.Printf("Success: %d\n", successCount)
	fmt.Printf("Failed: %d\n", failCount)
	fmt.Printf("Duration: %v\n", duration)
	
	if failCount > 0 {
		fmt.Printf("\n[CONCLUSION] UNSTABLE. Parallel requests caused errors.\n")
	} else {
		fmt.Printf("\n[CONCLUSION] STABLE. Server accepted all parallel requests.\n")
	}
}
