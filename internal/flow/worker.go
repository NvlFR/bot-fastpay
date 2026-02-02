package flow

import (
	"bufio"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"text/tabwriter"
	"time"

	"bot_kai/internal/config"
	"bot_kai/internal/network"
	"bot_kai/pkg/utils"
)

const (
	AuthHost    = "https://loket2-fastpay.bmsecure.id"
	BookingHost = "https://tiket-fastpay.bmsecure.id"
	// Host is kept for backward compatibility alias if needed, or removed.
	// We will replace usage of Host with appropriate one.
	Host        = AuthHost 
)

type Worker struct {
	Client   *network.Client
	Account  config.Account
	Config   TaskConfig
	Passengers PassengerData
	
	// State
	TaskID int
	SelectedSchedule map[string]interface{}
	StopChan chan bool
	UserAgent string
	Stations map[string]string // Code -> FullValue mapping
}

type TaskConfig struct {
	Origin        string
	Destination   string
	Date          string // DD/MM/YYYY
	AdultQuantity int
	InfantQuantity int
	Delay         int    // Spam delay in seconds
	
	// Manual Targeting
	TrainCode     string
	TrainClass    string
	TrainSubClass string
	
	// Context
	Email      string
	WorkerName string
}

type PassengerData struct {
	CallerName  string
	CallerPhone string
	CallerEmail string
	Adults      []Passenger
	Infants     []Passenger
}

type Passenger struct {
	Name     string
	Identity string // NIK etc
}

func NewWorker(taskID int, acc config.Account, cfg TaskConfig) *Worker {
	return &Worker{
		Client:    network.NewClient(),
		Account:   acc,
		TaskID:    taskID,
		Config:    cfg,
		StopChan:  make(chan bool),
		UserAgent: utils.RandomUserAgent(),
	}
}

func (w *Worker) SetCookie(cookieStr string) {
	u, _ := url.Parse(AuthHost)
	var cookies []*http.Cookie
	
	// Split by semicolon
	parts := strings.Split(cookieStr, ";")
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" { continue }
		
		// Split Name=Value
		kv := strings.SplitN(part, "=", 2)
		if len(kv) == 2 {
			cookies = append(cookies, &http.Cookie{
				Name: kv[0], 
				Value: kv[1], 
				Path: "/", 
				Domain: ".bmsecure.id", // Wildcard domain
			})
			
			// Extract User-Agent from ci_session
			if strings.Contains(kv[0], "ci_session") {
				val, err := url.QueryUnescape(kv[1])
				if err == nil {
					// Regex to find user_agent inside PHP serialized string
					// s:10:"user_agent";s:88:"...";
					reUA := regexp.MustCompile(`s:10:"user_agent";s:\d+:"([^"]+)";`)
					matches := reUA.FindStringSubmatch(val)
					if len(matches) > 1 {
						extractedUA := matches[1]
						if extractedUA != "" && extractedUA != w.UserAgent {
							fmt.Printf("[INFO] Syncing User-Agent from Cookie: %s\n", extractedUA[:30]+"...")
							w.UserAgent = extractedUA
							// Note: Client.Request uses Header["User-Agent"] which we set from w.UserAgent dynamically
						}
					}
				}
			}
		}
	}
	
	// Add cookies for AuthHost
	w.Client.HttpClient.Jar.SetCookies(u, cookies)
	
	// Add cookies for BookingHost explicitly
	uBooking, _ := url.Parse(BookingHost)
	w.Client.HttpClient.Jar.SetCookies(uBooking, cookies)
}

func (w *Worker) GetCookie() string {
	u, _ := url.Parse(BookingHost)
	cookies := w.Client.HttpClient.Jar.Cookies(u)
	var parts []string
	for _, c := range cookies {
		parts = append(parts, fmt.Sprintf("%s=%s", c.Name, c.Value))
	}
	return strings.Join(parts, "; ")
}

