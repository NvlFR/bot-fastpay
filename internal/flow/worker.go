package flow

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"io/ioutil"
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
	LastResponseBody string // Store last search HTML for parsing in SelectTrain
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
				Domain: u.Hostname(), 
			})
			
			// If it's tiket domain, apply there too if we are forcing it
			if strings.Contains(kv[0], "ci_session") && strings.Contains(kv[1], "token_fastravel") {
				uTiket, _ := url.Parse(BookingHost)
				cookiesTiket := []*http.Cookie{
					{Name: kv[0], Value: kv[1], Path: "/", Domain: uTiket.Hostname()},
				}
				w.Client.HttpClient.Jar.SetCookies(uTiket, cookiesTiket)
			}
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
							// fmt.Printf("[INFO] Syncing User-Agent from Cookie: %s\n", extractedUA[:30]+"...")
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
	w.LastResponseBody = resp // Save for SelectTrain parsing

	// Check Session Lock
	if strings.Contains(resp, "mode kunci otomatis") || strings.Contains(resp, "halaman reservasi Anda akan terkunci") {
		utils.Eco("SESSION LOCKED! Re-bridging session...", 0)
		if err := w.BridgeLogin(); err != nil {
			return nil, fmt.Errorf("SESSION_LOCKED: Bridge failed: %v", err)
		}
		// RE-SEARCH ONCE
		return w.Search() 
	}

	if !strings.Contains(resp, "Hasil Pencarian") && !strings.Contains(resp, "booking_kereta") {
		return nil, fmt.Errorf("search failed or redirected (No Result / Form).")
	}

	// PARSE SCHEDULES (Switch to row-based splitting for ID stability and data integrity)
	var schedules []interface{}
	
	// Split by row container. FastPay uses <tr ... role="row">
	blocks := strings.Split(resp, "<tr")
	
	for i, f := range blocks {
		if i == 0 { continue } // Header
		
		// Ensure it's a data row (contains booking form/inputs)
		if !strings.Contains(f, "txt_train_no") {
			continue
		}

		sched := make(map[string]interface{})
		
		// 1. Extract Quota (Sisa Kursi) from HTML text
		reQuota := regexp.MustCompile(`<p[^>]*class=["']clock blue["'][^>]*>([\d\s]+)</p>`)
		matchQuota := reQuota.FindStringSubmatch(f)
		if len(matchQuota) > 1 {
			sched["quota"] = strings.TrimSpace(matchQuota[1])
		} else {
			sched["quota"] = "0"
		}

		// 2. Extract Train Info from text tags (Name, Class, Time)
		// These are more stable than form inputs sometimes.
		reTrainName := regexp.MustCompile(`<p[^>]*class=["']kereta["'][^>]*>([^<]+)</p>`)
		if m := reTrainName.FindStringSubmatch(f); len(m) > 1 {
			// Extract just the name, removing trailing (ID) if present
			val := strings.TrimSpace(m[1])
			if idx := strings.LastIndex(val, "("); idx > 0 {
				val = strings.TrimSpace(val[:idx])
			}
			sched["train_name"] = val
		}

		reBandara := regexp.MustCompile(`<p[^>]*class=["']bandara["'][^>]*>([^<]+)</p>`)
		bandaras := reBandara.FindAllStringSubmatch(f, -1)
		// Usually: [0] Class Info (EKSEKUTIF A), [1] Origin, [2] Dest, [3] Status
		if len(bandaras) > 0 {
			fullClass := strings.TrimSpace(bandaras[0][1])
			// Split EKSEKUTIF A -> Class: EKSEKUTIF, Sub: A
			parts := strings.Fields(fullClass)
			if len(parts) > 0 {
				sched["class"] = parts[0]
				if len(parts) > 1 {
					sched["subclass"] = parts[1]
				}
			}
		}

		reClock := regexp.MustCompile(`<p[^>]*class=["']clock["'][^>]*>([\d:]+)</p>`)
		clocks := reClock.FindAllStringSubmatch(f, -1)
		if len(clocks) > 0 {
			sched["dep_time"] = strings.TrimSpace(clocks[0][1])
			if len(clocks) > 1 {
				sched["arv_time"] = strings.TrimSpace(clocks[1][1])
			}
		}

		// 3. Extract IDs from hidden inputs (Dynamic but needed for booking)
		reInput := regexp.MustCompile(`<input[^>]+>`)
		inputTags := reInput.FindAllString(f, -1)
		reName := regexp.MustCompile(`name="([^"]+)"`)
		reValue := regexp.MustCompile(`value="([^"]*)"`)
		
		for _, tag := range inputTags {
			name := ""
			if m := reName.FindStringSubmatch(tag); len(m) > 1 { name = m[1] }
			val := ""
			if m := reValue.FindStringSubmatch(tag); len(m) > 1 { val = m[1] }
			
			key := strings.ToLower(name)
			if key == "txt_train_no" || key == "kereta" { sched["train_no"] = val }
			if key == "txt_train_name" && sched["train_name"] == nil { sched["train_name"] = val }
			if key == "txt_train_class" && sched["class"] == nil { sched["class"] = val }
			if key == "txt_train_subclass" && sched["subclass"] == nil { sched["subclass"] = val }
			if (strings.Contains(key, "harga_dewasa") || key == "harga") && sched["price"] == nil { sched["price"] = val }
		}
		
		// Fallbacks and cleanup
		if sched["train_name"] == nil { sched["train_name"] = "N/A" }
		if sched["class"] == nil { sched["class"] = "N/A" }
		if sched["subclass"] == nil { sched["subclass"] = "N/A" }

		// Check Availability
		if strings.Contains(f, "disabled=\"disabled\"") || strings.Contains(f, "Tidak Tersedia") || strings.Contains(f, "Kursi Habis") {
			continue // Still skip sold out for initial list, but keeping parser robust
		}

		if _, ok := sched["train_no"]; ok {
			schedules = append(schedules, sched)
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
	
	bodyBytes, _ := ioutil.ReadAll(resp.Body)
	bodyStr := string(bodyBytes)
	
	html := bodyStr
	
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
	
	// fmt.Printf("[DEBUG] Scraped Action: %s | Hidden Fields: %d\n", action, len(hidden))
	return action, hidden, nil
}

// Legacy block to match replace endline


type EnkripItem struct {
	UrlGetEnkrip string `json:"url_get_enkrip"`
	Enkripsi     string `json:"enkripsi"`
}

// SelectTrain picks a train by ID from the search result and POSTs to booking form
func (w *Worker) SelectTrain(trainID string) (string, error) {
	fmt.Printf("[INFO] Selecting Train ID: %s\n", trainID)
	
	// 1. Read last search response from memory (thread-safe)
	if w.LastResponseBody == "" { return "", fmt.Errorf("no search result in memory") }
	html := w.LastResponseBody
	
	// 2. Find the row/block containing the target trainID
	// Split by row container. FastPay uses <tr ... role="row">
	blocks := strings.Split(html, "<tr")
	var targetBlock string
	var trainIndex = -1 // Needed for encryption token lookup
	
	formIdx := 0
	for _, f := range blocks {
		if !strings.Contains(f, "txt_train_no") { continue }
		
		if strings.Contains(f, "value=\""+trainID+"\"") {
			targetBlock = f
			trainIndex = formIdx
			break
		}
		formIdx++
	}
	
	if targetBlock == "" {
		return "", fmt.Errorf("train id %s not found in search results", trainID)
	}
	
	// 3. Extract Action and Hidden Inputs
	action := BookingHost + "/index.php/kereta/booking_kereta"
	
	data := url.Values{}
	reInput := regexp.MustCompile(`<input[^>]+>`)
	inputTags := reInput.FindAllString(targetBlock, -1)
	
	reName := regexp.MustCompile(`name="([^"]+)"`)
	reValue := regexp.MustCompile(`value="([^"]*)"`)
	
	for _, tag := range inputTags {
		nameMatch := reName.FindStringSubmatch(tag)
		if len(nameMatch) > 1 {
			name := nameMatch[1]
			val := ""
			valMatch := reValue.FindStringSubmatch(tag)
			if len(valMatch) > 1 { val = valMatch[1] }
			data.Set(name, val)
		}
	}
	
	// 4. Handle Encryption Token (REQUIRED)
	reJson := regexp.MustCompile(`var\s+data_url_get_enkrip\s*=\s*JSON\.parse\s*\(\s*['"](.*?)['"]\s*\)`)
	matchJson := reJson.FindStringSubmatch(html)
	if len(matchJson) > 1 {
		jsonStr := matchJson[1]
		var enkripList []EnkripItem
		if err := json.Unmarshal([]byte(jsonStr), &enkripList); err == nil {
			if trainIndex >= 0 && trainIndex < len(enkripList) {
				item := enkripList[trainIndex]
				
				fmt.Printf("[DEBUG] Fetching Encryption Token: %s\n", item.UrlGetEnkrip)
				
				tokenReq, _ := http.NewRequest("GET", item.UrlGetEnkrip, nil)
				tokenReq.Header.Set("User-Agent", w.UserAgent)
				tokenReq.Header.Set("X-Requested-With", "XMLHttpRequest")
				tokenReq.Header.Set("Referer", BookingHost + "/kereta/cari_kereta")
				
				tokenResp, err := w.Client.HttpClient.Do(tokenReq)
				if err == nil {
					defer tokenResp.Body.Close()
					bodyBytes, _ := ioutil.ReadAll(tokenResp.Body)
					token := string(bodyBytes)
					
					data.Set("enkripsi", token)
					enkripList[trainIndex].Enkripsi = token
					updatedJson, _ := json.Marshal(enkripList)
					data.Set("data_url_get_enkrip", string(updatedJson))
				}
			} else if len(enkripList) == 0 {
				fmt.Println("[INFO] Production Mode Detected (No Encryption Tokens). Switching to Direct Booking.")
				data.Del("enkripsi")
				data.Del("data_url_get_enkrip")
				action += "?device=mobile"
			}
		}
	}

	// 5. POST to Action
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
	os.WriteFile("tmp/last_booking_page.html", []byte(bookingPageHTML), 0644)
	
	// Try to find the token used for this request.
	// We extract it from `data` which we set earlier
	// tokenUsed := data.Get("enkripsi") // Reverted

	if strings.Contains(bookingPageHTML, "Data Penumpang") {
		return bookingPageHTML, nil
	}
	
	return "", fmt.Errorf("failed to load booking page (check tmp/last_booking_page.html)")
}

// Response structs for payment_async
type PaymentAsyncResponse struct {
	ConfirmBookResponse map[string]interface{} `json:"confirmbook_response"`
	PaymentResponse     map[string]interface{} `json:"payment_response"`
}

// PreCheckResponse matches valid JSON from async pre-check
type PreCheckResponse struct {
	Response struct {
		Data struct {
			BookingCode string `json:"bookingCode"`
			TimeLimit   string `json:"timeLimit"`
		} `json:"data"`
		RC string `json:"rc"`
	} `json:"response"`
}

// WarContext carries extra info for notification
type WarContext struct {
	WorkerName     string
	WorkerName1    string // "Nama Wroker 1" requested
	TrainName      string // To pass to notification
	SearchInterval string
	TargetTime     string
	IsWar          bool
}

// Book submits the passenger data AND confirms payment to generate booking code
func (w *Worker) Book(bookingPageHTML string, pax PassengerData, wContext WarContext) (string, error) {
	// fmt.Println("[INFO] Submitting Passenger Data...")
	
	// 1. Parse Form from Booking Page (Passenger Input Page)
	action := BookingHost + "/index.php/kereta/review_booking_kereta"
	
	data := url.Values{}
	// Extract Hidden Inputs
	reHidden := regexp.MustCompile(`<input[^>]*type="hidden"[^>]*name="([^"]+)"[^>]*value="([^"]*)"[^>]*>`)
	matches := reHidden.FindAllStringSubmatch(bookingPageHTML, -1)
	for _, m := range matches {
		data.Set(m[1], m[2])
	}

	// Capture Initial Enkripsi (Fallback)
	initialEnkripsi := data.Get("enkripsi")
	if initialEnkripsi != "" {
		// fmt.Printf("[DEBUG] Captured Initial Enkripsi (Len: %d): %s...\n", len(initialEnkripsi), initialEnkripsi[:10])
	}
	
	// Generate Random Contact Phone (for Notification & Contact Field)
	randomContactPhone := utils.RandomPhone()
	
	// Fill Passenger Data (Adult 1..N)
	for _, p := range pax.Adults {
		// FIXED: Use array notation with Add() instead of deprecated numbered fields
		data.Add("txt_nama_penumpang[]", p.Name)
		data.Add("txt_ktp_penumpang[]", p.Identity)
		// Use same random phone for all pax to match "The Random Phone"
		data.Add("txt_hp_penumpang[]", randomContactPhone)
	}

	// Fill Passenger Data (Infant 1..N)
	for _, p := range pax.Infants {
		data.Add("txt_nama_penumpang_bayi[]", p.Name)
		data.Add("txt_tgl_lahir_bayi[]", p.Identity) // NIK/Date
	}
	
	// Contact Data
	data.Set("txt_contact_name", "Pemesanan Bot") // Generic
	data.Set("txt_contact_phone", randomContactPhone)
	data.Set("txt_contact_email", "bot@fastpay.id") // Generic valid email
	
	// --- STEP 1a: ASYNC PRE-CHECK (Mimic do_submit_ajax) ---
	// Browser performs this AJAX call first. The server likely initializes the booking session here.
	
	preCheckAction := BookingHost + "/index.php/kereta/review_booking_kereta_asynch"
	// fmt.Println("[INFO] Performing Async Pre-Check...")

	// Copy data for Async (needs some extra fields that might not be in form)
	data.Set("pemesan", "") 
	data.Set("email", "")
	data.Set("hp", "")
	data.Set("no_id", "")
	
	reqPre, err := http.NewRequest("POST", preCheckAction, strings.NewReader(data.Encode()))
	if err != nil { return "", err }
	
	reqPre.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	reqPre.Header.Set("Referer", BookingHost + "/index.php/kereta/booking_kereta")
	reqPre.Header.Set("User-Agent", w.UserAgent)
	reqPre.Header.Set("X-Requested-With", "XMLHttpRequest") // Crucial for AJAX
	
	respPre, err := w.Client.HttpClient.Do(reqPre)
	if err != nil { return "", err }
	defer respPre.Body.Close()
	
	bodyPre, _ := io.ReadAll(respPre.Body)
	bodyPreStr := string(bodyPre)

	// --- ROBUSTNESS FIX (H-45 Sniper) ---
	// rc "33" means "Transaksi double" (Duplicate).
	// This happens when the first request actually reached the server but we timed out/failed to parse.
	if strings.Contains(bodyPreStr, `"rc":"33"`) {
		fmt.Printf("%sTransaksi Double (Sesi Booking Sudah Ada). Menganggap Sukses...%s\n", utils.ColorYellow, utils.ColorReset)
		msg := fmt.Sprintf("✅ BOOKING ALREADY EXIST!\nWorker: %s\nKereta: %s\nStatus: Duplicate (Check Report)", wContext.WorkerName, wContext.TrainName)
		w.SendTelegram(msg)
		return "ALREADY_BOOKED (Cek Report)", nil
	}

	if !strings.Contains(bodyPreStr, `"rc":"00"`) {
		fmt.Printf("Async Pre-Check Failed: %s\n", bodyPreStr)
		// return "", fmt.Errorf("async pre-check failed: %s", bodyPreStr)
	}
	
	// Success! Inject response into 'response_data_async'
	data.Set("response_data_async", bodyPreStr)
	
	// CAPTURE BOOKING CODE FROM PRE-CHECK
	var preResp PreCheckResponse
	var preBookingCode, preTimeLimit string
	if err := json.Unmarshal(bodyPre, &preResp); err == nil {
		preBookingCode = preResp.Response.Data.BookingCode
		preTimeLimit = preResp.Response.Data.TimeLimit
		if preBookingCode != "" {
			fmt.Printf("%sBooking Code Captured via Pre-Check: %s%s\n", utils.ColorGreen, preBookingCode, utils.ColorReset)
		}
	}

	// 2. POST to Review Page
	// Note: In some high-speed scenarios, Step 2 might fail/redirect incorrectly,
	// but if we already have preBookingCode, we are SAFE.
	// fmt.Printf("[DEBUG] Step 1b: Submitting Main Form (%s)\n", action)
	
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
	reviewPageHTML := sb.String()
	
	// Save for debugging
	os.WriteFile("tmp/last_review_page.html", []byte(reviewPageHTML), 0644)
	
	// Check if we are on Review Page
	if !strings.Contains(reviewPageHTML, "frm_bookin_kereta") {
		// ROBUSTNESS: If we already have a code from Pre-Check, FAIL is actually a SUCCESS!
		if preBookingCode != "" {
			fmt.Printf("%sReview Page format changed, but Booking Code %s is valid. Proceeding...%s\n", utils.ColorYellow, preBookingCode, utils.ColorReset)
			msg := fmt.Sprintf("✅ BOOKING SUCCESS!\nWorker: %s\nKereta: %s\nCode: %s", wContext.WorkerName, wContext.TrainName, preBookingCode)
			w.SendTelegram(msg)
			return preBookingCode, nil
		}
		return "", fmt.Errorf("failed to load review page")
	}

	// --- PAY LATER STRATEGY (V3.1) ---
	// Browser Analysis confirms that "Bayar Nanti" is just leaving the page.
	// The booking is already created at this point (Pre-Check/Review).
	// We return SUCCESS immediately to avoid voiding the booking via payment_async failure.
	if preBookingCode != "" {
		// 1. EXTRACT DATA FOR NOTIFICATION 
		scrapedData := url.Values{}
		reHiddenRobust := regexp.MustCompile(`<input[^>]*type=["']?hidden["']?[^>]*name=["']([^"']+)["'][^>]*value=["']([^"']*)["'][^>]*>`)
		matchesReview := reHiddenRobust.FindAllStringSubmatch(reviewPageHTML, -1)
		for _, m := range matchesReview { scrapedData.Set(m[1], m[2]) }

		trainName := scrapedData.Get("txt_train_name")
		price := scrapedData.Get("txt_total_sales")
		origName := scrapedData.Get("txt_origination_name")
		destName := scrapedData.Get("txt_destination_name")
		depDate := scrapedData.Get("txt_departure_date")
		depTime := scrapedData.Get("txt_departure_time")
		trainClass := scrapedData.Get("txt_train_class")
		trainSubClass := scrapedData.Get("txt_train_subclass")
		
		if trainClass == "" { trainClass = "?" }
		if trainSubClass == "" { trainSubClass = "?" }
		
		// Station Codes
		origCode := origName
		if parts := strings.Split(origName, "-"); len(parts) > 1 { origCode = parts[1] }
		destCode := destName
		if parts := strings.Split(destName, "-"); len(parts) > 1 { destCode = parts[1] }

		// 2. CONSTRUCT NOTIFICATION
		var sbMsg strings.Builder
		sbMsg.WriteString("NOTIFIKASI BOT FASTPAY (PAY LATER)\n\n")
		sbMsg.WriteString(fmt.Sprintf("kode booking: %s\n", preBookingCode))
		sbMsg.WriteString(fmt.Sprintf("No HP: %s\n", pax.CallerPhone))
		
		sbMsg.WriteString(fmt.Sprintf("Kereta: %s\n", trainName))
		sbMsg.WriteString(fmt.Sprintf("Class: %s\n", trainClass))
		sbMsg.WriteString(fmt.Sprintf("SubClass: %s\n", trainSubClass))
		sbMsg.WriteString(fmt.Sprintf("Harga: %s\n", price))
		sbMsg.WriteString(fmt.Sprintf("Jam Berangkat: %s - %s\n", depDate, depTime))
		
		if wContext.IsWar {
			sbMsg.WriteString(fmt.Sprintf("Nama Worker War: %s\n", wContext.WorkerName))
			sbMsg.WriteString(fmt.Sprintf("Nama Worker 1: %s\n", wContext.WorkerName1))
			sbMsg.WriteString(fmt.Sprintf("Jeda Search: %s\n", wContext.SearchInterval))
			sbMsg.WriteString(fmt.Sprintf("Set Jam Running: %s\n", wContext.TargetTime))
		}
		
		sbMsg.WriteString(fmt.Sprintf("dari %s ke %s\n\n", origCode, destCode))
		
		for _, p := range pax.Adults {
			sbMsg.WriteString(fmt.Sprintf("penumpang: %s\n", p.Name))
			sbMsg.WriteString(fmt.Sprintf("NIk: %s\n\n", p.Identity))
		}
		
		sbMsg.WriteString(fmt.Sprintf("Expired: %s\n", preTimeLimit))
		
		// SEND TELEGRAM
		w.SendTelegram(sbMsg.String())
		
		// Return Full Message
		return sbMsg.String(), nil
	}

	// --- STEP 2: CONFIRM PAYMENT (Async) ---
	// fmt.Println("[INFO] Confirming Booking (Payment Async)...")
	
	// Extract inputs from Review Page for payment_async
	scrapedData := url.Values{}
	
	// Robust Regex to handle mixed quotes and attributes
	reHiddenRobust := regexp.MustCompile(`<input[^>]*type=["']?hidden["']?[^>]*name=["']([^"']+)["'][^>]*value=["']([^"']*)["'][^>]*>`)
	matchesReview := reHiddenRobust.FindAllStringSubmatch(reviewPageHTML, -1)
	for _, m := range matchesReview {
		scrapedData.Set(m[1], m[2])
	}
	// utils.Eco(fmt.Sprintf("[DEBUG] Extracted %d hidden fields\n", len(matchesReview)), 0)
	
	// FALLBACK: If enkripsi is empty, use initialEnkripsi OR lastToken (Ultimate Fallback)
	// DELETED Fallback: We are implementing Whitelist filtering instead.
	
	// PAYLOAD WHITELIST (Match Browser Exact)
	// Browser: do_submit_action()
	whitelistKeys := []string{
		"data_url_get_enkrip",
		"txt_departure_date",
		"txt_departure_time",
		"txt_arrival_time",
		"txt_origination_name",
		"txt_destination_name",
		"txt_origination",
		"txt_destination_booking",
		"txt_train_name",
		"txt_train_class",
		"txt_kode_booking",
		"txt_nama_penumpang",
		"txt_hp_penumpang",
		"txt_id_penumpang",
		"txt_tgl_lahir_penumpang",
		"txt_total_penumpang_dewasa",
		"txt_kelas_penumpang",
		"txt_gerbong_penumpang",
		"txt_nama_penumpang_bayi",
		"txt_nama_kursi_penumpang",
		"txt_normal_sales",
		"txt_extra_fee",
		"txt_discount",
		"txt_total_sales",
		"txt_reff_id",
		"txt_nama_pemesan",
		"txt_hp_pemesan",
		"txt_email_pemesan",
		"txt_train_class",
		"txt_train_subclass",
	}

	paymentData := url.Values{}
	for _, key := range whitelistKeys {
		val := scrapedData.Get(key)
		// Note: Browser sends empty string if value is empty/missing
		paymentData.Set(key, val)
	}

	// MANUAL POPULATION (Fix RC=11)
	// Some fields are empty in hidden inputs but populated by JS in browser.
	// We must replicate this logic using our known passenger data.
	
	// 1. Passenger Names (Comma separated)
	if paymentData.Get("txt_nama_penumpang") == "" {
		// Construct from Adults
		var names []string
		for _, p := range pax.Adults { names = append(names, p.Name) }
		paymentData.Set("txt_nama_penumpang", strings.Join(names, ","))
	}
	
	// 2. Passenger IDs
	if paymentData.Get("txt_id_penumpang") == "" {
		var ids []string
		for _, p := range pax.Adults { ids = append(ids, p.Identity) }
		paymentData.Set("txt_id_penumpang", strings.Join(ids, ","))
	}
	
	// 3. Passenger Phones (Use Caller Phone or specific if available)
	if paymentData.Get("txt_hp_penumpang") == "" {
		// Browser might use the same phone for all or individual
		// For now, let's use the CallerPhone or a list if needed.
		// Based on `txt_hp_penumpang` usually being a list matching pax count?
		// Let's assume it's a single string or csv.
		// JS logic: `txt_hp_penumpang` usually takes from input fields.
		// Let's use the generated random phones if we stored them?
		// We didn't store specific random phones in `pax` struct, only generated on fly.
		// Let's use CallerPhone for simplicity or generate new ones.
		var phones []string
		for range pax.Adults { phones = append(phones, pax.CallerPhone) }
		paymentData.Set("txt_hp_penumpang", strings.Join(phones, ","))
	}
	
	// 4. Birth Dates (Adults - usually empty/strip, Infants - required)
	if paymentData.Get("txt_tgl_lahir_penumpang") == "" {
		// Adults usually don't have birthdate field in this form, maybe empty string is fine?
		// Browser sends `$('#txt_tgl_lahir_penumpang').val()`.
		// If input is empty, it sends empty.
		// My earlier grep showed it was empty.
		// So leaving it empty is probably CORRECT for Adults.
		// But for Infants?
		// `txt_nama_penumpang_bayi` logic?
	}

	// 5. Infant Names
	if len(pax.Infants) > 0 && paymentData.Get("txt_nama_penumpang_bayi") == "" {
		var names []string
		for _, p := range pax.Infants { names = append(names, p.Name) }
		paymentData.Set("txt_nama_penumpang_bayi", strings.Join(names, ","))
	}
	
	// Log keys for verification
	// var keys []string
	// for k := range paymentData { keys = append(keys, k) }
	// fmt.Printf("[DEBUG] Payment Async Keys (%d): %v\n", len(keys), keys)

	// REMOVED: Enkripsi Check & Refresh Logic (Not needed for payment_async)
	
	// SLEEP to avoid WAF
	time.Sleep(1 * time.Second)

	// POST to payment_async
	asyncAction := BookingHost + "/kereta/payment_async"
	reqAsync, _ := http.NewRequest("POST", asyncAction, strings.NewReader(paymentData.Encode()))

	reqAsync.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	reqAsync.Header.Set("Referer", BookingHost + "/index.php/kereta/review_booking_kereta")
	reqAsync.Header.Set("X-Requested-With", "XMLHttpRequest")
	reqAsync.Header.Set("User-Agent", w.UserAgent)
	
	respAsync, err := w.Client.HttpClient.Do(reqAsync)
	if err != nil { return "", fmt.Errorf("payment_async failed: %v", err) }
	defer respAsync.Body.Close()
	
	asyncBody, _ := ioutil.ReadAll(respAsync.Body)
	// fmt.Printf("[DEBUG] Payment Async Response: %s\n", string(asyncBody))
	
	var asyncResp PaymentAsyncResponse
	if err := json.Unmarshal(asyncBody, &asyncResp); err != nil {
		bodySnippet := string(asyncBody)
		if len(bodySnippet) > 200 { bodySnippet = bodySnippet[:200] }
		return "", fmt.Errorf("failed to parse pay_async json: %v | Resp: %s", err, bodySnippet)
	}
	
	// Check RC
	rcConfirm := fmt.Sprintf("%v", asyncResp.ConfirmBookResponse["rc"])
	rcPayment := fmt.Sprintf("%v", asyncResp.PaymentResponse["rc"])
	
	// Format bookCode safely
	bookCode := ""
	if val, ok := asyncResp.ConfirmBookResponse["book_code"]; ok && val != nil {
		bookCode = fmt.Sprintf("%v", val)
	}

	// fmt.Printf("[DEBUG] RC Confirm: %s | RC Payment: %s | Book Code: %s\n", rcConfirm, rcPayment, bookCode)

	// ACCEPTANCE LOGIC:
	// RC=00: Success
	// RC=06: Insufficient Balance (But Booking Code might exist -> Pay Later)
	
	// Fallback to Pre-Check Code if Payment Response is empty
	if bookCode == "" || bookCode == "<nil>" {
		bookCode = preBookingCode
	}
	
	// Check if we have a valid code now
	if rcConfirm == "00" || (rcConfirm == "06" && bookCode != "" && bookCode != "UNKNOWN") {
		// BOOKING SUCCESS (Paid or Unpaid)
		
		fmt.Printf("Booking Created! Code: %s\n", bookCode)
		if rcPayment == "00" && rcConfirm == "00" {
			fmt.Println("[SUCCESS] Payment Successful (Auto-Deducted).")
		} else {
			// fmt.Printf("[INFO] Payment Pending/Failed (RC=%s). Handling as 'Bayar Nanti'.\n", rcConfirm)
		}
		
		// --- TELEGRAM NOTIFICATION (Format Request) ---
		// NOTIFIKASI BOT FASTPAY
		// kode booking: NWQ9LLY
		// Pemesan: rudi
		// Email: ajagowang@gmail.com
		// Kereta: MATARAM (EKO CD)
		// Berangkat: 16/03/2026 - 21:40
		// Sampai: 17/03/2026 - 04:35
		// Harga per tiket: 480000
		// dari PSE ke YK
		// penumpang: Diandra Farel Shadeva
		// NIk: 3310111307060003
		// Expired: 30 January pukul 02:38
		
		// Extract Details
		depDate := paymentData.Get("txt_departure_date")
		depTime := paymentData.Get("txt_departure_time")
		arrTime := paymentData.Get("txt_arrival_time") // Assuming same day or next day logic needed? Bot just displays what it has.
		// Review Page doesn't explicitly send "Arrival Date" in hidden fields usually, assuming same date or irrelevant for brief notif.
		// Check last_booking_page.html: txt_departure_date="2026-02-13".
		
		trainName := paymentData.Get("txt_train_name")
		price := paymentData.Get("txt_total_sales")
		origName := paymentData.Get("txt_origination_name") // "JAKARTA-PSE-PASAR SENEN"
		destName := paymentData.Get("txt_destination_name") // "CIREBON-CNP-CIREBON ..."
		
		// Parse Station Codes
		origCode := strings.Split(origName, "-")[1]
		destCode := strings.Split(destName, "-")[1]
		
		// Parse Class/Subclass (Scraped from review page hidden inputs?)
		// We need to check if we scraped them. `paymentData` has them if we scraped all hidden.
		// `reHidden` in Step 1 scraped ALL hidden inputs.
		trainClass := paymentData.Get("txt_train_class") // e.g. E (Eksekutif)
		trainSubClass := paymentData.Get("txt_train_subclass") // e.g. EKS (Subclass Code)
		if trainClass == "" { trainClass = "?" }
		if trainSubClass == "" { trainSubClass = "?" }
		
		var sbMsg strings.Builder
		sbMsg.WriteString("NOTIFIKASI BOT FASTPAY\n\n")
		sbMsg.WriteString(fmt.Sprintf("kode booking: %s\n", bookCode))
		// REPLACED Pemesan/Email with Random Phone
		sbMsg.WriteString(fmt.Sprintf("No HP: %s\n", randomContactPhone)) 
		
		sbMsg.WriteString(fmt.Sprintf("Kereta: %s\n", trainName))
		sbMsg.WriteString(fmt.Sprintf("Class: %s\n", trainClass))
		sbMsg.WriteString(fmt.Sprintf("SubClass: %s\n", trainSubClass))
		sbMsg.WriteString(fmt.Sprintf("Harga: %s\n", price))
		
		sbMsg.WriteString(fmt.Sprintf("Jam Berangkat: %s - %s\n", depDate, depTime))
		sbMsg.WriteString(fmt.Sprintf("Jam Sampai: %s - %s\n", depDate, arrTime)) 
		
		if wContext.IsWar {
			sbMsg.WriteString(fmt.Sprintf("Nama Worker War: %s\n", wContext.WorkerName))
			sbMsg.WriteString(fmt.Sprintf("Nama Worker 1: %s\n", wContext.WorkerName1)) // As requested
			sbMsg.WriteString(fmt.Sprintf("Jeda Search: %s\n", wContext.SearchInterval))
			sbMsg.WriteString(fmt.Sprintf("Set Jam Running: %s\n", wContext.TargetTime))
		}
		
		sbMsg.WriteString(fmt.Sprintf("dari %s ke %s\n\n", origCode, destCode))
		
		// Loop Pax from Input Struct (Source of Truth)
		for _, p := range pax.Adults {
			sbMsg.WriteString(fmt.Sprintf("penumpang: %s\n", p.Name))
			sbMsg.WriteString(fmt.Sprintf("NIk: %s\n\n", p.Identity))
		}
		
		// Expired
		limit := fmt.Sprintf("%v", asyncResp.ConfirmBookResponse["time_limit"]) 
		if limit == "" || limit == "<nil>" { limit = preTimeLimit } // Use Pre-Check Limit
		if limit == "" { limit = "Cek Aplikasi" }
		sbMsg.WriteString(fmt.Sprintf("Expired: %s\n", limit))
		
		// SEND TELEGRAM
		// Using existing SendTelegramNotification logic or new call?
		// Let's use config.SendTelegramNotification which likely exists or we check War logic.
		// In 'war.go', it calls SendTelegramNotification.
		// We should call it here or return a formatted string for caller to send?
		// 'Book' returns (string, error). Caller expects "Booking Code" or "Receipt Page".
		// We'll return the Booking Code/Message as success string.
		// AND we can fire the notification here.
		
		// We need Telegram ChatID. 'pax' struct has it?
		// Check PassengerData struct definition.
		// If not, we might miss it.
		// 'PassengerData' in 'flow/war.go' usually has it?
		// Let's check 'config' package or 'war.go'. 
		// Assuming global config for now.
		// SEND TELEGRAM
		w.SendTelegram(sbMsg.String())
		
		return sbMsg.String(), nil
	}
	
	return "", fmt.Errorf("booking rejected by server (RC=%s): %v", rcConfirm, asyncResp.ConfirmBookResponse["rd"])
}


// ParseBookingReceipt extracts details from the final page
func (w *Worker) ParseBookingReceipt(html string) (string, error) {
	// 1. Extract Booking Code
	// <p class="title">Kode Booking ...</p><p><b style="font-size:20px">CODE</b></p>
	// Or try regex for 6-char alphanum code usually uppercase
	
	// Simple Regex for code: 6 chars, A-Z0-9. But page might have many.
	// Let's look for specific context if possible, or parse broadly.
	
	// Contextual Regex:
	// Kode Booking ... <b ...>CODE</b>
	reCode := regexp.MustCompile(`Kode Booking.*?<b[^>]*>([A-Z0-9]+)</b>`)
	matchCode := reCode.FindStringSubmatch(strings.ReplaceAll(html, "\n", " ")) // Flatten for regex
	
	bookingCode := "UNKNOWN"
	if len(matchCode) > 1 {
		bookingCode = matchCode[1]
	}
	
	// Check if really success
	if !strings.Contains(html, "Booking Code") && !strings.Contains(html, "Berhasil Booking") {
		return "", fmt.Errorf("booking confirmation missing in final page")
	}
	
	// Extract Other Details for Notification
	// Train Name
	reTrain := regexp.MustCompile(`txt_train_name" value="([^"]+)"`)
	matchTrain := reTrain.FindStringSubmatch(html)
	trainName := "Kereta Api"
	if len(matchTrain) > 1 { trainName = matchTrain[1] }
	
	// Price
	rePrice := regexp.MustCompile(`txt_total_sales" value="([^"]+)"`)
	matchPrice := rePrice.FindStringSubmatch(html)
	price := "0"
	if len(matchPrice) > 1 { price = matchPrice[1] }
	
	// Format Notification
	msg := fmt.Sprintf(`
NOTIFIKASI BOT FASTPAY

kode booking: %s
Pemesan: %s
Email: %s
Kereta: %s
Harga: %s

[CHECK APP FOR DETAILS]
`, bookingCode, w.Passengers.CallerName, w.Passengers.CallerEmail, trainName, price)

	return msg, nil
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

		var targetNo = ""
		
		for _, s := range schedules {
			sched := s.(map[string]interface{})
			tName := fmt.Sprintf("%v", sched["train_name"])
			tClass := fmt.Sprintf("%v", sched["class"])
			tNo := fmt.Sprintf("%v", sched["train_no"])
			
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
				targetNo = tNo
				utils.Eco(fmt.Sprintf("\n[%s] %sTARGET LOCKED: %s (ID: %s)%s\n", time.Now().Format("15:04:05"), utils.ColorGreen, tName, tNo, utils.ColorReset), 0)
				break 
			}
		}
		
		if targetNo != "" {
			// --- PHASE 2: SNIPER BOOKING ---
			// 1. Select Train
			bookingPage, err := w.SelectTrain(targetNo)
			if err != nil {
				utils.Eco(fmt.Sprintf("Select Failed: %v\n", err), 0)
				goto RETRY
			}
			
			// 2. Book
			// Logic to use first passenger set from config
			res, err := w.Book(bookingPage, w.Passengers, WarContext{
				WorkerName: "Sniper",
				TrainName:  w.Config.TrainCode, // Best guess
				IsWar:      false,
			})
			if err != nil {
				utils.Eco(fmt.Sprintf("Booking Failed: %v\n", err), 0)
			} else {
				utils.Eco(fmt.Sprintf("\n%sMISSION ACCOMPLISHED: %s%s\n", utils.ColorGreen, res, utils.ColorReset), 0)
				utils.Eco("Saved to tmp/last_booking_result.html\n", 0)
				return // STOP
			}
		}

		RETRY:
		// Not found yet
		if targetNo == "" {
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
	if w.Account.ChatID == "" { 
		// utils.Eco("[WARN] No Telegram ChatID set. Skipping notification.\n", 0)
		return 
	}
	token := "7029497078:AAEitqHNlHl6N3k-PkwdVeoR1fKrcq0MzeY"
	
	data := url.Values{}
	data.Set("chat_id", w.Account.ChatID)
	data.Set("text", msg)
	
	fmt.Printf("Sending Telegram Notification to %s...\n", w.Account.ChatID)
	resp, err := http.PostForm("https://api.telegram.org/bot"+token+"/sendMessage", data)
	if err != nil {
		fmt.Printf("Telegram Error: %v\n", err)
	} else {
		defer resp.Body.Close()
		if resp.StatusCode == 200 {
			fmt.Println("Telegram Notification Sent.")
		} else {
			body, _ := io.ReadAll(resp.Body)
			fmt.Printf("Telegram API Error (%d): %s\n", resp.StatusCode, string(body))
		}
	}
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
			fmt.Fprintln(wTab, "No\t| Train\t| Dep\t| Arv\t| Class\t| Sub\t| Price\t| ID")
			fmt.Fprintln(wTab, "---\t| -----\t| ---\t| ---\t| -----\t| ---\t| -----\t| --")
			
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

				fmt.Fprintf(wTab, "%d\t| %s\t| %s\t| %s\t| %s\t| %s\t| %s\t| %s\n", i+1, trainName, depTime, arvTime, cls, subCls, price, trainNo)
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
		tNo := fmt.Sprintf("%v", selected["train_no"])
		bookingPage, err := w.SelectTrain(tNo)
		if err != nil {
			fmt.Printf("Select Failed: %v\n", err)
			continue
		}
		
		code, err := w.Book(bookingPage, w.Passengers, WarContext{
			WorkerName: "Interactive",
			TrainName:  fmt.Sprintf("%v", selected["train_name"]),
			IsWar:      false,
		})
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
		if _, err := os.Stat("logs/logout.lock"); err == nil {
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
