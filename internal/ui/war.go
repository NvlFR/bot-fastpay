package ui

import (
	"bot_kai/internal/config"
	"bot_kai/internal/flow"
	"bot_kai/pkg/utils"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
)

// AddWarWorker interacts with user to create a Multi-Data War Plan
func AddWarWorker(activeAccount *config.Account) {
	// 1. Worker Name (Filename)
	workerName := PromptUniqueWorkerName(fmt.Sprintf("\n%sMasukan Nama Worker War (File Name) :: %s", utils.ColorWhite, utils.ColorYellow))

	// 2. Global Settings
	count := PromptIntRange("Mau bikin berapa data pesanan? (ex: 3) :: ", 1, 100)
	
	interval := 1
	if count > 1 {
		interval = PromptInt("Jeda search antar data pesanan detik (ex: 3) [Default 1s] :: ")
		if interval == 0 { interval = 1 }
	}
	intervalMs := interval * 1000 // Convert to ms
	
	targetTime := PromptString("Set jam running (00:00:00) :: ")
	if targetTime == "" { targetTime = "00:00:00" }

	stations, _ := getStations()
	var allData []config.WarData

	// 3. Loop Data
	for i := 1; i <= count; i++ {
		fmt.Printf("\n--- DATA %d ---\n", i)
		label := fmt.Sprintf("data %d", i)
		
		// Trip Details
		origin := PromptStationSelection("Asal (Index/Code/City) :: ", stations)
		dest := PromptStationSelection("Tujuan (Index/Code/City) :: ", stations)
		
		trainName := strings.ToUpper(PromptString("Masukan nama kereta :: "))
		className := strings.ToUpper(PromptString("Class kereta (EKO/EKS/BIS) :: "))
		subclass := strings.ToUpper(PromptString("Subclass (ex: C, Leave Empty for all) :: "))
		
		minTime := PromptString("Jam Min Berangkat (ex: 00:00) :: ")
		maxTime := PromptString("Jam Max Berangkat (ex: 23:59) :: ")
		minPrice := PromptInt("Harga Min (ex: 0) :: ")
		maxPrice := PromptInt("Harga Max (ex: 1000000) :: ")
		if maxPrice == 0 { maxPrice = 9999999 }
		
		date := PromptDateFuture("Tanggal (DD/MM/YYYY) :: ")
		
		adult := PromptIntRange("Penumpang Dewasa (1-4) :: ", 1, 4)
		infant := PromptInt("Penumpang Bayi (0-4) :: ")
		
		// Passengers
		fmt.Printf("\nIsi %d data penumpang:\n", adult)
		var passengers []config.Passenger
		for p := 1; p <= adult; p++ {
			fmt.Printf("Penumpang %d\n", p)
			pName := PromptName("Nama: ")
			pNik := PromptNIK("NIK : ")
			passengers = append(passengers, config.Passenger{Name: pName, NIK: pNik})
		}
		
		// Construct Filter
		trainFilter := config.TrainFilter{
			TrainNameKeyword: trainName,
			Class:            className,
			Subclass:         subclass,
			MinTime:          minTime,
			MaxTime:          maxTime,
			MinPrice:         minPrice, 
			MaxPrice:         maxPrice,
		}

		allData = append(allData, config.WarData{
			Label:       label,
			Mode:        "FILTER",
			Filter:      trainFilter,
			Origin:      origin,
			Destination: dest,
			Date:        date,
			Passengers:  passengers,
			AdultCount:  adult,
			InfantCount: infant,
		})
	}

	// 4. Save
	warWorker := config.WarWorker{
		WorkerName:   workerName,
		TargetTime:   targetTime,
		SpamInterval: intervalMs,
		Data:         allData,
	}

	filename := filepath.Join("plans", "war_" + workerName + ".json")
	if err := config.SaveWarWorker(filename, warWorker); err != nil {
		fmt.Printf("Error saving: %v\n", err)
		return
	}

	fmt.Printf("\n%s[SUCCESS] Data berhasil disimpan%s\n", utils.ColorGreen, utils.ColorReset)
	
	// 5. Launch Option
	if PromptYN("Launch cmd sekarang?") {
		SpawnWarWorker(filename, activeAccount.PhoneNumber)
	}
}