// Headers generates standard headers for requests.
// ajax: adds X-Requested-With
// contentType: defaults to form-urlencoded if empty
// cookie: optional raw cookie string bypass (usually empty if Jar is used)
func (w *Worker) Headers(ajax bool, contentType string, cookie string) map[string]string {
	h := map[string]string{
		"Accept":          "*/*",
		"Accept-Language": "en-US,en;q=0.9",
		"Connection":      "keep-alive",
		"Sec-Fetch-Dest":  "empty",
		"Sec-Fetch-Mode": "cors",
		"Sec-Fetch-Site": "same-origin",
	}

	// Dynamic Referer
	if ajax {
		h["X-Requested-With"] = "XMLHttpRequest"
		h["Referer"] = BookingHost + "/kereta_async" // Assume async ops usually come from here
	} else {
		h["Referer"] = AuthHost + "/"
	}

	if contentType == "" {
		h["Content-Type"] = "application/x-www-form-urlencoded; charset=UTF-8"
	} else {
		h["Content-Type"] = contentType
	}

	// User Agent Persistence
	ua := w.UserAgent
	if ua == "" { ua = utils.RandomUserAgent() }
	h["User-Agent"] = ua

	return h
}

// Search returns list of schedules or error
func (w *Worker) Search() ([]interface{}, error) {
	// 1. Get Search Page to scrape tokens and action
	action, hiddenFields, err := w.GetSearchForm()
	if err != nil {
		return nil, fmt.Errorf("failed to get search form: %v", err)
	}
	
	// Format Date: DD-MM-YYYY
	dateStr := strings.ReplaceAll(w.Config.Date, "/", "-")
	
	// Lookup Station Full Values
	originVal := w.Config.Origin
	destVal := w.Config.Destination
	
	if w.Stations != nil {
		originKey := strings.ToUpper(w.Config.Origin)
		destKey := strings.ToUpper(w.Config.Destination)
		if val, ok := w.Stations[originKey]; ok { originVal = val }
		if val, ok := w.Stations[destKey]; ok { destVal = val }
	}

	data := url.Values{}
	// Add hidden fields first
	for k, v := range hiddenFields {
		data.Set(k, v)
	}
	
	data.Set("txt_origin_kereta", originVal) 
	data.Set("txt_destination_kereta", destVal)
	data.Set("txt_tgl_berangkat", dateStr)
	data.Set("cbo_jml_dewasa", strconv.Itoa(w.Config.AdultQuantity))
	data.Set("cbo_jml_bayi", strconv.Itoa(w.Config.InfantQuantity))
	
	// Headers for Form Submit
	req, err := http.NewRequest("POST", action, strings.NewReader(data.Encode()))
	if err != nil { return nil, err }
	
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Referer", BookingHost + "/kereta")
	req.Header.Set("User-Agent", w.UserAgent)
	
	// Execute
	// fmt.Printf("[DEBUG] Searching %s -> %s on %s (Action: %s)\n", w.Config.Origin, w.Config.Destination, dateStr, action)
	
	httpResp, err := w.Client.HttpClient.Do(req)
	if err != nil { return nil, err }
	defer httpResp.Body.Close()
	
	scanner := bufio.NewScanner(httpResp.Body)
	var sb strings.Builder
	for scanner.Scan() { sb.WriteString(scanner.Text() + "\n") }
	resp := sb.String()

	// Dump HTML for analysis
	os.WriteFile("last_search_response.html", []byte(resp), 0644)

	// Check Session Lock
	if strings.Contains(resp, "mode kunci otomatis") || strings.Contains(resp, "halaman reservasi Anda akan terkunci") {
		utils.Eco("SESSION LOCKED! Re-bridging session...", 0)
		w.BridgeLogin() // Force re-login
		return nil, fmt.Errorf("SESSION_LOCKED")
	}

	if !strings.Contains(resp, "Hasil Pencarian") && !strings.Contains(resp, "booking_kereta") {
		return nil, fmt.Errorf("search failed or redirected (No Result / Form).")
	}

	// PARSE SCHEDULES FROM FORMS
	// We use the same logic as SelectTrain to ensure Index Alignment
	var schedules []interface{}
	forms := strings.Split(resp, "</form>")
	
	for _, f := range forms {
		if strings.Contains(f, "booking_kereta") && strings.Contains(f, "<form") {
			// Extract Details from Hidden Fields
			sched := make(map[string]interface{})
			
			// Pattern: <input type="hidden" name="KEY" value="VALUE">
			reInput := regexp.MustCompile(`<input[^>]*name="([^"]+)"[^>]*value="([^"]*)"[^>]*>`)
			matches := reInput.FindAllStringSubmatch(f, -1)
			
			for _, m := range matches {
				key := strings.ToLower(m[1])
				val := m[2]
				
				// Map common keys to standard names
				if strings.Contains(key, "train_name") || key == "kereta" { sched["train_name"] = val }
				if strings.Contains(key, "train_class") || key == "kelas" { sched["class"] = val }
				if strings.Contains(key, "train_subclass") { sched["subclass"] = val } 
				if strings.Contains(key, "harga_dewasa") || key == "harga" { sched["price"] = val }
				if strings.Contains(key, "departure_time") || key == "jam_berangkat" { sched["dep_time"] = val }
				if strings.Contains(key, "arrival_time") || key == "jam_tiba" { sched["arv_time"] = val }
				if strings.Contains(key, "train_no") { sched["train_no"] = val }
			}
			
			// Manual Fallback for Train Name/Class if not in hidden (sometimes in visible text)
			// But for now reliance on hidden fields is safest for "SelectTrain"
			
			if _, ok := sched["train_name"]; ok {
				schedules = append(schedules, sched)
			}
		}
	}

	return schedules, nil
}

