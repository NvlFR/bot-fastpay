package ui

import (
	"bufio"
	"fmt"
	"io/ioutil"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"time"

	"bot_kai/internal/config"
	"bot_kai/internal/flow"
	"bot_kai/pkg/utils"
	"encoding/json"
)

var (
	accountsFile = "accounts.json"
	scanner      = bufio.NewScanner(os.Stdin)
)

func RunManager() {
	accounts, _ := config.LoadAccounts(accountsFile)
	var activeAccount *config.Account

	// 1. Account Manager Loop
	for {
		utils.Eco(fmt.Sprintf("\n%s=== ACCOUNT MANAGER V1.0 (FastPay) ===%s\n", utils.ColorPurple, utils.ColorReset), 0)
		fmt.Println("Pilih Akun:")
		fmt.Println("")

		for i, acc := range accounts {
			fmt.Printf("%d. %s\n", i+1, acc.PhoneNumber)
		}
		newIdx := len(accounts) + 1
		resetIdx := len(accounts) + 2

		fmt.Printf("%d. Tambah Akun Baru\n", newIdx)
		fmt.Printf("%d. Reset Semua Akun\n", resetIdx)

		// Validated Choice 1..resetIdx
		choice := PromptIntRange(fmt.Sprintf("   %sPilihan :: %s", utils.ColorYellow, utils.ColorReset), 1, resetIdx)

		if choice == resetIdx {
			// Confirmation
			if PromptYN("Yakin ingin mereset SEMUA akun?") {
				accounts = []config.Account{}
				config.SaveAccounts(accountsFile, accounts)
				os.Remove("logs/active_session.json")
				fmt.Println("Semua akun berhasil direset.")
			}
			continue
		} else if choice == newIdx {
			u := PromptString("   - No HP (08xxx): ")
			if !strings.HasPrefix(u, "08") || len(u) < 10 {
				// Basic validation (or improved in future)
			}
			p := PromptString("   - PIN: ")
			c := PromptStringOptional("   - ChatID Telegram (Optional): ") 
			
			// Auto email fallback
			e := "botolbarokah@gmail.com" 

			accounts = append(accounts, config.Account{PhoneNumber: u, Pin: p, Email: e, ChatID: c})
			config.SaveAccounts(accountsFile, accounts)
			fmt.Println("Akun berhasil ditambahkan!")
			continue
		} else if choice > 0 && choice <= len(accounts) {
			activeAccount = &accounts[choice-1]
			
			// Check for existing session (JSON)
			fmt.Printf("[DEBUG] Checking for saved session in logs/active_session.json...\n")
			sessionBytes, err := ioutil.ReadFile("logs/active_session.json")
			if err == nil && len(sessionBytes) > 0 {
				var sessionData map[string]string
				if err := json.Unmarshal(sessionBytes, &sessionData); err == nil {
					cookieStr := sessionData["cookie"]
					uaStr := sessionData["ua"]
					
					fmt.Printf("[DEBUG] Found Saved Session! Cookie Len: %d | UA: %s\n", len(cookieStr), uaStr[:20]+"...")
					
					wCheck := flow.NewWorker(0, *activeAccount, flow.TaskConfig{})
					wCheck.SetCookie(cookieStr)
					if uaStr != "" { wCheck.UserAgent = uaStr } // Restore Persistent UA
					
					fmt.Printf("[%s] Checking existing session... ", utils.ColorYellow)
					if err := wCheck.CheckSession(); err == nil {
						fmt.Printf("%sValid! Resuming...%s\n", utils.ColorGreen, utils.ColorReset)
						break
					} else {
						fmt.Printf("%sExpired/Invalid (%v). Re-login...%s\n", utils.ColorRed, err, utils.ColorReset)
					}
				} else {
					fmt.Printf("[DEBUG] Failed to parse session JSON: %v\n", err)
				}
			} else {
				fmt.Printf("[DEBUG] No saved session found (Err: %v, Len: %d)\n", err, len(sessionBytes))
			}

			// LOGIN LOGIC (Fallback)
			worker := flow.NewWorker(0, *activeAccount, flow.TaskConfig{})
			
			err = worker.Login()
			if err != nil {
				fmt.Printf("%sLogin Gagal: %v%s\n", utils.ColorRed, err, utils.ColorReset)
				continue
			}
			
			break // Go to Main Menu
		}
	}

	// 2. Main Menu Loop
	fmt.Printf("\n%sinformasi: Anda saat ini login sebagai: %s%s\n", utils.ColorYellow, activeAccount.PhoneNumber, utils.ColorReset)
	fmt.Printf("%sinformasi: Anda saat ini berada di Tab Induk%s\n", utils.ColorYellow, utils.ColorReset)

	for {
		utils.Eco(fmt.Sprintf("\n%s=== MENU UTAMA ===%s\n", utils.ColorPurple, utils.ColorReset), 0)
		fmt.Println("1. add new worker H-45")
		fmt.Println("2. list worker H-45")
		fmt.Println("3. Logout")
		fmt.Println("T. testing(script)")
		
		fmt.Printf("   %sPilih Menu :: %s", utils.ColorYellow, utils.ColorReset)
		
		scanner.Scan()
		choice := strings.TrimSpace(strings.ToLower(scanner.Text()))

		switch choice {
		case "1":
			AddWarWorker(activeAccount)
		case "2":
			ListWarWorkers(activeAccount)
		case "3":
			// Logout - Broadcasting Shutdown Signal
			fmt.Println("Broadcasting exit signal to all workers...")
			ioutil.WriteFile("logs/logout.lock", []byte("shutdown"), 0644)
			time.Sleep(3 * time.Second)
			os.Remove("logs/logout.lock")
			os.Remove("logs/active_session.json") // Clear session
			fmt.Println("Berhasil Logout. Tabs closed.")
			os.Exit(0)
		case "t":
			// TESTING MENU
			fmt.Println("\n=== TESTING MENU ===")
			fmt.Println("1. Scrape Schedules (CSV)")
			fmt.Println("2. Test Concurrency (POC)")
			fmt.Println("3. Legacy Regular Worker (Add)")
			fmt.Println("4. Legacy Regular Worker (List)")
			fmt.Println("C. Cancel")
			
			subChoice := PromptString("Pilih Test :: ")
			switch subChoice {
			case "1":
				// Scrape Logic from old case 4
				// ... (Keeping reuse by calling a method if refactored, or inline)
				// Inline scrape logic for now (copied from old case 4)
				fmt.Println("\n=== SCRAPE SCHEDULES (CSV) ===")
				stations, err := getStations()
				if err != nil { fmt.Printf("Error: %v\n", err); continue }
				origin := PromptStationSelection("Origin (Index/Code/City) :: ", stations)
				dest := PromptStationSelection("Destination (Index/Code/City) :: ", stations)
				startDate := PromptDateFuture("Start Date (DD/MM/YYYY) :: ")
				days := PromptIntRange("Duration (Days) [1-30] :: ", 1, 30)
				w := flow.NewWorker(0, *activeAccount, flow.TaskConfig{})
				cookieBytes, _ := ioutil.ReadFile("active_cookie.txt")
				if len(cookieBytes) > 0 { w.SetCookie(strings.TrimSpace(string(cookieBytes))) }
				if err := w.ScrapeRange(origin, dest, startDate, days); err != nil { fmt.Printf("Scrape Failed: %v\n", err) }
				PromptString("\nPress Enter...")
			case "2":
				// Concurrency from old case 5
				fmt.Println("\n=== CONCURRENCY TEST (POC) ===")
				conc := PromptIntRange("Parallel Workers (1-20) :: ", 1, 20)
				w := flow.NewWorker(0, *activeAccount, flow.TaskConfig{})
				cookieBytes, _ := ioutil.ReadFile("active_cookie.txt")
				if len(cookieBytes) > 0 { w.SetCookie(strings.TrimSpace(string(cookieBytes))) }
				w.TestConcurrency(conc)
				PromptString("\nPress Enter...")
			}
		}
	}
}

