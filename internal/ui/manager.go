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
	accountsFile = "data/accounts.json"
	InputScanner = bufio.NewScanner(os.Stdin)
)

func RunManager(liteMode bool) {
	accounts, _ := config.LoadAccounts(accountsFile)
	var activeAccount *config.Account

	// 1. Account Manager Loop
	for {
		utils.Eco(fmt.Sprintf("\n%s=== ACCOUNT MANAGER V3.0 (FastPay) ===%s\n", utils.ColorPurple, utils.ColorReset), 0)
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
			
			// 1.1 Check for existing session (JSON)
			sessionBytes, err := ioutil.ReadFile("logs/active_session.json")
			if err == nil && len(sessionBytes) > 0 {
				var sessionData map[string]string
				if err := json.Unmarshal(sessionBytes, &sessionData); err == nil {
					cookieStr := sessionData["cookie"]
					uaStr := sessionData["ua"]
					
					wCheck := flow.NewWorker(0, *activeAccount, flow.TaskConfig{})
					wCheck.SetCookie(cookieStr)
					if uaStr != "" { wCheck.UserAgent = uaStr }
					
					fmt.Printf("[%s] Checking existing session... ", utils.ColorYellow)
					if err := wCheck.CheckSession(); err == nil {
						fmt.Printf("%sValid! Resuming...%s\n", utils.ColorGreen, utils.ColorReset)
						break
					} else {
						fmt.Printf("%sExpired/Invalid. Re-login...%s\n", utils.ColorRed, utils.ColorReset)
					}
				}
			}

			// 1.2 Session Validation / Login Fallback
			fmt.Printf("[%s] Pilih Metode Login:%s\n", utils.ColorYellow, utils.ColorReset)
			fmt.Println("1. Lanjutkan Login (Manual/OTP)")
			fmt.Println("2. Import Browser Session (Skip OTP)")
			
			loginMethod := PromptIntRange("   Pilihan :: ", 1, 2)
			
			if loginMethod == 2 {
				PromptImportSession(activeAccount)
				sessionBytes, _ := ioutil.ReadFile("logs/active_session.json")
				if len(sessionBytes) > 0 {
					fmt.Println("Session imported successfully.")
					break
				}
				continue
			}

			// LOGIN LOGIC (Pake OTP)
			worker := flow.NewWorker(0, *activeAccount, flow.TaskConfig{})
			err = worker.Login()
			if err != nil {
				fmt.Printf("%sLogin Gagal: %v%s\n", utils.ColorRed, err, utils.ColorReset)
				continue
			}
			break 
		}
	}

	// 2. Main Menu Loop
	fmt.Printf("\n%sinformasi: Anda saat ini login sebagai: %s%s\n", utils.ColorYellow, activeAccount.PhoneNumber, utils.ColorReset)
	fmt.Printf("%sinformasi: Anda saat ini berada di Tab Induk%s\n", utils.ColorYellow, utils.ColorReset)

	for {
		utils.Eco(fmt.Sprintf("\n%s=== MENU UTAMA %s===%s\n", utils.ColorPurple, (func()string{if liteMode{return "(SPAM EDITION) "};return ""})(), utils.ColorReset), 0)
		
		if liteMode {
			fmt.Println("1. Spam Check Out")
			fmt.Println("2. Logout")
			fmt.Printf("   %sPilih Menu :: %s", utils.ColorYellow, utils.ColorReset)
		} else {
			fmt.Println("1. add new worker H-45")
			fmt.Println("2. list worker H-45")
			fmt.Println("3. Spam Check Out")
			fmt.Println("4. Logout")
			fmt.Printf("   %sPilih Menu :: %s", utils.ColorYellow, utils.ColorReset)
		}
		
		InputScanner.Scan()
		choice := strings.TrimSpace(strings.ToLower(InputScanner.Text()))

		if liteMode {
			switch choice {
			case "1":
				PromptSpamCheckout(activeAccount)
			case "2":
				handleLogout()
			}
		} else {
			switch choice {
			case "1":
				AddWarWorker(activeAccount)
			case "2":
				ListWarWorkers(activeAccount)
			case "3":
				PromptSpamCheckout(activeAccount)
			case "4":
				handleLogout()
			}
		}
	}
}

