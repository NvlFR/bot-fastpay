package utils

import (
	"fmt"
	"math/rand"
	"os"
	"strings"
	"sync"
	"time"
)

var logMu sync.Mutex

func init() {
	rand.Seed(time.Now().UnixNano())
}

// GetString safely retrieves a string from a map[string]interface{} using multiple possible keys.
// Returns empty string if not found.
func GetString(m map[string]interface{}, keys ...string) string {
	for _, key := range keys {
		if val, ok := m[key]; ok {
			if s, ok := val.(string); ok {
				return s
			}
			// Handle float64/int if parsed as numbers
			if f, ok := val.(float64); ok {
				return fmt.Sprintf("%.0f", f)
			}
			if i, ok := val.(int); ok {
				return fmt.Sprintf("%d", i)
			}
		}
	}
	return ""
}

// Truncate returns a string truncated to max length.
func Truncate(s string, max int) string {
	if len(s) > max {
		return s[:max] + "..."
	}
	return s
}

// FormatThousand formats an integer with dot separators (e.g. 10000 -> 10.000)
func FormatThousand(n int) string {
	s := fmt.Sprintf("%d", n)
	if n < 0 {
		s = s[1:]
	}
	var res []string
	for i, c := range  CustomReverse(s) {
		if i > 0 && i%3 == 0 {
			res = append(res, ".")
		}
		res = append(res, string(c))
	}
	
	out := strings.Join(CustomReverse(strings.Join(res, "")), "")
	if n < 0 {
		return "-" + out
	}
	return out
}

func CustomReverse(s string) []string {
    chars := strings.Split(s, "")
    for i, j := 0, len(chars)-1; i < j; i, j = i+1, j-1 {
        chars[i], chars[j] = chars[j], chars[i]
    }
    return chars
}


// RandomPhone generates a random phone number starting with 08
func RandomPhone() string {
	prefixes := []string{"0812", "0813", "0821", "0852", "0853", "0822", "0823", "0811", "0851"}
	prefix := prefixes[rand.Intn(len(prefixes))]
	
	// Generate 8 random digits
	suffix := ""
	for i := 0; i < 8; i++ {
		suffix += fmt.Sprintf("%d", rand.Intn(10))
	}
	return prefix + suffix
}

// AppendLog writes a message to a file with a timestamp. Thread-safe.
func AppendLog(filename, msg string) {
	logMu.Lock()
	defer logMu.Unlock()
	
	f, err := os.OpenFile(filename, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil { return }
	defer f.Close()
	
	ts := time.Now().Format("2006-01-02 15:04:05")
	if _, err := f.WriteString(fmt.Sprintf("[%s] %s\n", ts, msg)); err != nil { return }
}
