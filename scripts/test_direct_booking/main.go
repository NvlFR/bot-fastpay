package main

import (
	"bot_kai/internal/config"
	"bot_kai/internal/flow"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

const BookingHost = "https://tiket-fastpay.bmsecure.id"

func main() {
	fmt.Println("=== DIRECT BOOKING LIBRARY TEST ===")

	// 1. Load Session
	sessionBytes, err := ioutil.ReadFile("logs/active_session.json")
	if err != nil {
		fmt.Printf("Error: No active session. Please login first (or check logs/active_session.json).\n")
		return
	}

	var sessionData map[string]string
	json.Unmarshal(sessionBytes, &sessionData)
	cookieVal := sessionData["cookie"]
	uaVal := sessionData["ua"]

	// 2. Init Worker
	acc := config.Account{PhoneNumber: "082210128824", Pin: "778899"}
	w := flow.NewWorker(0, acc, flow.TaskConfig{
		Origin:      "GMR",
		Destination: "BD",
		Date:        "10/02/2026", // Near Date (Tomorrow+2)
		AdultQuantity: 1,
		InfantQuantity: 0,
	})
	w.UserAgent = uaVal
	
	// POPULATE COOKIE JAR
	u, _ := url.Parse(BookingHost)
	cookies := []*http.Cookie{}
	
	rawCookies := strings.Split(cookieVal, ";")
	for _, raw := range rawCookies {
		parts := strings.SplitN(strings.TrimSpace(raw), "=", 2)
		if len(parts) == 2 {
			cookies = append(cookies, &http.Cookie{
				Name:  parts[0],
				Value: parts[1],
				Domain: "tiket-fastpay.bmsecure.id", // important
				Path:   "/",
			})
		}
	}
	w.Client.HttpClient.Jar.SetCookies(u, cookies)
	
	fmt.Println("[STEP 0] Session Loaded and Jar Populated.")
	
	// Force Bridge Login / Warmup FIRST to clear locks
	fmt.Println("[STEP 0.5] Warming up via Bridge Login...")
	if _, _, err := w.GetSearchForm(); err != nil { 
		fmt.Printf("Warmup Failed: %v\n", err)
	}

	// 3. Perform SEARCH (Only Once) to get Token URL
	fmt.Println("[STEP 1] Searching to get Token URL...")
	schedules, err := w.Search()
	
	// Handle SESSION_LOCKED
	if err != nil && strings.Contains(err.Error(), "SESSION_LOCKED") {
		fmt.Println("[WARN] Session Locked! Attempting Bridge Login/Warmup...")
		if errLen := w.BridgeLogin(); errLen != nil {
			fmt.Printf("Bridge Login Failed: %v\n", errLen)
			return
		}
		fmt.Println("[INFO] Bridge Login Success. Retrying Search...")
		time.Sleep(1 * time.Second)
		schedules, err = w.Search()
	}

	if err != nil {
		fmt.Printf("Search Failed: %v\n", err)
		return
	}
	if len(schedules) == 0 {
		fmt.Println("No schedules found.")
		return
	}
	
	fmt.Printf("[INFO] Found %d schedules. Selecting Index 0...\n", len(schedules))
	
	// [STEP 2] Select Train using Library Logic (Should trigger Direct Booking)
	fmt.Println("\n[STEP 2] Selecting Train (Library Integration Test)...")
	
	// Try to select index 0
	bookingPageHTML, err := w.SelectTrain("0") // Changed from 0 to "0"
	if err != nil {
		fmt.Printf("[FAIL] SelectTrain Error: %v\n", err)
		return
	}
	
	fmt.Printf("[SUCCESS] Booking Page Loaded! Length: %d\n", len(bookingPageHTML))
	if len(bookingPageHTML) > 100 {
		snippet := bookingPageHTML[:100]
		// Dump full to file
		os.WriteFile("debug_library_success.html", []byte(bookingPageHTML), 0644)
		fmt.Printf("Snippet: %s...\n", snippet)
	} else {
		fmt.Printf("Response: %s\n", bookingPageHTML)
	}

	if strings.Contains(bookingPageHTML, "frm_bookin_kereta") {
		fmt.Println(">>> REVEIW PAGE REACHED <<<")
		
		// [STEP 3] Attempt Booking / Checkout
		fmt.Println("\n[STEP 3] Attempting Checkout (w.Book)...")
		
		// Construct Dummy Pax Data
		pax := flow.PassengerData{
			CallerName: "Test Caller",
			CallerPhone: "08123456789",
			CallerEmail: "test@example.com",
			Adults: []flow.Passenger{
				{Name: "TEJO SUJIWO", Identity: "3509876543210001"},
			},
			Infants: []flow.Passenger{},
		}
		
		// Construct Dummy Context
		ctx := flow.WarContext{
			WorkerName: "TEST_WORKER",
			IsWar: false,
		}
		
		// Call Book with HTML from SelectTrain
		bookingCode, err := w.Book(bookingPageHTML, pax, ctx)
		if err != nil {
			fmt.Printf("[FAIL] Booking Error: %v\n", err)
			return
		}
		
		fmt.Printf("[SUCCESS] Booking Finished! Code: %s\n", bookingCode)
		if bookingCode != "" {
			fmt.Println(">>> CHECKOUT VERIFIED (Code Generated) <<<")
		} else {
			fmt.Println(">>> CHECKOUT FAILED (No Code) <<<")
		}

	} else {
		fmt.Println(">>> VERIFICATION FAILED: Review Page NOT Reached <<<")
	}
}