func handleLogout() {
	// Logout - Broadcasting Shutdown Signal
	fmt.Println("Broadcasting exit signal to all workers...")
	ioutil.WriteFile("logs/logout.lock", []byte("shutdown"), 0644)
	time.Sleep(2 * time.Second)
	os.Remove("logs/logout.lock")
	os.Remove("logs/active_session.json")
	fmt.Println("Berhasil Logout. Semua tab akan tertutup.")
	os.Exit(0)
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
		// FORCE relative path to avoid "UNC Path" issues on weird drives
		bin = "bot_app.exe"
		
		// Use slice for args to let Go handle clean quoting
		// Quote the title explicitly for START
		runArgs := []string{"/C", "start", "\"Worker " + name + "\"", "cmd", "/k", bin}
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

func PromptSpamCheckout(acc *config.Account) {
	fmt.Println("\n--- SETUP SPAM CHECKOUT ---")
	tab := PromptString("ID Tab (e.g. 1): ")
	interval := PromptIntRange("Interval (detik) [1-60]: ", 1, 60)
	
	SpawnSpamCheckout(tab, interval, acc.PhoneNumber)
}

func SpawnSpamCheckout(tab string, interval int, phone string) {
	bin, err := os.Executable()
	if err != nil {
		bin = "./bot_app"
		if runtime.GOOS == "windows" { bin = "bot_app.exe" }
	}

	args := []string{
		"-spam-checkout",
		"-tab", tab,
		"-interval", fmt.Sprintf("%d", interval),
		"-phone", phone,
	}

	var cmd *exec.Cmd
	if runtime.GOOS == "windows" {
		bin = "bot_app.exe" // Force relative
		runArgs := []string{"/C", "start", "\"Spam-" + tab + "\"", "cmd", "/k", bin}
		runArgs = append(runArgs, args...)
		cmd = exec.Command("cmd", runArgs...)
	} else {
		cmdStr := fmt.Sprintf("'%s' %s; exec bash", bin, strings.Join(args, " "))
		if _, err := exec.LookPath("gnome-terminal"); err == nil {
			cmd = exec.Command("gnome-terminal", "--", "bash", "-c", cmdStr)
		} else {
			cmd = exec.Command("xterm", "-e", cmdStr)
		}
	}
	cmd.Start()
	fmt.Printf("[INFO] Tab %s launched.\n", tab)
}
func PromptImportSession(acc *config.Account) {
	fmt.Println("\n--- IMPORT BROWSER SESSION ---")
	fmt.Println("1. Buka browser, Login ke Loket2 Fastpay.")
	fmt.Println("2. Buka DevTools (F12) -> Network -> Refresh.")
	fmt.Println("3. Cari request ke 'loket2-fastpay.bmsecure.id'.")
	fmt.Println("4. Copy 'Cookie' header.")
	fmt.Println("5. Copy 'User-Agent' header.")
	fmt.Println("")

	cookie := PromptString("Paste Cookie     :: ")
	ua := PromptString("Paste User-Agent :: ")

	if cookie == "" || ua == "" {
		fmt.Println("[FAIL] Data tidak boleh kosong.")
		return
	}

	SaveImportedSession(cookie, ua)
	fmt.Println("\n[SUCCESS] Session saved to logs/active_session.json")

	// Verify with Bridge
	fmt.Print("Verifying session (Bridging)... ")
	w := flow.NewWorker(0, config.Account{}, flow.TaskConfig{})
	w.UserAgent = ua
	w.SetCookie(cookie)

	if err := w.BridgeLogin(); err != nil {
		fmt.Printf("\n%s[WARN] Bridge Verification Failed: %v%s\n", utils.ColorRed, err, utils.ColorReset)
		fmt.Println("Pastikan User-Agent dan Cookie yang anda masukkan benar.")
	} else {
		fmt.Printf("%s[OK] Bridge Successful!%s\n", utils.ColorGreen, utils.ColorReset)
	}
	PromptEnter("\nSelesai. Enter untuk kembali ke menu...")
}

func SaveImportedSession(cookie, ua string) {
	sessionData := map[string]string{
		"cookie": cookie,
		"ua":     ua,
	}
	bytes, _ := json.MarshalIndent(sessionData, "", "  ")
	ioutil.WriteFile("logs/active_session.json", bytes, 0644)
}


