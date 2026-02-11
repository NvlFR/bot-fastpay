package ui

import (
	"bot_kai/internal/config"
	"bot_kai/internal/flow"
	"bot_kai/pkg/utils"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"os"
	"sort"
	"text/tabwriter"
	"time"
)

// RunSpamCheckout implements the interactive "Spam Check Out" flow
func RunSpamCheckout(tabNum string, interval int, phone string) {
	fmt.Printf("\n%s=== SPAM CHECKOUT (TAB %s) ===%s\n", utils.ColorPurple, tabNum, utils.ColorReset)
	fmt.Printf("Initial Interval: %ds\n", interval)

	accounts, _ := config.LoadAccounts("data/accounts.json")
	var activeAccount config.Account
	for _, acc := range accounts {
		if acc.PhoneNumber == phone {
			activeAccount = acc
			break
		}
	}
	if activeAccount.PhoneNumber == "" {
		fmt.Printf("[ERROR] Account %s not found in data/accounts.json.\n", phone)
		activeAccount = config.Account{PhoneNumber: phone}
	}

	w := flow.NewWorker(0, activeAccount, flow.TaskConfig{})
	
	sessionBytes, err := ioutil.ReadFile("logs/active_session.json")
	if err == nil && len(sessionBytes) > 0 {
		var sessionData map[string]string
		if err := json.Unmarshal(sessionBytes, &sessionData); err == nil {
			w.SetCookie(sessionData["cookie"])
			if sessionData["ua"] != "" { w.UserAgent = sessionData["ua"] }
		}
	}

	fmt.Print("Initializing Session (Bridge)... ")
	if err := w.BridgeLogin(); err != nil {
		fmt.Printf("%sBridge Failed (%v).%s Attempting Full Login...\n", utils.ColorRed, err, utils.ColorReset)
		if err := w.Login(); err != nil {
			fmt.Printf("[FAIL] Login failed: %v.\n", err)
			return 
		}
		if err := w.BridgeLogin(); err != nil {
			fmt.Printf("[FAIL] Re-Bridge failed: %v\n", err)
			return
		}
	}
	fmt.Printf("%sValid!%s\n", utils.ColorGreen, utils.ColorReset)

	w.LoadStations("data/stations.json") 
	var stationList []Station
	for code, name := range w.Stations {
		stationList = append(stationList, Station{Code: code, Name: name, City: name})
	}
	sort.Slice(stationList, func(i, j int) bool { return stationList[i].Code < stationList[j].Code })

	fmt.Println("\n--- INPUT PERJALANAN ---")
	printStationTable(stationList)
	
	origin := PromptStationSelection("Stasiun Keberangkatan (Code/City) :: ", stationList)
	dest := PromptStationSelection("Stasiun Tujuan (Code/City)        :: ", stationList)
	date := PromptDateFuture("Tanggal (DD/MM/YYYY) :: ")
	adult := PromptIntRange("Penumpang Dewasa (1-4) :: ", 1, 4)
	infant := PromptInt("Penumpang Bayi (0-4) :: ")

	fmt.Println("\n[INFO] Mencari Kereta...")
	w.Config = flow.TaskConfig{
		Origin: origin, Destination: dest, Date: date, AdultQuantity: adult, InfantQuantity: infant,
	}
	
	var schedules []interface{}
	for retry := 0; retry < 3; retry++ {
		schedules, err = w.Search()
		if err == nil { break }
		fmt.Printf("[WARN] Search Attempt %d Failed: %v\n", retry+1, err)
		time.Sleep(2 * time.Second)
	}
	
	if len(schedules) == 0 {
		fmt.Printf("[ERROR] No trains found or search failed.\n")
		return
	}

	fmt.Println("\n--- PILIH KERETA ---")
	wTab := tabwriter.NewWriter(os.Stdout, 0, 0, 1, ' ', 0)
	fmt.Fprintln(wTab, "No\t| Nama Kereta\t| Kelas/Sub\t| Jam\t| Harga\t| Sisa\t| ID")
	fmt.Fprintln(wTab, "---\t| -----------\t| ---------\t| ---\t| -----\t| ----\t| --")

	var validSchedules []map[string]interface{}
	for i, s := range schedules {
		item, ok := s.(map[string]interface{})
		if !ok { continue }
		tName := fmt.Sprintf("%v", item["train_name"])
		tClass := fmt.Sprintf("%v", item["class"])
		tSub := fmt.Sprintf("%v", item["subclass"])
		tTime := fmt.Sprintf("%v", item["dep_time"])
		tPrice := fmt.Sprintf("%v", item["price"])
		tID := fmt.Sprintf("%v", item["train_no"])
		tQuota := fmt.Sprintf("%v", item["quota"])

		isAvailable := true
		if v, ok := item["available"].(bool); ok {
			isAvailable = v
		}

		classInfo := fmt.Sprintf("%s (%s)", tClass, tSub)
		if !isAvailable {
			classInfo = fmt.Sprintf("%s %s[SOLD OUT]%s", classInfo, utils.ColorRed, utils.ColorReset)
		}

		fmt.Fprintf(wTab, "%d\t| %s\t| %s\t| %s\t| %s\t| %s\t| %s\n", i+1, tName, classInfo, tTime, tPrice, tQuota, tID)
		validSchedules = append(validSchedules, item)
	}
	wTab.Flush()
	
	choiceIdx := PromptIntRange(fmt.Sprintf("\nPilih Nomor Kereta (1-%d) :: ", len(validSchedules)), 1, len(validSchedules))
	selectedTrain := validSchedules[choiceIdx-1]
	
	// LOCK BY IDENTITY (Stable) instead of ID (Dynamic)
	targetName := fmt.Sprintf("%v", selectedTrain["train_name"])
	targetTime := fmt.Sprintf("%v", selectedTrain["dep_time"])
	targetClass := fmt.Sprintf("%v", selectedTrain["class"])
	targetSub := fmt.Sprintf("%v", selectedTrain["subclass"])
	
	fmt.Printf("\n[TARGET LOCK] %s - %s (%s %s)\n", targetName, targetTime, targetClass, targetSub)

	fmt.Println("\n--- INPUT PENUMPANG ---")
	var passengers []flow.Passenger
	for i := 1; i <= adult; i++ {
		fmt.Printf("Penumpang %d\n", i)
		name := PromptName("Nama: ")
		nik := PromptNIK("NIK : ")
		passengers = append(passengers, flow.Passenger{Name: name, Identity: nik})
	}
	
	paxData := flow.PassengerData{
		Adults: passengers,
		CallerPhone: utils.RandomPhone(),
	}

	fmt.Printf("\n%s=== MEMULAI SPAM CHECKOUT ===%s\n", utils.ColorGreen, utils.ColorReset)
	fmt.Printf("Target: %s (%s)\nInterval: %d detik\n", targetName, targetTime, interval)

	intervalMs := time.Duration(interval) * time.Second
	for {
		fmt.Printf("[%s] Checking Availability...", time.Now().Format("15:04:05"))
		schedules, err := w.Search()
		if err != nil {
			fmt.Printf(" [Error: %v] Retrying...\n", err)
			time.Sleep(intervalMs)
			continue
		}
		
		found := false
		currentID := ""
		currentQuota := "0"
		
		for _, s := range schedules {
			item := s.(map[string]interface{})
			// Match by Identity
			mName := fmt.Sprintf("%v", item["train_name"])
			mTime := fmt.Sprintf("%v", item["dep_time"])
			mClass := fmt.Sprintf("%v", item["class"])
			mSub := fmt.Sprintf("%v", item["subclass"])

			if mName == targetName && mTime == targetTime && mClass == targetClass && mSub == targetSub {
				found = true
				currentID = fmt.Sprintf("%v", item["train_no"])
				currentQuota = fmt.Sprintf("%v", item["quota"])
				break
			}
		}
		
		if !found {
			fmt.Println(" [Habis] Retrying...")
			time.Sleep(intervalMs)
			continue
		}
		
		if currentQuota == "0" {
			fmt.Println(" [Habis (Sisa 0)] Retrying...")
			time.Sleep(intervalMs)
			continue
		}

		fmt.Printf(" [Sisa: %s] ", currentQuota)
		fmt.Printf(" %sAVAILABLE!%s Booking (ID: %s)...\n", utils.ColorGreen, utils.ColorReset, currentID)
		
		bookingPage, err := w.SelectTrain(currentID)
		if err != nil {
			fmt.Printf("[FAIL] SelectTrain: %v. Retrying...\n", err)
			time.Sleep(intervalMs)
			continue
		}
		
		code, err := w.Book(bookingPage, paxData, flow.WarContext{
			WorkerName: "Spam-" + tabNum,
			TrainName:  targetName,
			IsWar:      true,
		})
		if err != nil {
			fmt.Printf("[FAIL] Booking: %v. Retrying...\n", err)
		} else {
			fmt.Printf("\n%s[SUCCESS] BOOKING BERHASIL! CODE: %s%s\n", utils.ColorGreen, code, utils.ColorReset)
			// Notification is now handled inside Book()
			PromptEnter("Selesai. Enter untuk keluar...")
			return
		}
		time.Sleep(intervalMs)
	}
}

func printStationTable(stations []Station) {
	fmt.Println("\nList Stasiun:")
	cols := 2
	rows := (len(stations) + cols - 1) / cols
	for r := 0; r < rows; r++ {
		for c := 0; c < cols; c++ {
			idx := r + c*rows
			if idx < len(stations) {
				s := stations[idx]
				name := s.Name
				if len(name) > 18 { name = name[:18] }
				fmt.Printf("%-5s - %-18s   ", s.Code, name)
			}
		}
		fmt.Println("")
	}
}
