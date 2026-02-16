package main

import (
	"bot_kai/internal/config"
	"bot_kai/internal/flow"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"time"
)

type Session struct {
	Cookie string `json:"cookie"`
	UA     string `json:"ua"`
}

func main() {
	// 1. Load Session
	data, err := ioutil.ReadFile("logs/active_session.json")
	if err != nil { panic("No active_session.json found in logs/") }
	var sess Session
	json.Unmarshal(data, &sess)

	// 2. Setup Worker
	acc := config.Account{} 
	cfg := flow.TaskConfig{
		Origin:        "PSE",
		Destination:   "CNP",
		Date:          time.Now().Add(24 * time.Hour).Format("dd/mm/yyyy"), // Tomorrow
		AdultQuantity: 1,
		InfantQuantity: 0,
	}

	// Fix Date Format (DD/MM/YYYY)
	cfg.Date = time.Now().Add(48 * time.Hour).Format("02/01/2006")

	w := flow.NewWorker(999, acc, cfg)
	w.SetCookie(sess.Cookie)
	w.UserAgent = sess.UA

	// 3. Search
	fmt.Println("[STEP 1] Searching...")
	trains, err := w.Search()
	if err != nil { panic(err) }
	
	if len(trains) == 0 { panic("No trains found!") }
	fmt.Printf("[INFO] Found %d trains. Selecting First.\n", len(trains))

	// 4. Select Train (POST to booking_kereta) -> Returns Booking Page Form
	bookingHTML, err := w.SelectTrain("0") // Changed from 0 to "0"
	if err != nil { panic(err) }
	// ioutil.WriteFile("debug_booking_page.html", []byte(bookingHTML), 0644)

	// 5. Submit Booking Form (POST to review_booking_kereta)
	// We need to populate Passenger Data
	pax := flow.PassengerData{
		CallerPhone: "08123456789",
		Adults: []flow.Passenger{
			{Name: "BUDI SANTOSO", Identity: "3201010101010001"},
		},
	}
	warCtx := flow.WarContext{}

	// We cannot call w.Book() because it goes all the way to Payment.
	// We want to stop at Review Page HTML.
	// I will copy the logic from w.Book up to Step 1b response.
	// OR... w.Book calls `os.WriteFile("last_review_page.html")`.
	// So I CAN call w.Book! It will fail at Payment async probably (or return RC=06/11).
	// But it WILL save the file first.
	
	fmt.Println("[STEP 2] Booking (Expect Failure/Success)...")
	w.Book(bookingHTML, pax, warCtx)
	
	fmt.Println("[DONE] Check last_review_page.html")
}
