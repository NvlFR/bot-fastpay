package main

import (
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"time"
)

func main() {
	fmt.Println("=== WINDOWS KILL TEST ===")
	pid := os.Getpid()
	ppid := os.Getppid()
	
	fmt.Printf("My PID: %d\n", pid)
	fmt.Printf("Parent PID (Shell): %d\n", ppid)
	fmt.Println("This window should CLOSE in 3 seconds...")
	
	time.Sleep(3 * time.Second)
	
	fmt.Println("Attempting to kill Parent...")
	
	if runtime.GOOS == "windows" {
		// Method 1: Taskkill
		cmd := exec.Command("taskkill", "/F", "/PID", fmt.Sprintf("%d", ppid))
		out, err := cmd.CombinedOutput()
		if err != nil {
			fmt.Printf("[FAIL] Taskkill Error: %v\nOutput: %s\n", err, out)
		} else {
			fmt.Println("[SUCCESS] Taskkill executed.")
		}
	} else {
		// Linux fallback
		cmd := exec.Command("kill", "-9", fmt.Sprintf("%d", ppid))
		cmd.Run()
	}
	
	// Keep alive briefly to show error if any
	time.Sleep(2 * time.Second)
	fmt.Println("If you see this, the parent did NOT die.")
}