// GetSearchForm scrapes /kereta for form action and hidden inputs
func (w *Worker) GetSearchForm() (string, map[string]string, error) {
	endpoint := BookingHost + "/kereta"
	
	req, err := http.NewRequest("GET", endpoint, nil)
	if err != nil { return "", nil, err }
	
	req.Header.Set("User-Agent", w.UserAgent)
	req.Header.Set("Referer", BookingHost + "/")
	
	resp, err := w.Client.HttpClient.Do(req)
	if err != nil { return "", nil, err }
	defer resp.Body.Close()
	
	scanner := bufio.NewScanner(resp.Body)
	var sb strings.Builder
	for scanner.Scan() { sb.WriteString(scanner.Text() + "\n") }
	html := sb.String()
	
	// Check Session Lock BEFORE scraping
	if strings.Contains(html, "mode kunci otomatis") || strings.Contains(html, "halaman reservasi Anda akan terkunci") {
		return "", nil, fmt.Errorf("SESSION_LOCKED")
	}
	
	// Simple regex scraping
	// 1. Find Form Action
	// <form ... action="https://..." ... >
	action := BookingHost + "/kereta/cari_kereta" // Default
	reAction := regexp.MustCompile(`action="([^"]+)"`)
	if matches := reAction.FindStringSubmatch(html); len(matches) > 1 {
		action = matches[1]
	}
	
	// 2. Find Hidden Inputs
	// <input type="hidden" name="..." value="..." />
	hidden := make(map[string]string)
	reHidden := regexp.MustCompile(`<input[^>]*type="hidden"[^>]*name="([^"]+)"[^>]*value="([^"]*)"[^>]*>`)
	matches := reHidden.FindAllStringSubmatch(html, -1)
	for _, m := range matches {
		if len(m) >= 3 {
			hidden[m[1]] = m[2]
		}
	}
	
	fmt.Printf("[DEBUG] Scraped Action: %s | Hidden Fields: %d\n", action, len(hidden))
	return action, hidden, nil
}

// Legacy block to match replace endline


// SelectTrain picks a train by index from the search result and POSTs to booking form
func (w *Worker) SelectTrain(index int) (string, error) {
	fmt.Printf("[INFO] Selecting Train Index: %d\n", index)
	
	// 1. Read last search response
	content, err := os.ReadFile("last_search_response.html")
	if err != nil { return "", fmt.Errorf("no search result found: %v", err) }
	html := string(content)

	// 2. Find all Forms that look like train booking forms
	// Pattern: <form ... action="...booking_kereta" ...> ... <input type="hidden" name="org" ...> ... </form>
	// We'll split by "</form>" and check for "booking_kereta"
	forms := strings.Split(html, "</form>")
	var candidateForms []string
	
	for _, f := range forms {
		if strings.Contains(f, "booking_kereta") && strings.Contains(f, "<form") {
			// Reconstruct form tag since split removed it (imperfect but works for scraping)
			// Find the start of the form
			idx := strings.LastIndex(f, "<form")
			if idx != -1 {
				candidateForms = append(candidateForms, f[idx:] + "</form>")
			}
		}
	}
	
	if len(candidateForms) == 0 {
		return "", fmt.Errorf("no train booking forms found in response")
	}
	
	if index >= len(candidateForms) {
		return "", fmt.Errorf("train index %d out of range (found %d)", index, len(candidateForms))
	}
	
	targetForm := candidateForms[index]
	
	// 3. Extract Action and Hidden Inputs
	// Action
	action := BookingHost + "/index.php/kereta/booking_kereta" // Default
	reAction := regexp.MustCompile(`action="([^"]+)"`)
	if matches := reAction.FindStringSubmatch(targetForm); len(matches) > 1 {
		action = matches[1]
	}

	// Inputs
	data := url.Values{}
	reInput := regexp.MustCompile(`<input[^>]*name="([^"]+)"[^>]*value="([^"]*)"[^>]*>`)
	matches := reInput.FindAllStringSubmatch(targetForm, -1)
	for _, m := range matches {
		data.Set(m[1], m[2])
	}
	
	fmt.Printf("[DEBUG] Selected Train Form Action: %s | Payloads: %d\n", action, len(data))
	
	// 4. POST to Action
	req, err := http.NewRequest("POST", action, strings.NewReader(data.Encode()))
	if err != nil { return "", err }
	
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Referer", BookingHost + "/kereta/cari_kereta") // Referer is search result
	req.Header.Set("User-Agent", w.UserAgent)
	
	resp, err := w.Client.HttpClient.Do(req)
	if err != nil { return "", err }
	defer resp.Body.Close()
	
	scanner := bufio.NewScanner(resp.Body)
	var sb strings.Builder
	for scanner.Scan() { sb.WriteString(scanner.Text() + "\n") }
	bookingPageHTML := sb.String()
	
	// Save for debugging
	os.WriteFile("last_booking_page.html", []byte(bookingPageHTML), 0644)
	
	if strings.Contains(bookingPageHTML, "Data Penumpang") {
		return bookingPageHTML, nil
	}
	
	return "", fmt.Errorf("failed to load booking page (check last_booking_page.html)")
}

