package ui

import (
	"bot_kai/internal/config"
	"bot_kai/internal/flow"
	"bot_kai/pkg/utils"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"strings"
	"time"

	"github.com/go-rod/rod"
)

// RunHybridSpam orchestrates the V6.0 Hybrid Search-to-Hit flow
func RunHybridSpam(targets []config.BulkSpamTarget, headless bool, phone string) {
	fmt.Printf("\n%s=== V6.0 HYBRID SPAM ENGINE ===%s\n", utils.ColorPurple, utils.ColorReset)
	
	accounts, _ := config.LoadAccounts("data/accounts.json")
	var activeAccount config.Account
	for _, acc := range accounts {
		if acc.PhoneNumber == phone {
			activeAccount = acc
			break
		}
	}
	
	// Init Browser Engine
	be := flow.NewBrowserEngine(headless)
	fmt.Print("Starting Induk Browser... ")
	if err := be.Init(); err != nil {
		fmt.Printf("%s[FAIL]%s %v\n", utils.ColorRed, utils.ColorReset, err)
		return
	}
	fmt.Printf("%sOnline!%s\n", utils.ColorGreen, utils.ColorReset)

	// Session Management
	cookie := ""
	ua := ""
	sessionBytes, err := ioutil.ReadFile("logs/active_session.json")
	if err == nil && len(sessionBytes) > 0 {
		var sessionData map[string]string
		if err := json.Unmarshal(sessionBytes, &sessionData); err == nil {
			cookie = sessionData["cookie"]
			ua = sessionData["ua"] // FIXED: key in JSON is "ua"
		}
	}

	fmt.Print("Bridging Browser Session... ")
	page, err := be.OpenSearchPage(cookie, ua)
	if err != nil {
		fmt.Printf("%s[FAIL]%s %v\n", utils.ColorRed, utils.ColorReset, err)
		return
	}
	fmt.Printf("%sReady!%s\n", utils.ColorGreen, utils.ColorReset)

	// Prepare Workers (HTTP Clients) for each target
	type HybridTarget struct {
		Config config.BulkSpamTarget
		Worker *flow.Worker
	}
	
	var hTargets []HybridTarget
	for _, t := range targets {
		pax := flow.PassengerData{
			CallerPhone: activeAccount.PhoneNumber,
		}
		for _, p := range t.Passengers {
			pax.Adults = append(pax.Adults, flow.Passenger{Name: p.Name, Identity: p.Identity})
		}
		
		w := flow.NewWorker(0, activeAccount, flow.TaskConfig{
			Origin: t.Origin, Destination: t.Destination, Date: t.Date,
			TrainCode: t.TrainCode, TrainClass: t.TrainClass,
			AdultQuantity: t.Adults, InfantQuantity: t.Infants,
		})
		w.Passengers = pax // Correct assignment
		// Inherit Browser Details
		w.SetCookie(be.GetCookies(page))
		
		hTargets = append(hTargets, HybridTarget{Config: t, Worker: w})
	}

	fmt.Printf("\n[INFO] Starting %d Target Loops in Induk Browser...\n", len(hTargets))

	// The logic for V6.0: 1 Browser Multi-Target is hard with Navigasi Balik.
	// If 1 browser handles many, we must sequence them or use Tabs.
	// User said: "satu browser bisa handle banyak pencarian sekaligus"
	// So we use Tabs for each target.

	for _, ht := range hTargets {
		// Create tab for each target using NewPage (Universal UA sync)
		targetPage := be.NewPage(flow.BookingHost + "/kereta")
		targetPage.MustWaitStable()
		
		// Update date format to DD-MM-YYYY for Hybrid flow
		ht.Config.Date = strings.ReplaceAll(ht.Config.Date, "/", "-")
		
		go runSingleHybridLoop(be, targetPage, ht.Worker, ht.Config, cookie, ua)
	}

	// Keep main alive
	fmt.Println("\n[INFO] Press CTRL+C to stop all workers.")
	select {}
}

