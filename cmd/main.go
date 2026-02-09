package main

import (
	"flag"

	"bot_kai/internal/config"
	"bot_kai/internal/flow"
	"bot_kai/internal/ui"
)

func main() {
	// Parse Flags
	isWorker := flag.Bool("worker", false, "Run in worker mode")
	workerName := flag.String("name", "worker", "Worker Name")
	
	// Trip Params
	org := flag.String("org", "", "Origin Station")
	des := flag.String("des", "", "Destination Station")
	date := flag.String("date", "", "Date DD/MM/YYYY")
	adult := flag.Int("adult", 1, "Adult Count")
	infant := flag.Int("infant", 0, "Infant Count")
	
	// Manual Train Target
	trainCode := flag.String("code", "", "Train Code (e.g. 81)")
	trainClass := flag.String("class", "", "Train Class (e.g. EKO)")
	trainSubClass := flag.String("subclass", "", "Train SubClass (e.g. CA)")
	
	email := flag.String("email", "", "Email")
	
	// Legacy context & Spam
	tab := flag.String("tab", "0", "Tab ID") 
	interval := flag.Int("interval", 1, "Interval Seconds")
	delay := flag.Int("delay", 0, "Legacy Delay")
	
	loadPath := flag.String("load", "", "Load worker config from JSON")
	warPath := flag.String("war", "", "Load war config from JSON")
	phone := flag.String("phone", "", "Active Account Phone Number")

	// Spam Checkout Mode
	spamCheckout := flag.Bool("spam-checkout", false, "Run Spam Checkout Mode")

	flag.Parse()

	if *spamCheckout {
		ui.RunSpamCheckout(*tab, *interval, *phone)
		return
	}

	if *isWorker || *loadPath != "" || *warPath != "" {
		// Run Worker Mode
		accounts, _ := config.LoadAccounts("data/accounts.json")
		var activeAccount config.Account
		
		// Find Account by Phone
		foundAcc := false
		if *phone != "" {
			for _, acc := range accounts {
				if acc.PhoneNumber == *phone {
					activeAccount = acc
					foundAcc = true
					break
				}
			}
		}
		
		// Fallback
		if !foundAcc && len(accounts) > 0 { activeAccount = accounts[0] }

		if *warPath != "" {
			ui.RunWarFromLoad(*warPath, activeAccount)
		} else if *loadPath != "" {
			ui.RunWorkerFromLoad(*loadPath)
		} else {
			cfg := flow.TaskConfig{
				Origin: *org,
				Destination: *des,
				Date: *date,
				AdultQuantity: *adult,
				InfantQuantity: *infant,
				TrainCode: *trainCode,
				TrainClass: *trainClass,
				TrainSubClass: *trainSubClass,
				Email: *email,
				WorkerName: *workerName,
				Delay: *delay,
			}
			ui.RunWorker(cfg)
		}
	} else {
		// Run Manager Mode
		ui.RunManager()
	}
}