// Book submits the passenger data to the booking page
func (w *Worker) Book(bookingPageHTML string, pax PassengerData) (string, error) {
	fmt.Println("[INFO] Submitting Passenger Data...")
	
	// 1. Parse Form from Booking Page
	// We assume there's one main form submitting to review_booking_kereta
	action := BookingHost + "/index.php/kereta/review_booking_kereta" // Default
	
	// Extract Hidden Inputs (Token, Session ID, Train Data etc)
	data := url.Values{}
	
	// Extract all inputs first (including hidden) checking strictly inside the form would be better
	// but grabbing all hidden inputs usually works for FastPay structure
	reHidden := regexp.MustCompile(`<input[^>]*type="hidden"[^>]*name="([^"]+)"[^>]*value="([^"]*)"[^>]*>`)
	matches := reHidden.FindAllStringSubmatch(bookingPageHTML, -1)
	for _, m := range matches {
		data.Set(m[1], m[2])
	}
	
	// 2. Fill Passenger Data
	// Adult 1
	if len(pax.Adults) > 0 {
		p1 := pax.Adults[0]
		data.Set("txt_nama_dewasa_1", p1.Name)
		data.Set("txt_no_identitas_dewasa_1", p1.Identity)
		data.Set("txt_no_hp_dewasa_1", pax.CallerPhone) // Use caller phone for pax 1 usually
	}
	
	// Contact Data
	data.Set("txt_contact_name", pax.CallerName)
	data.Set("txt_contact_phone", pax.CallerPhone)
	data.Set("txt_contact_email", pax.CallerEmail)
	
	// 3. POST
	fmt.Printf("[DEBUG] Booking Action: %s\n", action)
	
	req, err := http.NewRequest("POST", action, strings.NewReader(data.Encode()))
	if err != nil { return "", err }
	
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Referer", BookingHost + "/index.php/kereta/booking_kereta")
	req.Header.Set("User-Agent", w.UserAgent)
	
	resp, err := w.Client.HttpClient.Do(req)
	if err != nil { return "", err }
	defer resp.Body.Close()
	
	scanner := bufio.NewScanner(resp.Body)
	var sb strings.Builder
	for scanner.Scan() { sb.WriteString(scanner.Text() + "\n") }
	resultHTML := sb.String()
	
	os.WriteFile("last_booking_result.html", []byte(resultHTML), 0644)
	
	// Check Success
	// Look for Booking Code usually "Kode Booking" or "RCB..."
	if strings.Contains(resultHTML, "Kode Booking") || strings.Contains(resultHTML, "Bayar Sekarang") {
		return "Booking Success! Check last_booking_result.html for Code.", nil
	}
	
	return "", fmt.Errorf("booking failed or pending? check last_booking_result.html")
}

