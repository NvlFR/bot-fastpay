package flow

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"bot_kai/pkg/utils"
)

// Login performs the FastPay login flow
func (w *Worker) Login() error {
	utils.Eco(fmt.Sprintf("[%d] Logging in as %s...\n", w.TaskID, w.Account.PhoneNumber), 5*time.Millisecond)

	// 1. Visit Main Page to get Initial Cookies (Fingerprint, Session, etc)
	if err := w.VisitMainPage(); err != nil {
		fmt.Printf("[WARN] Failed to visit main page: %v\n", err)
	}

	// 2. Perform Login Check
	return w.performLogin(0)
}

func (w *Worker) VisitMainPage() error {
	headers := map[string]string{
		"User-Agent": w.UserAgent,
	}
	_, err := w.Client.Request("GET", Host+"/", headers, nil)
	return err
}

func (w *Worker) performLogin(retry int) error {
	if retry > 3 {
		return fmt.Errorf("max login retries exceeded")
	}

	endpoint := Host + "/main/check_login"
	data := url.Values{}
	data.Set("outlet", w.Account.PhoneNumber)
	data.Set("pin", w.Account.Pin)
	data.Set("tipe", "0")
	// Fake request location
	data.Set("lat", "")
	data.Set("lon", "")
	data.Set("city", "")
	data.Set("region", "")

	headers := w.Headers(true, "", "") // true = AJAX (X-Requested-With)

	res, err := w.Client.Request("POST", endpoint, headers, []byte(data.Encode()))
	if err != nil {
		return err
	}
    fmt.Printf("[DEBUG] Login Response: %s\n", res)

	var parsed map[string]interface{}
	if err := json.Unmarshal([]byte(res), &parsed); err != nil {
		return fmt.Errorf("invalid json response from check_login: %v | Body: %s", err, res)
	}

	// Response Code Check
	rc, _ := parsed["response_code"].(string)
	desc, _ := parsed["description"].(string)
	
	// Fallback keys
	if rc == "" {
		rc, _ = parsed["rc"].(string)
	}
	if desc == "" {
		desc, _ = parsed["keterangan"].(string)
	}
	
	// Case 00: Direct Success
	if rc == "00" {
		utils.Eco(fmt.Sprintf("[%d] Login Success! Msg: %s\n", w.TaskID, desc), 5*time.Millisecond)
		w.saveCookieToDisk()
		return nil
	}

	// Case 33 OR 01: OTP Required
	if rc == "33" || rc == "01" {
		enc, _ := parsed["enc"].(string)
		utils.Eco(fmt.Sprintf("[%d] OTP Required (RC=%s). Msg: %s\n", w.TaskID, rc, desc), 5*time.Millisecond)
		return w.handleOtpFlow(enc)
	}

	// Case 423: Limit?
	if rc == "423" {
		return fmt.Errorf("login status: %s (Limit Reached?)", rc)
	}

	return fmt.Errorf("login failed: [%s] %s", rc, desc)
}

func (w *Worker) handleOtpFlow(enc string) error {
	// 1. Select Method (Default WA)
	via := "wa"
	
	fmt.Printf("[%d] Requesting OTP via %s (Enc: %s)...\n", w.TaskID, via, enc[:10]+"...")
	
	// POST /main/request_otp_wa
	endpoint := fmt.Sprintf("%s/main/request_otp_%s", Host, via)
	headers := w.Headers(true, "", "")
	
	data := url.Values{}
	data.Set("outlet", w.Account.PhoneNumber)
	data.Set("enc", enc)
	
	res, err := w.Client.Request("POST", endpoint, headers, []byte(data.Encode()))
	if err != nil {
		return fmt.Errorf("failed to send otp: %v", err)
	}
	
	// Check response from Send OTP
	fmt.Printf("[%d] OTP Request Response: %s\n", w.TaskID, res)
	
	// Check RC
	if strings.Contains(res, `"response_code":"2"`) || strings.Contains(res, `"rc":"2"`) || strings.Contains(res, `"rc":"02"`) {
		fmt.Printf(" [WARN] WA Failed (RC=2). Trying SMS...\n")
		// Fallback SMS
		via = "sms"
		endpoint = fmt.Sprintf("%s/main/request_otp_%s", Host, via)
		res, _ = w.Client.Request("POST", endpoint, headers, []byte(data.Encode()))
		fmt.Printf("[%d] OTP SMS Response: %s\n", w.TaskID, res)
	}

	// 2. Prompt User for OTP
	fmt.Printf("[%d] Enter OTP (Check WhatsApp): ", w.TaskID)
	var otpKey string
	if _, err := fmt.Scanln(&otpKey); err != nil {
	    // Handle potential scan error if user just hits enter, though Scanln usually blocks.
	    // If Scanln fails, we can't proceed.
	    return fmt.Errorf("failed to read OTP input: %v", err)
	}
	
	// 3. Confirm Key
	// POST /main/confirm_key
	// data: key, via
	endpointConfirm := Host + "/main/confirm_key"
	confirmData := url.Values{}
	confirmData.Set("key", otpKey)
	confirmData.Set("via", via)
	
	resConfirm, err := w.Client.Request("POST", endpointConfirm, headers, []byte(confirmData.Encode()))
	if err != nil {
		return fmt.Errorf("confirm_key error: %v", err)
	}
	
	fmt.Printf("[%d] Confirm Response: %s\n", w.TaskID, resConfirm)
	
	var parsed map[string]interface{}
	json.Unmarshal([]byte(resConfirm), &parsed)
	
	rc, _ := parsed["rc"].(string)
	// Check for "00"
	if rc == "00" {
		utils.Eco(fmt.Sprintf("[%d] OTP Verified! Login Completing...\n", w.TaskID), 10*time.Millisecond)
		w.saveCookieToDisk()
		return nil
	}
	
	return fmt.Errorf("OTP Verification Failed. RC: %s", rc)
}