func spawnLoader(jsonFile string) {
	// Get safe binary path
	bin, err := os.Executable()
	if err != nil {
		bin = "./bot_app"
		if runtime.GOOS == "windows" { bin = "bot_app.exe" }
	}

	var cmd *exec.Cmd
	if runtime.GOOS == "windows" {
		cmd = exec.Command("cmd", "/C", "start", "Worker "+jsonFile, "cmd", "/k", bin, "-load", jsonFile)
	} else {
		cmdStr := fmt.Sprintf("'%s' -load '%s'; exec bash", bin, jsonFile)
		if _, err := exec.LookPath("gnome-terminal"); err == nil {
			cmd = exec.Command("gnome-terminal", "--", "bash", "-c", cmdStr)
		} else {
			cmd = exec.Command("xterm", "-e", cmdStr)
		}
	}
	cmd.Start()
}

func spawnWorkerV2(name, org, des, date, adult, infant, code, class, subclass, email string) {
	// Get safe binary path
	bin, err := os.Executable()
	if err != nil {
		bin = "./bot_app"
		if runtime.GOOS == "windows" { bin = "bot_app.exe" }
	}

	args := []string{
		"-worker",
		"-name", name,
		"-org", org,
		"-des", des,
		"-date", date,
		"-adult", adult,
		"-infant", infant,
		"-code", code,
		"-class", class,
		"-subclass", subclass,
		"-email", email,
	}

	var cmd *exec.Cmd

	if runtime.GOOS == "windows" {
		// Use slice for args to let Go handle clean quoting
		runArgs := []string{"/C", "start", "Worker " + name, "cmd", "/k", bin}
		runArgs = append(runArgs, args...)
		cmd = exec.Command("cmd", runArgs...)
	} else {
		// Linux: gnome-terminal or xterm
		cmdStr := fmt.Sprintf("'%s' %s; exec bash", bin, strings.Join(args, " "))
		
		if _, err := exec.LookPath("gnome-terminal"); err == nil {
			cmd = exec.Command("gnome-terminal", "--", "bash", "-c", cmdStr)
		} else {
			cmd = exec.Command("xterm", "-e", cmdStr)
		}
	}

	err = cmd.Start()
	if err != nil {
		fmt.Printf("Failed to spawn worker: %v\n", err)
	}
}

// Deprecated: spawnWorker (Old)
func spawnWorker(tab, delay, email string) {
    // ... kept for reference or removed
}

