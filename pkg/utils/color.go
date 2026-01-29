package utils

import (
	"fmt"
	"time"
)

const (
	ColorReset  = "\033[0m"
	ColorRed    = "\033[31m"
	ColorGreen  = "\033[32m"
	ColorYellow = "\033[33m"
	ColorBlue   = "\033[34m"
	ColorPurple = "\033[35m"
	ColorCyan   = "\033[36m"
	ColorWhite  = "\033[37m"
)

// Eco prints text with a typewriter effect
func Eco(text string, delay time.Duration) {
	for _, char := range text {
		fmt.Print(string(char))
		time.Sleep(delay)
	}
}

// Timer displays a countdown timer
func Timer(seconds int) {
	endTime := time.Now().Add(time.Duration(seconds) * time.Second)
	for {
		remaining := time.Until(endTime)
		if remaining <= 0 {
			break
		}
		fmt.Printf("\r\033[K%sTunggu %s%s", ColorYellow, ColorWhite, remaining.Round(time.Second).String())
		time.Sleep(1 * time.Second)
	}
	fmt.Printf("\r\033[K")
}
