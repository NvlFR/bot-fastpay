package utils

import (
	"fmt"
	"math/rand"
	"time"
)

func init() {
	rand.Seed(time.Now().UnixNano())
}

func Min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func Sscanf(input string, format string, a ...interface{}) {
	fmt.Sscanf(input, format, a...)
}

func RandomString(n int, includeUppercase bool) string {
	letters := "0123456789abcdefghijklmnopqrstuvwxyz"
	if includeUppercase {
		letters += "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	}
	b := make([]byte, n)
	for i := range b {
		b[i] = letters[rand.Intn(len(letters))]
	}
	return string(b)
}

func RandomDigits(n int) string {
	digits := "0123456789"
	b := make([]byte, n)
	for i := range b {
		b[i] = digits[rand.Intn(len(digits))]
	}
	return string(b)
}

func RandomUserAgent() string {
	platforms := []string{
		"Windows NT 10.0", "Windows NT 6.1", "Windows NT 6.3", "Macintosh; Intel Mac OS X 10_15_7",
		"X11; Ubuntu; Linux x86_64", "X11; Fedora; Linux x86_64", "Linux; Android 10", "iPhone; CPU iPhone OS 14_6 like Mac OS X",
	}
	browsers := map[string]string{
		"Chrome":  "AppleWebKit/537.36 (KHTML, like Gecko) Chrome/",
		"Firefox": "Gecko/20100101 Firefox/",
		"Safari":  "AppleWebKit/605.1.15 (KHTML, like Gecko) Version/14.0.3 Safari/",
		"Edge":    "AppleWebKit/537.36 (KHTML, like Gecko) Chrome/ Edg/",
		"Opera":   "AppleWebKit/537.36 (KHTML, like Gecko) Chrome/ OPR/",
	}

	platform := platforms[rand.Intn(len(platforms))]
	
	// Pick random browser key
	keys := make([]string, 0, len(browsers))
	for k := range browsers {
		keys = append(keys, k)
	}
	browserName := keys[rand.Intn(len(keys))]
	engine := browsers[browserName]

	version := fmt.Sprintf("%d.0.%d.%d", rand.Intn(40)+60, rand.Intn(4000)+1000, rand.Intn(100)+50)

	switch browserName {
	case "Opera":
		version += " OPR/" + fmt.Sprintf("%d.0.%d", rand.Intn(30)+60, rand.Intn(4000)+1000)
	case "Edge":
		version += " Edg/" + fmt.Sprintf("%d.0.%d", rand.Intn(30)+60, rand.Intn(4000)+1000)
	}

	return fmt.Sprintf("Mozilla/5.0 (%s) %s%s", platform, engine, version)
}

func RandomName() string {
	names := []string{"rudi", "adiansyah", "janoko", "rusdi", "mulyono", "achmad", "teguh", "guntur", "agussalim", "suparman", "susanto", "fandi"}
	return names[rand.Intn(len(names))]
}