// StartKeepAlive starts a background routine to ping dashboard every 3 minutes
func (w *Worker) StartKeepAlive() {
	ticker := time.NewTicker(3 * time.Minute)
	go func() {
		for {
			select {
			case <-ticker.C:
				w.VisitDashboard() // Ping dashboard to keep session active
			case <-w.StopChan:
				ticker.Stop()
				return
			}
		}
	}()
}

// RunBookingLoop performs the Booking Spam (Legacy/Disabled for V2)
func (w *Worker) RunBookingLoop() {
	utils.Eco(fmt.Sprintf("\nWorker %d paused (Booking V2 requires interactive flow).\n", w.TaskID), 0)
}

// RunSearchAndBookLoop performs Search -> Match -> Book (SNIPER MODE)
func (w *Worker) RunSearchAndBookLoop() {
	utils.Eco(fmt.Sprintf("\nWorker %s STARTED SNIPER MODE V2 (H-46)\nTarget: %s (%s %s)\n", w.Config.WorkerName, w.Config.TrainCode, w.Config.TrainClass, w.Config.TrainSubClass), 0)

	// --- PHASE 1: SEARCH & LOCK ---
	startTime := time.Now()
	relaxFilters := false

	for {
		// Reset Flow (Prevent Session Lock)
		w.VisitDashboard()
		
		// Check Stop Signal
		if w.StopChan != nil {
			select {
			case <-w.StopChan:
				return
			default:
			}
		}
		
		// Fallback Timer Check (5 Minutes)
		if !relaxFilters && time.Since(startTime) > 5*time.Minute {
			relaxFilters = true
			utils.Eco(fmt.Sprintf("\n[%s] %sTIMEOUT 5 MINS! Switching to ANY CLASS/SUBCLASS for Train %s%s\n", 
				time.Now().Format("15:04:05"), utils.ColorYellow, w.Config.TrainCode, utils.ColorReset), 0)
		}

		schedules, err := w.Search()
		if err != nil {
			// Print only if real error, not just empty
			// fmt.Printf("[%s] Search Error: %v\n", time.Now().Format("15:04:05"), err)
		}

		var targetIdx = -1
		
		for i, s := range schedules {
			sched := s.(map[string]interface{})
			tName := fmt.Sprintf("%v", sched["train_name"])
			tClass := fmt.Sprintf("%v", sched["class"])
			
			// STRICT MATCHING LOGIC (Sniper)
			match := true
			
			// 1. Train Code/No (ALWAYS REQUIRED)
			if w.Config.TrainCode != "" {
				if !strings.Contains(strings.ToUpper(tName), strings.ToUpper(w.Config.TrainCode)) {
					match = false
				}
			}
			
			// 2. Class (Skipped if Relaxed)
			if !relaxFilters && w.Config.TrainClass != "" && !strings.Contains(strings.ToUpper(tClass), strings.ToUpper(w.Config.TrainClass)) {
				match = false
			}
			
			if match {
				targetIdx = i
				utils.Eco(fmt.Sprintf("\n[%s] %sTARGET LOCKED: %s (Idx: %d)%s\n", time.Now().Format("15:04:05"), utils.ColorGreen, tName, i, utils.ColorReset), 0)
				break 
			}
		}
		
		if targetIdx != -1 {
			// --- PHASE 2: SNIPER BOOKING ---
			// 1. Select Train
			bookingPage, err := w.SelectTrain(targetIdx)
			if err != nil {
				utils.Eco(fmt.Sprintf("Select Failed: %v\n", err), 0)
				goto RETRY
			}
			
			// 2. Book
			// Logic to use first passenger set from config
			res, err := w.Book(bookingPage, w.Passengers)
			if err != nil {
				utils.Eco(fmt.Sprintf("Booking Failed: %v\n", err), 0)
			} else {
				utils.Eco(fmt.Sprintf("\n%sMISSION ACCOMPLISHED: %s%s\n", utils.ColorGreen, res, utils.ColorReset), 0)
				utils.Eco("Saved to last_booking_result.html\n", 0)
				return // STOP
			}
		}

		RETRY:
		// Not found yet
		if targetIdx == -1 {
			if !relaxFilters {
				fmt.Printf("\r[%s] Scanning... (%d trains found so far)", time.Now().Format("15:04:05"), len(schedules))
			} else {
				fmt.Printf("\r[%s] Scanning (RELAXED MODE)... (%d trains)", time.Now().Format("15:04:05"), len(schedules))
			}
		}
		
		// Latency of VisitDashboard+Search is the throttle
		// time.Sleep(100 * time.Millisecond)
	}
}

