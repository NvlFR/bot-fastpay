package ui

import (
	"fmt"
	"io/ioutil"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"

	"bot_kai/internal/config"
	"bot_kai/internal/flow"
	"bot_kai/pkg/utils"
)

// AddWarWorker interacts with user to create a Multi-Data War Plan
func AddWarWorker() {
	workerName := PromptUniqueWorkerName(fmt.Sprintf("\n%sMasukan Nama Worker War :: %s", utils.ColorWhite, utils.ColorYellow))
	
	count := PromptIntRange("Masukan jumlah data yang akan di running: ", 1, 100)
	targetTime := PromptString("Set jam (hh:mm:ss) ex: 00:00:00 :: ")
	if targetTime == "" { targetTime = "00:00:00" }

	stations, _ := getStations()
	var allData []config.WarData

	for i := 1; i <= count; i++ {
		fmt.Printf("\n--- DATA %d ---\n", i)
		trainID := PromptString("Kereta ID (ex: 5944563) :: ")
		origin := PromptStationSelection("Stasiun Keberangkatan (Index/Code) :: ", stations)
		dest := PromptStationSelection("Stasiun Tujuan (Index/Code)        :: ", stations)
		date := PromptDateFuture("Tanggal (DD/MM/YYYY) :: ")
		name := PromptString("Nama Penumpang :: ")
		nik := PromptString("NIK Penumpang :: ")

		allData = append(allData, config.WarData{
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
		Data:       allData,
	}

	filename := "war_" + workerName + ".json"
	config.SaveWarWorker(filename, warWorker)

	fmt.Printf("\n%s[SUCCESS] Data berhasil ditambahkan ke list: %s%s\n", utils.ColorGreen, filename, utils.ColorReset)
	PromptString("Klik Enter untuk kembali ke menu...")
}

// ListWarWorkers shows saved war plans
func ListWarWorkers(activeAccount *config.Account) {
	fmt.Println("\n=== LIST WORKER H-45 ===")
	files, _ := ioutil.ReadDir(".")
	var workers []string
	for _, f := range files {
		if strings.HasPrefix(f.Name(), "war_") && strings.HasSuffix(f.Name(), ".json") {
			workers = append(workers, f.Name())
		}
	}

	if len(workers) == 0 {
		fmt.Println("No saved war workers.")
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
			for _, f := range workers { os.Remove(f) }
			fmt.Println("All war files deleted.")
		}
		return
	}

	if idx > 0 && idx <= len(workers) {
		// Spawn War Worker in New Terminal
		SpawnWarWorker(workers[idx-1])
	}
}

// SpawnWarWorker launches a specialized war process
func SpawnWarWorker(jsonFile string) {
	bin, err := os.Executable()
	if err != nil { bin = "./bot_app" }

	var cmd *exec.Cmd
	if runtime.GOOS == "windows" {
		cmd = exec.Command("cmd", "/C", "start", "WAR "+jsonFile, "cmd", "/k", bin, "-war", jsonFile)
	} else {
		cmdStr := fmt.Sprintf("'%s' -war '%s'; exec bash", bin, jsonFile)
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
	cookieBytes, _ := ioutil.ReadFile("active_cookie.txt")
	if len(cookieBytes) > 0 {
		w.SetCookie(strings.TrimSpace(string(cookieBytes)))
	} else {
		fmt.Println("[WAR] No active session found. Please login from master window first.")
		return
	}

	w.RunWar(war)
}
