package main

import (
	"bot_kai/internal/config"
	"bot_kai/internal/flow"
	"bot_kai/pkg/utils"
	"fmt"
	"time"
)

func main() {
	utils.Eco(fmt.Sprintf("\n%s=== TELEGRAM NOTIFICATION TEST ===%s\n", utils.ColorPurple, utils.ColorReset), 0)

	// Load Accounts
	accounts, _ := config.LoadAccounts("accounts.json")
	if len(accounts) == 0 {
		fmt.Println("No accounts found in accounts.json")
		return
	}

	// Select Account
	var selectedAccount config.Account
	found := false
	
	fmt.Println("Available Accounts:")
	for i, acc := range accounts {
		status := "No ChatID ❌"
		if acc.ChatID != "" { status = "Ready ✅" }
		fmt.Printf("%d. %s (%s)\n", i+1, acc.PhoneNumber, status)
		
		if !found && acc.ChatID != "" {
			selectedAccount = acc
			found = true
		}
	}

	if !found {
		fmt.Println("\n[ERROR] No account has a ChatID set! Please add ChatID first via Manager.")
		return
	}

	fmt.Printf("\nUsing Account: %s (ChatID: %s)\n", selectedAccount.PhoneNumber, selectedAccount.ChatID)
	
	// Create Dummy Worker
	w := flow.NewWorker(0, selectedAccount, flow.TaskConfig{})
	
	tStr := time.Now().Format("2006-01-02 15:04:05")
	msg := fmt.Sprintf("🔔 *TEST NOTIFIKASI BOT*\n\nHalo %s!\nJika pesan ini masuk, berarti Bot sudah connect ke Telegram kamu.\n\nTime: %s", selectedAccount.PhoneNumber, tStr)
	
	fmt.Print("Sending message... ")
	w.SendTelegram(msg)
	fmt.Println("DONE!")
	fmt.Println("Check your Telegram now.")
}