// LoadStations loads the station mapping from a JSON file
func (w *Worker) LoadStations(path string) error {
	file, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var stations map[string]string
	if err := json.Unmarshal(file, &stations); err != nil {
		return err
	}
	w.Stations = stations
	return nil
}

// Headers generates standard headers for requests.ponse and returns true if success
func (w *Worker) HandleBookingResponse(resp string, err error) bool {
	timestamp := time.Now().Format("15:04:05")
	if err != nil {
		fmt.Printf("[%s] Booking Request Error: %v\n", timestamp, err)
		return false
	}
	
	var parsed map[string]interface{}
	if err := json.Unmarshal([]byte(resp), &parsed); err != nil {
		fmt.Printf("[%s] Invalid JSON Resp: %s\n", timestamp, resp[:utils.Min(len(resp), 50)])
		return false
	}
	
	if code, ok := parsed["code"].(string); ok && code != "" {
		// SUCCESS!
		fmt.Printf("\n[%s] %sBOOKING SUCCESS! Code: %s%s\n", timestamp, utils.ColorGreen, code, utils.ColorReset)
		
		// Telegram Notification
		utils.Eco("Sending Telegram Notification...", 0)
		pnr := w.GetBookingCode(code)
		
		sched := w.SelectedSchedule
		trainName := fmt.Sprintf("%v", sched["TRANSPORTER_NAME"])
		trainClass := fmt.Sprintf("%v %v", sched["CLASS"], sched["SUBCLASS"])
		dep := fmt.Sprintf("%v", sched["DEP_DATETIME"])
		arr := fmt.Sprintf("%v", sched["ARV_DATETIME"])
		fare := fmt.Sprintf("%v", sched["ADULT_FARE"])
		
		psgList := ""
		nikList := ""
		for _, p := range w.Passengers.Adults {
			psgList += p.Name + ", "
			nikList += p.Identity + ", "
		}
		
		expTime := time.Now().Add(30 * time.Minute).Format("02 January pukul 15:04")
		
		msg := fmt.Sprintf("NOTIFIKASI BOT GDSID\n\nkode booking: %s\n\n\nPemesan: %s\nEmail: %s\n\n\nKereta: %s (%s)\nBerangkat: %s\nSampai: %s\nHarga per tiket: %s\n\n\ndari %s ke %s\n\n\npemumpang: %s\nNIk: %s\n\nExpired: %s",
			pnr,
			w.Passengers.CallerName,
			w.Passengers.CallerEmail,
			trainName, trainClass,
			dep, arr, fare,
			w.Config.Origin, w.Config.Destination,
			strings.TrimSuffix(psgList, ", "),
			strings.TrimSuffix(nikList, ", "),
			expTime,
		)
		
		w.SendTelegram(msg)
		return true
	}

	errStr, _ := parsed["errStr"].(string)
	if errStr == "No Seat Available" {
		fmt.Printf("[%s] %sFull Seat%s - Retrying...\n", timestamp, utils.ColorRed, utils.ColorReset)
	} else if strings.Contains(resp, "Maximum booking per minute reached") {
		fmt.Printf("[%s] %sRate Limit! Cooldown 10s...%s\n", timestamp, utils.ColorYellow, utils.ColorReset)
		time.Sleep(10 * time.Second)
	} else if strings.Contains(errStr, "Reach Rate Limit") {
		delay := 120 // Default according to user image/log
		if strings.Contains(errStr, "waiting delay in") {
			parts := strings.Split(errStr, "waiting delay in")
			if len(parts) > 1 {
				numStr := strings.TrimSuffix(strings.TrimSpace(parts[1]), "second")
				if d, err := strconv.Atoi(numStr); err == nil {
					delay = d
				}
			}
		}
		fmt.Printf("[%s] %sRATE LIMIT DETECTED! Sleeping for %d seconds...%s\n", timestamp, utils.ColorYellow, delay, utils.ColorReset)
		time.Sleep(time.Duration(delay) * time.Second)
	} else if strings.Contains(errStr, "booking dengan tidak normal") {
		// ABNORMAL BOOKING DETECTION -> ROTATE IDENTITY
		fmt.Printf("[%s] %sABNORMAL DETECTED! Rotating Caller Data...%s\n", timestamp, utils.ColorYellow, utils.ColorReset)
		
		newName := utils.RandomName()
		newPhone := "08" + utils.RandomDigits(10)
		w.Passengers.CallerName = newName
		w.Passengers.CallerPhone = newPhone
		
		fmt.Printf("[%s] New Caller: %s | %s\n", timestamp, newName, newPhone)
		
		// Optional: delay slightly to let rotation sink in?
		time.Sleep(1 * time.Second)
		
	} else {
		if errStr == "" {
			fmt.Printf("[%s] Failed (Unknown): %s\n", timestamp, resp)
		} else {
			fmt.Printf("[%s] Failed: %s\n", timestamp, errStr)
		}
	}
	return false
}

