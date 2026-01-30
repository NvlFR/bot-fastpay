package ui

import (
	"bufio"
	"fmt"
	"io/ioutil"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"time"

	"text/tabwriter"

	"bot_kai/internal/config"
	"bot_kai/internal/flow"
	"bot_kai/pkg/utils"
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
		utils.Eco(fmt.Sprintf("\n%s=== ACCOUNT MANAGER V1013 (LOGIC FIX) ===%s\n", utils.ColorPurple, utils.ColorReset), 0)
		fmt.Println("Pilih Akun:")
		fmt.Println("")

		for i, acc := range accounts {
			fmt.Printf("%d. %s\n", i+1, acc.Username)
		}
		newIdx := len(accounts) + 1
		resetIdx := len(accounts) + 2

		fmt.Printf("%d. Tambah Akun Baru\n", newIdx)
		fmt.Printf("%d. Reset Semua Akun\n", resetIdx)

		fmt.Printf("   %sPilihan :: %s", utils.ColorYellow, utils.ColorReset)
		scanner.Scan()
		choiceStr := strings.TrimSpace(scanner.Text())
		choice, _ := strconv.Atoi(choiceStr)

		if choice == resetIdx {
			accounts = []config.Account{}
			config.SaveAccounts(accountsFile, accounts)
			// Also clear cookies
			os.Remove("active_cookie.txt")
			fmt.Println("Semua akun berhasil direset.")
			continue
		} else if choice == newIdx {
			fmt.Println("   - username:")
			scanner.Scan(); u := strings.TrimSpace(scanner.Text())
			fmt.Println("   - password:")
			scanner.Scan(); p := strings.TrimSpace(scanner.Text())
			fmt.Println("   - chatid:")
			scanner.Scan(); c := strings.TrimSpace(scanner.Text())
			
			// Auto email fallback
			e := "botolbarokah@gmail.com" 

			accounts = append(accounts, config.Account{Username: u, Password: p, Email: e, ChatID: c})
			config.SaveAccounts(accountsFile, accounts)
			fmt.Println("Akun berhasil ditambahkan!")
			continue
		} else if choice > 0 && choice <= len(accounts) {
			activeAccount = &accounts[choice-1]
			
			// Check for existing session
			cookieBytes, err := ioutil.ReadFile("active_cookie.txt")
			if err == nil && len(cookieBytes) > 0 {
				cookieStr := string(cookieBytes) // Clean newline if needed
				cookieStr = strings.TrimSpace(cookieStr)
				
				wCheck := flow.NewWorker(0, *activeAccount, flow.TaskConfig{})
				wCheck.SetCookie(cookieStr)
				
				fmt.Printf("[%s] Checking existing session... ", utils.ColorYellow)
				if err := wCheck.CheckSession(); err == nil {
					fmt.Printf("%sValid! Resuming...%s\n", utils.ColorGreen, utils.ColorReset)
					// Verify we really have the ID? CheckSession could perhaps parse it.
					// But for now, we assume if valid, we proceed.
					// We need to ensure the `active_cookie.txt` remains.
					// Break to main menu
					break
				} else {
					fmt.Printf("%sExpired/Invalid (%v). Re-login...%s\n", utils.ColorRed, err, utils.ColorReset)
				}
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
	fmt.Printf("\n%sinformasi: Anda saat ini login sebagai: %s%s\n", utils.ColorYellow, activeAccount.Username, utils.ColorReset)
	fmt.Printf("%sinformasi: Anda saat ini berada di Tab Induk%s\n", utils.ColorYellow, utils.ColorReset)

	for {
		utils.Eco(fmt.Sprintf("\n%s=== MENU UTAMA ===%s\n", utils.ColorPurple, utils.ColorReset), 0)
		fmt.Println("")
		fmt.Println("1. add new worker")
		fmt.Println("2. list worker")
		fmt.Println("3. Logout")
		fmt.Printf("   %sPilih Menu: %s", utils.ColorYellow, utils.ColorReset)
		
		scanner.Scan()
		menuChoice := strings.TrimSpace(scanner.Text())

		switch menuChoice {
		case "1":
			// ADD NEW WORKER
			fmt.Printf("\n%snama worker :: %s", utils.ColorWhite, utils.ColorYellow)
			scanner.Scan(); workerName := strings.TrimSpace(scanner.Text())

			// Load Stations
			stations, err := getStations()
			if err != nil {
				fmt.Printf("Error loading stations: %v\n", err)
				continue
			}

			// Display Stations (Table View)
			w := new(tabwriter.Writer)
			w.Init(os.Stdout, 0, 8, 2, ' ', 0)
			fmt.Fprintln(w, "Index\tID\tName\tCode")
			fmt.Fprintln(w, "-----\t--\t----\t----")
			for i, s := range stations {
				fmt.Fprintf(w, "[%d]\t%s\t%s\t%s\n", i, strconv.Itoa(i), s.Name, s.Code)
			}
			w.Flush()

			fmt.Printf("\n%sStasiun keberangkatan :: %s", utils.ColorWhite, utils.ColorYellow)
			scanner.Scan(); origin := strings.ToUpper(strings.TrimSpace(scanner.Text()))

			fmt.Printf("%sStasiun tujuan        :: %s", utils.ColorWhite, utils.ColorYellow)
			scanner.Scan(); destination := strings.ToUpper(strings.TrimSpace(scanner.Text()))

			fmt.Printf("\n%stujuan dari (%s) ke (%s)%s\n", utils.ColorWhite, origin, destination, utils.ColorReset)

			fmt.Printf("%sjumlah penumpang dewasa::: %s", utils.ColorWhite, utils.ColorYellow)
			scanner.Scan(); adultQty := strings.TrimSpace(scanner.Text())

			fmt.Printf("%sJumlah penumpang anak:: %s", utils.ColorWhite, utils.ColorYellow)
			scanner.Scan(); infantQty := strings.TrimSpace(scanner.Text())

			// Moved Email Input Here (as requested)
			fmt.Printf("%sEmail Pemesan (Default: %s) :: %s", utils.ColorWhite, activeAccount.Email, utils.ColorYellow)
			scanner.Scan(); inputEmail := strings.TrimSpace(scanner.Text())
			if inputEmail == "" { inputEmail = activeAccount.Email }

			fmt.Printf("\n%stanggal (DD/MM/YYYY) :: %s", utils.ColorWhite, utils.ColorYellow)
			scanner.Scan(); dateInput := strings.TrimSpace(scanner.Text())
			
			// H-46 Manual Train Input (Blind)
			fmt.Printf("\n%skode kereta (Transporter No, e.g. 81, 284) :: %s", utils.ColorWhite, utils.ColorYellow)
			scanner.Scan(); trainCode := strings.TrimSpace(scanner.Text())
			
			fmt.Printf("%skelas (EKO/EKS/BIS)        :: %s", utils.ColorWhite, utils.ColorYellow)
			scanner.Scan(); trainClass := strings.TrimSpace(scanner.Text())
			
			fmt.Printf("%ssubkelas (A/C/Q/H/...)     :: %s", utils.ColorWhite, utils.ColorYellow)
			scanner.Scan(); trainSubClass := strings.TrimSpace(scanner.Text())

			fmt.Println("\nlaunching for worker")
			fmt.Println("\nsetelah worker launching, tab master ini akan kembali ke menu utama")

			spawnWorkerV2(workerName, origin, destination, dateInput, adultQty, infantQty, trainCode, trainClass, trainSubClass, inputEmail)

		case "2":
			// LIST WORKER
			fmt.Println("\n=== LIST WORKER ===")
			files, _ := ioutil.ReadDir(".")
			var workers []string
			for _, f := range files {
				if strings.HasPrefix(f.Name(), "worker_") && strings.HasSuffix(f.Name(), ".json") {
					workers = append(workers, f.Name())
				}
			}
			
			if len(workers) == 0 {
				fmt.Println("No saved workers.")
			} else {
				for i, f := range workers {
					name := strings.TrimSuffix(strings.TrimPrefix(f, "worker_"), ".json")
					fmt.Printf("%d. %s\n", i+1, name)
				}
				fmt.Printf("%d. Run ALL Workers\n", len(workers)+1)
				fmt.Printf("99. Reset All (Delete All Workers)\n")
				
				fmt.Printf("   %sPilih :: %s", utils.ColorYellow, utils.ColorReset)
				scanner.Scan(); ch := strings.TrimSpace(scanner.Text())
				idx, _ := strconv.Atoi(ch)
				
				if idx == len(workers)+1 {
					// RUN ALL
					for _, f := range workers {
						spawnLoader(f)
						time.Sleep(500 * time.Millisecond)
					}
				} else if idx == 99 {
					// RESET ALL
					fmt.Printf("Are you sure? This will delete ALL saved workers! (y/n): ")
					scanner.Scan(); confirm := strings.TrimSpace(scanner.Text())
					if confirm == "y" {
						for _, f := range workers {
							os.Remove(f)
							fmt.Printf("Deleted %s\n", f)
						}
						fmt.Println("All workers reset.")
					}
				} else if idx > 0 && idx <= len(workers) {
					spawnLoader(workers[idx-1])
				}
			}
			
		case "3":
			// Logout
			os.Remove("active_cookie.txt") // Clear session
			fmt.Println("Berhasil Logout.")
			os.Exit(0)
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

