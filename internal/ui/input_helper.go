package ui

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"bot_kai/pkg/utils"
)

// Global scanner for shared use?
// Or better to create a new one to ensure clean buffer?
// Since we are single threaded UI mostly, global is fine but let's be safe.
var inputScanner *bufio.Scanner

func getScanner() *bufio.Scanner {
	if inputScanner == nil {
		inputScanner = bufio.NewScanner(os.Stdin)
	}
	return inputScanner
}

// PromptString asks for a string and ensures it is NOT empty
func PromptString(label string) string {
	for {
		fmt.Printf("%s%s", utils.ColorWhite, label)
		s := getScanner()
		s.Scan()
		val := strings.TrimSpace(s.Text())
		
		if val != "" {
			return val
		}
		fmt.Printf("%sError: Input tidak boleh kosong! Silakan ulangi.%s\n", utils.ColorRed, utils.ColorReset)
	}
}

// PromptStringOptional asks for a string but allows empty
func PromptStringOptional(label string) string {
	fmt.Printf("%s%s", utils.ColorWhite, label)
	s := getScanner()
	s.Scan()
	return strings.TrimSpace(s.Text())
}

// PromptEnter waits for user to press Enter
func PromptEnter(label string) {
	fmt.Printf("%s%s", utils.ColorWhite, label)
	s := getScanner()
	s.Scan()
}

// PromptInt asks for a number
func PromptInt(label string) int {
	for {
		fmt.Printf("%s%s", utils.ColorWhite, label)
		s := getScanner()
		s.Scan()
		valStr := strings.TrimSpace(s.Text())
		
		val, err := strconv.Atoi(valStr)
		if err == nil {
			return val
		}
		fmt.Printf("%sError: Input harus berupa angka! Silakan ulangi.%s\n", utils.ColorRed, utils.ColorReset)
	}
}

// PromptIntRange asks for a number within [min, max]
func PromptIntRange(label string, min, max int) int {
	for {
		val := PromptInt(label)
		if val >= min && val <= max {
			return val
		}
		fmt.Printf("%sError: Pilihan harus antara %d sampai %d.%s\n", utils.ColorRed, min, max, utils.ColorReset)
	}
}

// PromptDate asks for DD/MM/YYYY
func PromptDate(label string) string {
	for {
		val := PromptString(label)
		_, err := time.Parse("02/01/2006", val)
		if err == nil {
			return val
		}
		fmt.Printf("%sError: Format tanggal salah! Gunakan DD/MM/YYYY (contoh: 30/01/2026).%s\n", utils.ColorRed, utils.ColorReset)
	}
}

// PromptDateFuture asks for DD/MM/YYYY and ensures it is NOT in the past
func PromptDateFuture(label string) string {
	for {
		val := PromptDate(label)
		t, _ := time.Parse("02/01/2006", val) // PromptDate guarantees format
		
		now := time.Now()
		today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
		
		if t.Before(today) {
			fmt.Printf("%sError: Tanggal %s sudah lewat! Masukan tanggal hari ini atau masa depan.%s\n", utils.ColorRed, val, utils.ColorReset)
			continue
		}
		return val
	}
}

// PromptUniqueWorkerName ensures no worker with this name exists in plans/ directory
func PromptUniqueWorkerName(label string) string {
	for {
		name := PromptString(label)
		filename := filepath.Join("plans", fmt.Sprintf("worker_%s.json", name))
		
		if _, err := os.Stat(filename); err == nil {
			fmt.Printf("%sError: Worker dengan nama '%s' sudah ada di folder plans/! Gunakan nama lain.%s\n", utils.ColorRed, name, utils.ColorReset)
			continue
		}
		return name
	}
}

// PromptStationSelection accepts Index (Integer) OR Station Code (String, Case Insensitive)
func PromptStationSelection(label string, stations []Station) string {
	maxIdx := len(stations) - 1
	for {
		fmt.Printf("%s%s", utils.ColorWhite, label)
		s := getScanner()
		s.Scan()
		input := strings.TrimSpace(s.Text())
		
		if input == "" {
			fmt.Printf("%sError: Input tidak boleh kosong!%s\n", utils.ColorRed, utils.ColorReset)
			continue
		}

		// 1. Try Parse as Index
		idx, err := strconv.Atoi(input)
		if err == nil {
			// It is a number, check range
			if idx >= 0 && idx <= maxIdx {
				return stations[idx].Code
			}
			fmt.Printf("%sError: Index tidak valid! Masukan 0 - %d.%s\n", utils.ColorRed, maxIdx, utils.ColorReset)
			continue
		}

		// 2. Try Parse as Code (String)
		inputUpper := strings.ToUpper(input)
		found := false
		var validCode string
		for _, station := range stations {
			if strings.EqualFold(station.Code, inputUpper) {
				validCode = station.Code
				found = true
				break
			}
		}

		if found {
			return validCode
		}

		// 3. Failed
		fmt.Printf("%sError: Kode ATAU Index salah! Masukan angka index (e.g. 0) ATAU Kode Stasiun (e.g. GMR).%s\n", utils.ColorRed, utils.ColorReset)
	}
}

// PromptName ensures input has no numbers and reasonable length
func PromptName(label string) string {
	for {
		val := PromptString(label)
		if len(val) < 2 {
			fmt.Printf("%sError: Nama terlalu pendek! Minimal 2 karakter.%s\n", utils.ColorRed, utils.ColorReset)
			continue
		}
		// Check for digits
		if strings.ContainsAny(val, "0123456789") {
			fmt.Printf("%sError: Nama tidak boleh mengandung angka!%s\n", utils.ColorRed, utils.ColorReset)
			continue
		}
		// Strictly, maybe check for symbols too, but "digits" is the main specific request (00).
		return val
	}
}

// PromptNIK ensures 16 digit ID
func PromptNIK(label string) string {
	for {
		val := PromptString(label)
		if len(val) != 16 {
			fmt.Printf("%sError: NIK harus 16 digit angka! (Input anda: %d digit)%s\n", utils.ColorRed, len(val), utils.ColorReset)
			continue
		}
		if _, err := strconv.Atoi(val); err != nil {
			// Atoi might fail on 16 digits overflow int on 32bit?
			// Better verify string consists strictly of digits.
		}
		// Manual digit check to be safe against overflow or symbols
		isDigit := true
		for _, c := range val {
			if c < '0' || c > '9' {
				isDigit = false
				break
			}
		}
		if !isDigit {
			fmt.Printf("%sError: NIK harus berupa angka saja!%s\n", utils.ColorRed, utils.ColorReset)
			continue
		}
		return val
	}
}

// PromptYN asks for y/n confirmation
func PromptYN(label string) bool {
	for {
		fmt.Printf("%s%s (y/n): ", utils.ColorWhite, label)
		s := getScanner()
		s.Scan()
		val := strings.ToLower(strings.TrimSpace(s.Text()))
		
		if val == "y" || val == "yes" { return true }
		if val == "n" || val == "no" { return false }
		
		fmt.Printf("%sError: Ketik 'y' untuk Ya atau 'n' untuk Tidak.%s\n", utils.ColorRed, utils.ColorReset)
	}
}
