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
			fmt.Println("1. Spam Check Out (Interactive)")
			fmt.Println("2. V6.0 Hybrid Spam (MASTER BROWSER)")
			fmt.Println("3. List Data")
			fmt.Println("4. Logout")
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
			case "1": PromptSpamCheckout(activeAccount)
			case "2": promptHybridSpam(activeAccount.PhoneNumber)
			case "3": ListWarWorkers(activeAccount)
			case "4": handleLogout()
			}
		} else {
			switch choice {
			case "1": AddWarWorker(activeAccount)
			case "2": ListWarWorkers(activeAccount)
			case "3": PromptSpamCheckout(activeAccount)
			case "4": handleLogout()
			}
		}
	}
}

func promptHybridSpam(phone string) {
	fmt.Println("\n--- V6.0 HYBRID SPAM CONFIG ---")
	fmt.Println("1. Input Manual (Interactive)")
	fmt.Println("2. Load Bulk Config (data/bulk_spam.json)")
	
	choice := promptManual("Pilih :: ")
	
	headlessStr := promptManual("Visual Mode (on/off) [Default: off] :: ")
	headless := true
	if strings.ToLower(headlessStr) == "on" { headless = false }

	var targets []config.BulkSpamTarget

	if choice == "2" {
		var err error
		targets, err = config.LoadBulkSpam("data/bulk_spam.json")
		if err != nil {
			fmt.Printf("[ERROR] Failed to load data/bulk_spam.json: %v\n", err)
			return
		}
	} else {
		t := promptManualTarget()
		if t.Origin != "" { targets = append(targets, t) }
	}

	if len(targets) > 0 {
		RunHybridSpam(targets, headless, phone)
	}
}

func promptManualTarget() config.BulkSpamTarget {
	fmt.Println("\n[INFO] Manual Input for Hybrid Spam")
	origin := promptManual("Stasiun Asal (Code) :: ")
	dest := promptManual("Stasiun Tujuan (Code) :: ")
	date := promptManual("Tanggal (DD/MM/YYYY) :: ")
	code := promptManual("Kode/Nama Kereta :: ")
	class := promptManual("Kelas (EKO/EKS/BIS) :: ")
	
	return config.BulkSpamTarget{
		Origin: origin, Destination: dest, Date: date,
		TrainCode: code, TrainClass: class,
		Adults: 1,
	}
}

func promptManual(label string) string {
	fmt.Print(label)
	InputScanner.Scan()
	return strings.TrimSpace(InputScanner.Text())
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
	SpawnTab("Worker "+jsonFile, []string{"-load", jsonFile})
}

func SpawnTab(title string, args []string) {
	bin, err := os.Executable()
	if err != nil {
		bin = "bot_app.exe"
	}

	if runtime.GOOS == "windows" {
		// Proper START command syntax in Go for Windows:
		// cmd /C start "TITLE WITH SPACE" cmd /k "ABS_PATH_TO_EXE" args...
		// 1. Title must have a space or be explicitly quoted to be seen as a title.
		// 2. We use 'cmd /k' so the window stays open for the user to see results/errors.
		runArgs := []string{"/C", "start", "FastPay " + title, "cmd", "/k", bin}
		runArgs = append(runArgs, args...)
		
		fmt.Printf("[DEBUG] Windows Spawn: cmd %s\n", strings.Join(runArgs, " "))
		
		cmd := exec.Command("cmd", runArgs...)
		
		// CRITICAL: Preserve current working directory for the child process
		if cwd, err := os.Getwd(); err == nil {
			cmd.Dir = cwd
		}
		
		cmd.Start()
	} else {
		// Linux: gnome-terminal or xterm
		cmdStr := fmt.Sprintf("'%s' %s; exec bash", bin, strings.Join(args, " "))
		var cmd *exec.Cmd
		if _, err := exec.LookPath("gnome-terminal"); err == nil {
			cmd = exec.Command("gnome-terminal", "--", "bash", "-c", cmdStr)
		} else {
			cmd = exec.Command("xterm", "-e", cmdStr)
		}
		cmd.Start()
	}
}

func spawnWorkerV2(name, org, des, date, adult, infant, code, class, subclass, email string) {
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

	SpawnTab("Worker "+name, args)
}

func PromptSpamCheckout(acc *config.Account) {
	fmt.Println("\n--- SETUP SPAM CHECKOUT ---")
	tab := PromptString("ID Tab (e.g. 1): ")
	interval := PromptIntRange("Interval (detik) [1-60]: ", 1, 60)
	
	SpawnSpamCheckout(tab, interval, acc.PhoneNumber)
}

func SpawnSpamCheckout(tab string, interval int, phone string) {
	args := []string{
		"-spam-checkout",
		"-tab", tab,
		"-interval", fmt.Sprintf("%d", interval),
		"-phone", phone,
	}

	SpawnTab("Spam Tab "+tab, args)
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