// GetBookingCode retrieves the official PNR
func (w *Worker) GetBookingCode(gdsCode string) string {
	data := url.Values{}
	data.Set("sort", "id")
	data.Set("order", "asc")
	data.Set("offset", "0")
	data.Set("limit", "10")
	data.Set("gdsBookCode", gdsCode)
	
	headers := w.Headers(true, "", "")
	resp, err := w.Client.Request("POST", BookingHost+"/transaction/booking-rail/search-route", headers, []byte(data.Encode()))
	if err != nil { return gdsCode }
	
	var res map[string]interface{}
	json.Unmarshal([]byte(resp), &res)
	
	if dataList, ok := res["data"].([]interface{}); ok && len(dataList) > 0 {
		if item, ok := dataList[0].(map[string]interface{}); ok {
			if code, ok := item["BOOK_CODE"].(string); ok {
				return code
			}
		}
	}
	return gdsCode
}

func (w *Worker) SendTelegram(msg string) {
	if w.Account.ChatID == "" { return }
	token := "7029497078:AAEitqHNlHl6N3k-PkwdVeoR1fKrcq0MzeY"
	
	data := url.Values{}
	data.Set("chat_id", w.Account.ChatID)
	data.Set("text", msg)
	
	http.PostForm("https://api.telegram.org/bot"+token+"/sendMessage", data)
}

