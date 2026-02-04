package ui

import (
	"bot_kai/internal/config"
	"bot_kai/internal/flow"
	"bot_kai/pkg/utils"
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
	// Simplify Name Prompt to avoid conflict with Legacy PromptUniqueWorkerName
	var workerName string
	for {
		workerName = PromptName(fmt.Sprintf("\n%sMasukan Nama Worker War :: %s", utils.ColorWhite, utils.ColorYellow))
		if _, err := os.Stat(filepath.Join("plans", "war_"+workerName+".json")); err == nil {
			fmt.Printf("%sError: Worker name '%s' already exists in plans/!%s\n", utils.ColorRed, workerName, utils.ColorReset)
			continue
		}
		break
	}
	
	count := PromptIntRange("Masukan jumlah data yang akan di running: ", 1, 100)
	targetTime := PromptString("Set jam (hh:mm:ss) ex: 00:00:00 :: ")
	if targetTime == "" { targetTime = "00:00:00" }

	interval := PromptInt("Masukan Jeda Spam (ms) [Default 200] :: ")
	if interval == 0 { interval = 200 }

	stations, _ := getStations()
	var allData []config.WarData

	for i := 1; i <= count; i++ {
		fmt.Printf("\n--- DATA %d ---\n", i)
		
		var trainID string
		var filter config.TrainFilter
		mode := "FILTER"

		filter.TrainNameKeyword = strings.ToUpper(PromptString("Nama Kereta (ex: MANAHAN) :: "))
		filter.Class = strings.ToUpper(PromptStringOptional("Kelas (ex: EKSEKUTIF/E, Leave Empty to match all) :: "))
		filter.Subclass = strings.ToUpper(PromptStringOptional("Subclass (ex: AA, Leave Empty to match all) :: "))
		filter.MinTime = PromptString("Jam Min Berangkat (ex: 08:00) :: ")
		filter.MaxTime = PromptString("Jam Max Berangkat (ex: 12:00) :: ")
		filter.MinPrice = PromptInt("Harga Min (ex: 80000) :: ")
		filter.MaxPrice = PromptInt("Harga Max (ex: 1000000) :: ")
		if filter.MaxPrice == 0 { filter.MaxPrice = 9999999 }

		origin := PromptStationSelection("Stasiun Keberangkatan (Index/Code) :: ", stations)
		dest := PromptStationSelection("Stasiun Tujuan (Index/Code)        :: ", stations)
		date := PromptDateFuture("Tanggal (DD/MM/YYYY) :: ")
		name := PromptName("Nama Penumpang :: ")
		nik := PromptNIK("NIK Penumpang :: ")

		allData = append(allData, config.WarData{
			Mode:        mode,
			Filter:      filter,
			TrainID:     trainID,
			Origin:      origin,
			Destination: dest,
			Date:        date,
			Name:        name,
			NIK:         nik,
		})
	}

	warWorker := config.WarWorker{
		WorkerName: workerName,
		TargetTime: targetTime,
		SpamInterval: interval,
		Data:       allData,
	}

	filename := filepath.Join("plans", "war_" + workerName + ".json")
	config.SaveWarWorker(filename, warWorker)

	fmt.Printf("\n%s[SUCCESS] Data berhasil ditambahkan ke list: %s%s\n", utils.ColorGreen, filename, utils.ColorReset)
	PromptEnter("Klik Enter untuk me-launching worker di terminal baru...")
	
	SpawnWarWorker(filename, activeAccount.PhoneNumber)
}

// ListWarWorkers shows saved war plans
func ListWarWorkers(activeAccount *config.Account) {
	fmt.Println("\n=== LIST WORKER H-45 ===")
	files, _ := ioutil.ReadDir("plans")
	var workers []string
	for _, f := range files {
		if strings.HasPrefix(f.Name(), "war_") && strings.HasSuffix(f.Name(), ".json") {
			workers = append(workers, f.Name())
		}
	}

	if len(workers) == 0 {
		fmt.Println("No saved war workers in plans/.")
		PromptString("Enter to return...")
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
		cmd = exec.Command("cmd", "/C", "start", "WAR "+jsonFile, "cmd", "/k", bin, "-war", jsonFile, "-phone", phone)
	} else {
		cmdStr := fmt.Sprintf("'%s' -war '%s' -phone '%s'; exec bash", bin, jsonFile, phone)
		if _, err := exec.LookPath("gnome-terminal"); err == nil {
			cmd = exec.Command("gnome-terminal", "--", "bash", "-c", cmdStr)
		} else {
			cmd = exec.Command("xterm", "-e", cmdStr)
		}
	}
	cmd.Start()
	fmt.Println("[INFO] War Worker Launched in new window.")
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
	cookieBytes, _ := ioutil.ReadFile("logs/active_cookie.txt")
	if len(cookieBytes) > 0 {
		w.SetCookie(strings.TrimSpace(string(cookieBytes)))
	} else {
		fmt.Println("[WAR] No active session found. Please login from master window first.")
		return
	}
	
	// Load Stations for proper search formatting
	if err := w.LoadStations("stations.json"); err != nil {
		fmt.Printf("[WAR] Warning: Failed to load stations.json: %v\n", err)
	}

	w.RunWar(war)
}