// ListWarWorkers shows saved war plans
func ListWarWorkers(activeAccount *config.Account) {
	fmt.Println("\n=== LIST WORKER H-45 ===")
	files, err := ioutil.ReadDir("plans")
	if err != nil {
		fmt.Printf("[ERROR] Gagal membaca folder plans: %v\n", err)
	}
	
	// fmt.Printf("[DEBUG] Found %d files in plans/\n", len(files))
	var workers []string
	for _, f := range files {
		// fmt.Printf("[DEBUG] Check File: %s\n", f.Name())
		if strings.HasPrefix(f.Name(), "war_") && strings.HasSuffix(f.Name(), ".json") {
			workers = append(workers, f.Name())
		}
	}

	if len(workers) == 0 {
		fmt.Println("No saved war workers in plans/.")
		PromptEnter("Enter to return...")
		return
	}

	for i, f := range workers {
		name := strings.TrimSuffix(strings.TrimPrefix(f, "war_"), ".json")
		fmt.Printf("%d. %s\n", i+1, name)
	}
	fmt.Printf("99. Reset All (Delete All War Data)\n")
	fmt.Printf("C. Kembali\n")

	choice := PromptString("\nPilih Menu :: ")
	if strings.ToLower(choice) == "c" { return }

	idx, _ := strconv.Atoi(choice)
	if idx == 99 {
		if PromptYN("Are you sure? This will delete ALL war plans!") {
			for _, f := range workers { os.Remove(filepath.Join("plans", f)) }
			fmt.Println("All war files deleted.")
		}
		return
	}

	if idx > 0 && idx <= len(workers) {
		// Spawn War Worker
		SpawnWarWorker(filepath.Join("plans", workers[idx-1]), activeAccount.PhoneNumber)
	}
}

// SpawnWarWorker launches a specialized war process
func SpawnWarWorker(jsonFile string, phone string) {
    // ... (Keep existing Logic but check path)
	bin, err := os.Executable()
	if err != nil { bin = "./bot_app" }

	var cmd *exec.Cmd
	if runtime.GOOS == "windows" {
		bin = "bot_app.exe" // Force relative
		// Quote the title explicitly
		cmd = exec.Command("cmd", "/C", "start", "\"WAR "+jsonFile+"\"", "cmd", "/k", bin, "-war", jsonFile, "-phone", phone)
	} else {
		cmdStr := fmt.Sprintf("'%s' -war '%s' -phone '%s'; exec bash", bin, jsonFile, phone)
		if _, err := exec.LookPath("gnome-terminal"); err == nil {
			cmd = exec.Command("gnome-terminal", "--", "bash", "-c", cmdStr)
		} else {
			cmd = exec.Command("xterm", "-e", cmdStr)
		}
	}
	cmd.Start()
	fmt.Println("War Worker Launched.")
}

// RunWarFromLoad is called by flag -war
func RunWarFromLoad(path string, activeAccount config.Account) {
	war, err := config.LoadWarWorker(path)
	if err != nil {
		fmt.Printf("Error loading war file: %v\n", err)
		return
	}

	w := flow.NewWorker(0, activeAccount, flow.TaskConfig{})
	
	// Ensure logged in / has cookie
	sessionBytes, err := ioutil.ReadFile("logs/active_session.json")
	if err == nil && len(sessionBytes) > 0 {
		var sessionData map[string]string
		if err := json.Unmarshal(sessionBytes, &sessionData); err == nil {
			cookieStr := sessionData["cookie"]
			uaStr := sessionData["ua"]
			
			w.SetCookie(cookieStr)
			if uaStr != "" { w.UserAgent = uaStr }
		} else {
             // Fallback for transition or corruption
			fmt.Println("[WAR] Failed to parse active_session.json")
			return
		}
	} else {
		fmt.Println("[WAR] No active session found. Please login from master window first.")
		return
	}
	
	// Load Stations for proper search formatting
	if err := w.LoadStations("data/stations.json"); err != nil {
		fmt.Printf("[WAR] Warning: Failed to load data/stations.json: %v\n", err)
	}

	w.RunWar(war)
}