func runSingleHybridLoop(be *flow.BrowserEngine, page *rod.Page, w *flow.Worker, target config.BulkSpamTarget, cookie, ua string) {
	tabLabel := fmt.Sprintf("[%s-%s]", target.Origin, target.TrainCode)
	
	for {
		// 1. Reset Flow: Input Stations and Date
		fmt.Printf("[%s] Resetting Flow (Re-inputting Stations)...\n", tabLabel)
		err := be.ResetSearch(page)
		if err != nil {
			fmt.Printf("[%s] %sReset Error:%s %v\n", tabLabel, utils.ColorRed, utils.ColorReset, err)
			time.Sleep(2 * time.Second)
			continue
		}

		err = be.InputSearchDetails(page, target.Origin, target.Destination, target.Date)
		if err != nil {
			fmt.Printf("[%s] %sInput Error:%s %v\n", tabLabel, utils.ColorRed, utils.ColorReset, err)
			time.Sleep(2 * time.Second)
			continue
		}

		// 2. Search Loop inside the results page
		for {
			results, err := be.ExtractResults(page)
			if err != nil {
				if err.Error() == "SESSION_EXPIRED" {
					fmt.Printf("[%s] %sSESSION DROPPED! Re-bridging...%s\n", tabLabel, utils.ColorYellow, utils.ColorReset)
					// Silent Auto-Recovery
					_, bridgeErr := be.OpenSearchPage(cookie, ua)
					if bridgeErr != nil {
						fmt.Printf("[%s] %sAuto-Recovery Failed:%s %v\n", tabLabel, utils.ColorRed, utils.ColorReset, bridgeErr)
						time.Sleep(5 * time.Second)
					}
				} else {
					fmt.Printf("[%s] Extract Failed: %v. Re-triggering Search...\n", tabLabel, err)
				}
				break // Return to Reset Flow
			}

			var targetItem map[string]interface{}
			found := false
			for _, item := range results {
				tName := strings.ToUpper(fmt.Sprintf("%v", item["train_name"]))
				tClass := strings.ToUpper(fmt.Sprintf("%v", item["class"]))
				
				// Case-insensitive substring match for Name and Class
				// Name could be "BENGAWAN (282)"
				if strings.Contains(tName, strings.ToUpper(target.TrainCode)) &&
					strings.Contains(tClass, strings.ToUpper(target.TrainClass)) {
					targetItem = item
					found = true
					break
				}
			}

			if !found {
				fmt.Printf("\r[%s] Scanning... (Target %s not found in list)", tabLabel, target.TrainCode)
				time.Sleep(1 * time.Second)
				continue
			}

			quotaStr := fmt.Sprintf("%v", targetItem["quota"])
			isAvailable := targetItem["available"].(bool)

			if isAvailable {
				fmt.Printf("\n[%s] %sAVAILABLE! [Sisa: %s]%s Launching HTTP Hit...\n", tabLabel, utils.ColorGreen, quotaStr, utils.ColorReset)
				
				// 3. HTTP HIT (The "Sniper" Part)
				// Re-sync cookies from browser just in case
				w.SetCookie(be.GetCookies(page))
				
				trainID := fmt.Sprintf("%v", targetItem["train_no"])
				bookingPage, err := w.SelectTrain(trainID)
				if err != nil {
					fmt.Printf("[%s] %sSelectTrain Failed:%s %v\n", tabLabel, utils.ColorRed, utils.ColorReset, err)
				} else {
					code, err := w.Book(bookingPage, w.Passengers, flow.WarContext{
						WorkerName: "Hybrid-" + target.TrainCode,
						IsWar:      true,
					})
					if err != nil {
						fmt.Printf("[%s] %sBooking Hit Failed:%s %v\n", tabLabel, utils.ColorRed, utils.ColorReset, err)
					} else {
						fmt.Printf("\n[%s] %sSUCCESS! CODE: %s%s\n", tabLabel, utils.ColorGreen, code, utils.ColorReset)
						// Tab stays open as requested
					}
				}
				
				// 4. Forced Return to Reset (User Requirement)
				// "1x nembak dia langsung kembali ke seacrh stasiun bro"
				break 
			}

			fmt.Printf("\r[%s] Scanning... [Sisa: %s] HABIS", tabLabel, quotaStr)
			time.Sleep(1 * time.Second)
		}
		
		// Jeda Napas after hit or reset
		fmt.Printf("[%s] Jeda napas 2 detik...\n", tabLabel)
		time.Sleep(2 * time.Second)
	}
}