// Signout performs logout
func (w *Worker) Signout(csrf string) {
	endpoint := Host + "/logout"
	headers := w.Headers(false, "", "") // Normal GET
	w.Client.Request("GET", endpoint, headers, nil)
}

// Internal helper to save session without locking (use when already locked)
func (w *Worker) saveCookieToDiskInternal() {
	var allCookies []*http.Cookie
	
	uAuth, _ := url.Parse(AuthHost)
	allCookies = append(allCookies, w.Client.HttpClient.Jar.Cookies(uAuth)...)
	
	uBook, _ := url.Parse(BookingHost)
	allCookies = append(allCookies, w.Client.HttpClient.Jar.Cookies(uBook)...)

	// Save ALL cookies
	var cookieStrs []string
	seen := make(map[string]bool)
	
	for _, c := range allCookies {
		key := c.Name + "=" + c.Value
		if seen[key] { continue }
		seen[key] = true
		
		cookieStrs = append(cookieStrs, key)
	}
	
	if len(cookieStrs) > 0 {
		fullCookie := strings.Join(cookieStrs, "; ")
		
		// Save as JSON with UA
		sessionData := map[string]string{
			"cookie": fullCookie,
			"ua":     w.UserAgent,
		}
		jsonBytes, _ := json.Marshal(sessionData)
		err := ioutil.WriteFile("logs/active_session.json", jsonBytes, 0644)
		if err != nil {
			fmt.Printf("[DEBUG] Failed to save active_session.json: %v\n", err)
		} else {
			fmt.Printf("[DEBUG] Session Saved! (%d cookies) to logs/active_session.json\n", len(cookieStrs))
		}
	} else {
		fmt.Println("[DEBUG] Warning: No cookies found to save!")
	}
}

// Helper to save session with locking
func (w *Worker) saveCookieToDisk() {
	SessionMutex.Lock()
	defer SessionMutex.Unlock()
	w.saveCookieToDiskInternal()
}