// WatchLogoutSignal runs in background to catch kill switch
// RunInteractiveBooking handles the CLI flow
func (w *Worker) RunInteractiveBooking() {
	reader := bufio.NewReader(os.Stdin)
	
	// Loop search until user selects or exits
	for {
		w.VisitDashboard()
		
		// 1. Search
		fmt.Printf("\nSearching %s -> %s (%s)...\n", w.Config.Origin, w.Config.Destination, w.Config.Date)
		schedules, err := w.Search()
		if err != nil {
			fmt.Printf("Search Error: %v\n", err)
			time.Sleep(2 * time.Second)
			continue
		}
		
		// 2. Display
		if len(schedules) == 0 {
			fmt.Println("No trains found.")
		} else {
			// Display Table (Tabwriter)
			wTab := tabwriter.NewWriter(os.Stdout, 0, 0, 3, ' ', 0)
			fmt.Fprintln(wTab, "No\tID\tTrain\tDep\tArv\tClass\tSub\tPrice")
			fmt.Fprintln(wTab, "--\t--\t-----\t---\t---\t-----\t---\t-----")
			
			for i, item := range schedules {
				s, ok := item.(map[string]interface{})
				if !ok { continue }
				
				trainNo := fmt.Sprintf("%v", s["train_no"])
				
				// Train Name Truncate
				trainName := fmt.Sprintf("%v", s["train_name"])
				if len(trainName) > 40 { trainName = trainName[:37] + "..." }
				
				depTime := fmt.Sprintf("%v", s["dep_time"])
				arvTime := fmt.Sprintf("%v", s["arv_time"])
				subCls := fmt.Sprintf("%v", s["subclass"]) // Expose Subclass

				// Class Map
				rawClass := fmt.Sprintf("%v", s["class"])
				cls := rawClass
				
				// Standardize: "E" -> EKO (Ekonomi), "K" -> EKS (Eksekutif)? 
				// Clarification: Usually K=Ekonomi, E=Eksekutif. But FastPay HTML might differ.
				// Based on "EKONOMI CA" in HTML, likely K/E map to that.
				// Let's rely on standard logic but override for clarity if needed.
				if rawClass == "E" { cls = "EKO" }
				if rawClass == "K" { cls = "EKS" }
				if rawClass == "B" { cls = "BIS" }

				// Price Format
				rawPrice := fmt.Sprintf("%v", s["price"])
				priceInt, _ := strconv.Atoi(rawPrice)
				price := fmt.Sprintf("Rp%s", utils.FormatThousand(priceInt)) 

				fmt.Fprintf(wTab, "[%d]\t%s\t%s\t%s\t%s\t%s\t%s\t%s\n", i+1, trainNo, trainName, depTime, arvTime, cls, subCls, price)
			}
			wTab.Flush()
		}
		
		// 3. Prompt Selection
		fmt.Print("\nEnter Train No to Book (e.g. 1), 's 1' for Sniper Mode, or 'r' to retry: ")
		text, _ := reader.ReadString('\n')
		text = strings.TrimSpace(text)
		
		if text == "r" || text == "" {
			continue
		}
		
		isSniper := false
		if strings.HasPrefix(strings.ToLower(text), "s ") {
			isSniper = true
			text = strings.TrimSpace(strings.TrimPrefix(strings.ToLower(text), "s "))
		}
		
		idx, err := strconv.Atoi(text)
		if err != nil || idx < 1 || idx > len(schedules) {
			fmt.Println("Invalid selection.")
			continue
		}
		
		// 4. Fill Details
		selected := schedules[idx-1].(map[string]interface{})
		w.SelectedSchedule = selected
		
		fmt.Printf("Selected: %s\n", selected["train_name"])
		if isSniper {
			fmt.Printf("%s[SNIPER MODE ACTIVATED]%s Target: %s\n", utils.ColorGreen, utils.ColorReset, selected["train_name"])
			w.Config.TrainCode = fmt.Sprintf("%v", selected["train_name"]) // Use Name as Code/Filter
			
			// Ask for Passenger Data if empty
			if len(w.Passengers.Adults) == 0 {
				fmt.Println("Enter Passenger Details for Sniper:")
				name := prompt(reader, "Name")
				nik := prompt(reader, "NIK (16 digits)")
				w.Passengers.Adults = append(w.Passengers.Adults, Passenger{Name: name, Identity: nik})
				w.Passengers.Adults = append(w.Passengers.Adults, Passenger{Name: name, Identity: nik})
				randPhone := utils.RandomPhone()
				w.Passengers.CallerPhone = randPhone
				fmt.Printf("Phone: %s (Randomized)\n", randPhone)
			}
			
			w.RunSearchAndBookLoop() // Infinite Loop
			break
		}
		
		// Normal Booking
		if len(w.Passengers.Adults) == 0 {
			fmt.Println("Enter Passenger Details:")
			name := prompt(reader, "Name")
			nik := prompt(reader, "NIK (16 digits)")
			// Add to worker pax
			w.Passengers.Adults = append(w.Passengers.Adults, Passenger{Name: name, Identity: nik})
			randPhone := utils.RandomPhone()
			w.Passengers.CallerPhone = randPhone
			fmt.Printf("Phone: %s (Randomized)\n", randPhone)
		}
		
		// Confirm
		fmt.Printf("Proceed to Book %s? (y/n): ", selected["train_name"])
		confirm, _ := reader.ReadString('\n')
		if strings.ToLower(strings.TrimSpace(confirm)) != "y" {
			continue
		}
		
		// 5. Booking Action
		bookingPage, err := w.SelectTrain(idx-1)
		if err != nil {
			fmt.Printf("Select Failed: %v\n", err)
			continue
		}
		
		code, err := w.Book(bookingPage, w.Passengers)
		if err != nil {
			fmt.Printf("Booking Failed: %v\n", err)
		} else {
			fmt.Printf("\n[SUCCESS] BOOKING CODE: %s\n", code)
			// Save to file
			msg := fmt.Sprintf("Code: %s | Train: %s | Price: %s\n", code, selected["train_name"], selected["price"])
			os.WriteFile("booking_success.txt", []byte(msg), 0644)
			break
		}
	}
}

func prompt(r *bufio.Reader, label string) string {
	fmt.Printf("%s: ", label)
	text, _ := r.ReadString('\n')
	return strings.TrimSpace(text)
}

func WatchLogoutSignal() {
	for {
		if _, err := os.Stat("logout.lock"); err == nil {
			fmt.Println("Logout signal received. Tabs closing...")
			ppid := os.Getppid()
			fmt.Printf("Logout signal. Killing Parent PID: %d\n", ppid)
			
			if runtime.GOOS == "windows" {
				exec.Command("taskkill", "/F", "/PID", fmt.Sprintf("%d", ppid)).Run()
			} else {
				exec.Command("kill", "-9", fmt.Sprintf("%d", ppid)).Run()
			}
			os.Exit(0)
		}
		time.Sleep(1 * time.Second)
	}
}
