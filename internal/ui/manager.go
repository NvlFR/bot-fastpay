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
		utils.Eco(fmt.Sprintf("\n%s=== ACCOUNT MANAGER ===%s\n", utils.ColorPurple, utils.ColorReset), 0)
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

			fmt.Printf("\n%stanggal (DD/MM/YYYY) :: %s", utils.ColorWhite, utils.ColorYellow)
			scanner.Scan(); dateInput := strings.TrimSpace(scanner.Text())
			
			// Train Search & Filter Loop
			var trainCode, trainClass, trainSubClass string
			for {
				fmt.Printf("\n%skode kereta (filter, enter for all) :: %s", utils.ColorWhite, utils.ColorYellow)
				scanner.Scan(); filterCode := strings.TrimSpace(scanner.Text())
				
				// Perform Temp Search
				cookieBytes, _ := ioutil.ReadFile("active_cookie.txt")
				tempCfg := flow.TaskConfig{
					Origin: origin, Destination: destination, Date: strings.ReplaceAll(dateInput, "-", "/"),
					AdultQuantity: 1, InfantQuantity: 0, // Minimal for search
				}
				// Use active account or dummy
				tempWorker := flow.NewWorker(99, *activeAccount, tempCfg)
				tempWorker.SetCookie(string(cookieBytes))
				
				fmt.Println("\nSearching matching trains...")
				schedules, err := tempWorker.Search()
				
				var matches []map[string]interface{}
				
				if err != nil {
					fmt.Printf("Search Failed: %v\n", err)
				} else {
					// Display Matches Table
					fmt.Println("\n=== HASIL PENCARIAN ===")
					w := new(tabwriter.Writer)
					w.Init(os.Stdout, 0, 8, 2, ' ', 0)
					fmt.Fprintln(w, "No\tKereta\tKelas\tSub\tID")
					fmt.Fprintln(w, "--\t------\t-----\t---\t--")
					
					for _, s := range schedules {
						sched := s.(map[string]interface{})
						name := fmt.Sprintf("%v", sched["TRANSPORTER_NAME"])
						no := fmt.Sprintf("%v", sched["TRANSPORTER_NO"])
						
						// Filter
						if filterCode == "" || strings.Contains(strings.ToUpper(name), strings.ToUpper(filterCode)) || strings.Contains(strings.ToUpper(no), strings.ToUpper(filterCode)) {
							matches = append(matches, sched)
							// ID usually is PROP_SCHEDULE_ID in the map for booking
							idVal := sched["PROP_SCHEDULE_ID"]
							if idVal == nil { idVal = sched["ID"] } // Fallback
							fmt.Fprintf(w, "[%d]\t%s %s\t%s\t%s\t%v\n", len(matches)-1, no, name, sched["CLASS"], sched["SUBCLASS"], idVal)
						}
					}
					w.Flush()
				}
				
				if len(matches) == 0 {
					fmt.Println("Tidak ada kereta yang cocok.")
					fmt.Printf("Coba lagi atau input manual? (y/manual): ")
					scanner.Scan(); retry := strings.TrimSpace(scanner.Text())
					if retry == "manual" {
						fmt.Printf("%skode kereta :: %s", utils.ColorWhite, utils.ColorYellow)
						scanner.Scan(); trainCode = strings.TrimSpace(scanner.Text())
						fmt.Printf("%skelas (EKO/EKS) :: %s", utils.ColorWhite, utils.ColorYellow)
						scanner.Scan(); trainClass = strings.TrimSpace(scanner.Text())
						fmt.Printf("%ssubkelas :: %s", utils.ColorWhite, utils.ColorYellow)
						scanner.Scan(); trainSubClass = strings.TrimSpace(scanner.Text())
						break
					}
					// If 'y' or anything else, retry loop
					continue
				} else {
					fmt.Printf("\n%spilih index kereta :: %s", utils.ColorWhite, utils.ColorYellow)
					scanner.Scan(); idxStr := strings.TrimSpace(scanner.Text())
					idx, _ := strconv.Atoi(idxStr)
					
					if idx >= 0 && idx < len(matches) {
						sel := matches[idx]
						trainCode = fmt.Sprintf("%v", sel["TRANSPORTER_NO"])
						trainClass = fmt.Sprintf("%v", sel["CLASS"])
						trainSubClass = fmt.Sprintf("%v", sel["SUBCLASS"])
					} else {
						fmt.Println("Index invalid. Retry.")
						continue
					}
					break // Done
				}
			}

			fmt.Printf("\n%sberapa data pemesan :: %s", utils.ColorWhite, utils.ColorYellow)
			scanner.Scan(); _ = strings.TrimSpace(scanner.Text())

			fmt.Println("\nlaunching for worker")
			fmt.Println("\nsetelah worker launching, tab master ini akan kembali ke menu utama")

			spawnWorkerV2(workerName, origin, destination, dateInput, adultQty, infantQty, trainCode, trainClass, trainSubClass, activeAccount.Email)

		case "2":
			// LIST WORKER
			fmt.Println("\n=== LIST WORKER ===")
			// Logic to list running workers (check logs or pid files?)
			// For now, implementing placeholder or file-scan based listing.
			files, _ := ioutil.ReadDir(".")
			count := 0
			for _, f := range files {
				if strings.HasPrefix(f.Name(), "worker_") && strings.HasSuffix(f.Name(), ".json") {
					name := strings.TrimSuffix(strings.TrimPrefix(f.Name(), "worker_"), ".json")
					count++
					fmt.Printf("%d. %s\n", count, name)
				}
			}
			if count == 0 {
				fmt.Println("No active workers found.")
			}
			
			fmt.Println("99. Back to Menu")
			scanner.Scan()
			// Implement selection logic later to "View/Tail" log
			
		case "3":
			// Logout
			os.Remove("active_cookie.txt") // Clear session
			fmt.Println("Berhasil Logout.")
			os.Exit(0)
		}
	}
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
		// Construct arg string with quoting
		var sb strings.Builder
		for _, a := range args {
			if strings.Contains(a, " ") {
				sb.WriteString(fmt.Sprintf("\"%s\" ", a))
			} else {
				sb.WriteString(fmt.Sprintf("%s ", a))
			}
		}
		
		// Windows: start "Title" cmd /k "path" args
		fullCmd := fmt.Sprintf("start \"Worker %s\" cmd /k \"%s\" %s", name, bin, sb.String())
		cmd = exec.Command("cmd", "/C", fullCmd)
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