// BridgeLogin performs the SSO handshake from Loket2 to Tiket
func (w *Worker) BridgeLogin() error {
	SessionMutex.Lock()
	defer SessionMutex.Unlock()

	// utils.Eco(fmt.Sprintf("[%d] Bridging Session to Tiket FastPay...\n", w.TaskID), 5*time.Millisecond)

	// 1. Get the Redirect Page (Handshake trigger)
	// Browser uses: https://loket2-fastpay.bmsecure.id/main/travel/kereta
	// With Referer: https://loket2-fastpay.bmsecure.id/main/dashboard (or root)
	endpoint := AuthHost + "/main/travel/kereta"
	headers := w.Headers(false, "", "")
	headers["Referer"] = AuthHost + "/"
	
	res, err := w.Client.Request("GET", endpoint, headers, nil)
	if err != nil {
		return fmt.Errorf("bridge fetch failed: %v", err)
	}

	// 2. Extract Token and Action
	// Token: name="token_fastravel" value="..."
	// FastPay sometimes uses weird quoting like value='"token"'
	reToken := regexp.MustCompile(`token_fastravel["'][^>]*value=["']([^>]+)["']`)
	matchToken := reToken.FindStringSubmatch(res)
	
	if len(matchToken) < 2 {
		// Try alternative order (value before name)
		reTokenAlt := regexp.MustCompile(`value=["']([^"']+)["'][^>]*token_fastravel`)
		matchToken = reTokenAlt.FindStringSubmatch(res)
	}

	if len(matchToken) < 2 {
		// Dump for debug
		ioutil.WriteFile("logs/bridge_fail_dump.html", []byte(res), 0644)
		return fmt.Errorf("bridge token not found in response (dump saved)")
	}
	
	// Clean the token (FastPay sometimes wraps it in extra quotes)
	token := strings.Trim(matchToken[1], "\"' ")
	
	// Action: action="..."
	actionStart := strings.Index(res, "action=\"") + 8
	actionEnd := strings.Index(res[actionStart:], "\"")
	actionUrl := res[actionStart : actionStart+actionEnd]
	
	// Fix double slash if present (e.g. //login)
	actionUrl = strings.Replace(actionUrl, ".id//login", ".id/login", 1)
	
	// 3. Post Token
	data := url.Values{}
	data.Set("token_fastravel", token)
	
	// Header must match form submit
	headersPost := w.Headers(false, "", "")
	headersPost["User-Agent"] = w.UserAgent // CRITICAL: Must match original session UA
	headersPost["Content-Type"] = "application/x-www-form-urlencoded"
	headersPost["Referer"] = endpoint
	
	resPost, err := w.Client.Request("POST", actionUrl, headersPost, []byte(data.Encode()))
	if err != nil {
		fmt.Printf("[WARN] Bridge Post Error: %v\n", err)
	}
	
	// Check for SUCCESS markers
	// If successful, we should see "Logout" or the search page "Hasil Pencarian"
	if strings.Contains(resPost, "Logout") || strings.Contains(resPost, "kereta") {
		w.saveCookieToDiskInternal() // USE INTERNAL (Already Locked)
		return nil
	}
	
	if strings.Contains(resPost, "mode kunci otomatis") {
		return fmt.Errorf("bridge failed: SESSION LOCKED by server")
	}
	
	return nil
}

// CheckSession verifies if we are still logged in
func (w *Worker) CheckSession() error {
	// Access main page
	endpoint := AuthHost + "/"
	headers := w.Headers(false, "", "") 
	
	res, err := w.Client.Request("GET", endpoint, headers, nil)
	if err != nil {
		return err
	}
	
	// If response contains the login form ID, we are NOT logged in
	if strings.Contains(res, "id=\"login-form\"") || strings.Contains(res, "name=\"txt_id\"") {
		return fmt.Errorf("session invalid (login form detected)")
	}
	
	// If we see "Logout" or "Keluar", we are logged in
	if strings.Contains(strings.ToLower(res), "logout") || strings.Contains(strings.ToLower(res), "keluar") {
		// Deep Check: Verify Booking Host (Catch Session Lock)
		if err := w.VisitDashboard(); err != nil {
			return fmt.Errorf("session invalid/locked on booking host: %v", err)
		}
		return nil
	}
	
	// Fallback: If we don't see login form, assume valid (risky but okay for now)
	return nil
}

// VisitDashboard accesses the Booking Host dashboard to ensure session is active
func (w *Worker) VisitDashboard() error {
	endpoint := BookingHost + "/" 
	
	// Ensure we use valid headers/cookies
	// Use headers similar to what Search uses
	req, err := http.NewRequest("GET", endpoint, nil)
	if err != nil { return err }
	
	req.Header.Set("User-Agent", w.UserAgent)
	req.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,image/avif,image/webp,*/*;q=0.8")
	req.Header.Set("Referer", AuthHost+"/")
	
	// Sync cookies if needed (though Jar handles it)
	u, _ := url.Parse(BookingHost)
	cookies := w.Client.HttpClient.Jar.Cookies(u)
	if len(cookies) > 0 {
		w.Client.HttpClient.Jar.SetCookies(u, cookies)
	}

	// fmt.Printf("[INFO] Visiting Dashboard (%s) to warm-up session...\n", endpoint)
	resp, err := w.Client.HttpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	
	// Read body to detect lock
	scanner := bufio.NewScanner(resp.Body)
	var sb strings.Builder
	for scanner.Scan() { sb.WriteString(scanner.Text() + "\n") }
	html := sb.String()

	if strings.Contains(html, "mode kunci otomatis") || strings.Contains(html, "halaman reservasi Anda akan terkunci") {
		// fmt.Printf("[WARN] Dashboard Access: SESSION LOCKED! Saving dump to logs/dashboard_lock_dump.html\n")
		ioutil.WriteFile("logs/dashboard_lock_dump.html", []byte(html), 0644)
		// Optional: We can return error to trigger re-bridge if the caller handles it
		return fmt.Errorf("dashboard locked")
	}
	
	return nil
}
