package flow

import (
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/launcher"
	"github.com/go-rod/rod/lib/proto"
)

// BrowserEngine manages the go-rod browser instance and tabs
type BrowserEngine struct {
	Browser   *rod.Browser
	Pages     map[string]*rod.Page // key: target identity (Name-Time-Class)
	Mutex     sync.Mutex
	Headless  bool
	UserAgent string // Global UA for all tabs
}

func NewBrowserEngine(headless bool) *BrowserEngine {
	return &BrowserEngine{
		Pages:    make(map[string]*rod.Page),
		Headless: headless,
	}
}

func (be *BrowserEngine) Init() error {
	l := launcher.New().Headless(be.Headless).Set("no-sandbox")
	
	url, err := l.Launch()
	if err != nil {
		return err
	}

	be.Browser = rod.New().ControlURL(url).MustConnect()
	return nil
}

// OpenSearchPage opens the kereta search page and handles initial login if needed
func (be *BrowserEngine) OpenSearchPage(cookie, ua string) (*rod.Page, error) {
	// Use default UA if not provided
	if ua == "" {
		ua = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/121.0.0.0 Safari/537.36"
	}
	be.UserAgent = ua // Store globally for NewPage use

	// PRO RITUAL: Create page without URL first to set UA and Cookies
	page := be.NewPage() // Use the new UA-aware constructor
	page.MustSetUserAgent(&proto.NetworkSetUserAgentOverride{
		UserAgent: ua,
	})

	// Inject cookies if provided
	if cookie != "" {
		parts := strings.Split(cookie, "; ")
		var cookieParams []*proto.NetworkCookieParam
		
		// Temporary map to handle duplicate names (prioritize long serialized ones)
		cookieMap := make(map[string]string)
		for _, p := range parts {
			kv := strings.SplitN(p, "=", 2)
			if len(kv) == 2 {
				name := strings.TrimSpace(kv[0])
				val := strings.TrimSpace(kv[1])
				
				// If we already have this cookie name, only replace if the new value is longer (likely serialized PHP)
				if existing, ok := cookieMap[name]; ok {
					if len(val) > len(existing) {
						cookieMap[name] = val
					}
				} else {
					cookieMap[name] = val
				}
			}
		}

		for name, val := range cookieMap {
			// Apply to broad domain
			cookieParams = append(cookieParams, &proto.NetworkCookieParam{
				Name: name, Value: val, Domain: ".bmsecure.id", Path: "/",
			})
			
			// Also apply explicitly to portals
			cookieParams = append(cookieParams, &proto.NetworkCookieParam{
				Name: name, Value: val, Domain: "loket2-fastpay.bmsecure.id", Path: "/",
			})

			// SPECIAL FIX: Transition ci_session <-> ci_sessions
			if name == "ci_sessions" {
				cookieParams = append(cookieParams, &proto.NetworkCookieParam{
					Name: "ci_session", Value: val, Domain: ".bmsecure.id", Path: "/",
				})
			} else if name == "ci_session" {
				cookieParams = append(cookieParams, &proto.NetworkCookieParam{
					Name: "ci_sessions", Value: val, Domain: ".bmsecure.id", Path: "/",
				})
			}
		}
		page.MustSetCookies(cookieParams...)
	}

	// Now navigate AFTER identification is set
	page.MustNavigate(AuthHost + "/")
	page.MustWaitStable()
	time.Sleep(1 * time.Second) // Let backend sync
	
	page.MustNavigate(BookingHost + "/kereta")
	page.MustWaitStable()
	
	// Double Check: If redirected to login, try once more with explicit AuthHost
	if strings.Contains(page.MustInfo().URL, "/login") {
		page.MustNavigate(AuthHost + "/")
		page.MustWaitStable()
		page.MustNavigate(BookingHost + "/kereta")
	}

	return page, nil
}

// NewPage creates a new page with the global User-Agent already set
func (be *BrowserEngine) NewPage(url ...string) *rod.Page {
	page := be.Browser.MustPage(url...)
	if be.UserAgent != "" {
		page.MustSetUserAgent(&proto.NetworkSetUserAgentOverride{
			UserAgent: be.UserAgent,
		})
	}
	return page
}

// ResetSearch navigates back to the station choice page to clear state
func (be *BrowserEngine) ResetSearch(page *rod.Page) error {
	// Re-navigate to the base search page
	page.MustNavigate(BookingHost + "/kereta")
	page.MustWaitLoad()
	return nil
}

// InputSearchDetails performs the re-inputting of station and date via JS
func (be *BrowserEngine) InputSearchDetails(page *rod.Page, origin, destination, date string) error {
	js := fmt.Sprintf(`() => {
		function triggerEvent(el, type) {
			var e = document.createEvent('HTMLEvents');
			e.initEvent(type, true, true);
			el.dispatchEvent(e);
		}

		function setValue(id, value) {
			let el = document.getElementById(id);
			if (!el) return;
			
			if (window.jQuery && jQuery.fn.select2) {
				let $el = jQuery(el);
				let targetValue = "";
				$el.find("option").each(function() {
					let optVal = jQuery(this).val();
					if (optVal.startsWith(value + "|")) {
						targetValue = optVal;
						return false;
					}
				});

				if (targetValue) {
					$el.val(targetValue).trigger('change');
					return;
				}
				
				let found = false;
				$el.find("option").each(function() {
					if (jQuery(this).text().toUpperCase().includes(value.toUpperCase())) {
						jQuery(this).prop('selected', true);
						$el.trigger('change');
						found = true;
						return false;
					}
				});
				if (found) return;
			}

			el.value = value;
			triggerEvent(el, 'change');
		}

		setValue('txt_origin_kereta', '%s');
		setValue('txt_destination_kereta', '%s');
		
		let tgl = document.getElementById('txt_tgl_berangkat');
		if (tgl) {
			tgl.value = '%s'; 
			triggerEvent(tgl, 'change');
		}

		// Set default counts if missing
		let dewasa = document.getElementById('cbo_jml_dewasa');
		if (dewasa && !dewasa.value) { dewasa.value = '1'; triggerEvent(dewasa, 'change'); }
		
		let bayi = document.getElementById('cbo_jml_bayi');
		if (bayi && !bayi.value) { bayi.value = '0'; triggerEvent(bayi, 'change'); }

		// Click search button
		let btn = document.querySelector('button.btn-danger');
		if (btn) {
			btn.click();
		} else {
			let buttons = document.querySelectorAll('button');
			for (let b of buttons) {
				if (b.innerText.includes('CARI')) {
					b.click();
					break;
				}
			}
		}
	}`, origin, destination, date)

	_, err := page.Eval(js)
	return err
}

// ExtractResults parses the schedules from the result table
func (be *BrowserEngine) ExtractResults(page *rod.Page) ([]map[string]interface{}, error) {
	// 1. Detect Logout/Redirect
	currURL := page.MustInfo().URL
	if strings.Contains(currURL, "admin/logout") || strings.Contains(currURL, "/login") {
		return nil, fmt.Errorf("SESSION_EXPIRED")
	}

	js := `() => {
		// Detect "Mode Kunci Otomatis" overlay or text
		if (document.body.innerText.includes("Mode Kunci Otomatis") || 
			document.body.innerText.includes("reservasi Anda akan terkunci")) {
			return "SESSION_EXPIRED";
		}

		let results = [];
		// FastPay search result table ID is #datatable
		let rows = document.querySelectorAll('table#datatable tbody tr');
		rows.forEach(row => {
			let cells = row.querySelectorAll('td');
			// Data rows usually have 6-7 cells
			if (cells.length >= 6) {
				let tNameEl = row.querySelector('p.kereta');
				let tClassEl = row.querySelector('p.bandara');
				let tTimeEl = row.querySelector('p.clock');
				let tQuotaEl = row.querySelector('p.clock.blue');
				if (!tQuotaEl) tQuotaEl = row.querySelector('p.clock.red');
				
				let tName = tNameEl ? tNameEl.innerText.trim() : "";
				let tClass = tClassEl ? tClassEl.innerText.trim() : "";
				let tTime = tTimeEl ? tTimeEl.innerText.trim() : "";
				let tQuota = tQuotaEl ? tQuotaEl.innerText.trim() : "0";
				
				let tID = "";
				let inputID = row.querySelector('input[name="txt_train_no"]');
				if (inputID) tID = inputID.value;

				let available = row.querySelector('button[type="submit"]') !== null && tQuota !== "0" && !tQuota.toLowerCase().includes('habis');

				results.push({
					"train_name": tName,
					"class": tClass,
					"dep_time": tTime,
					"quota": tQuota,
					"train_no": tID,
					"available": available
				});
			}
		});
		return results;
	}`

	res, err := page.Eval(js)
	if err != nil { return nil, err }
	
	// Check for string return (Error Signal)
	var errSignal string
	if err := res.Value.Unmarshal(&errSignal); err == nil && errSignal == "SESSION_EXPIRED" {
		return nil, fmt.Errorf("SESSION_EXPIRED")
	}

	// Convert result to slice of maps
	var schedules []map[string]interface{}
	// Need to handle the return value from go-rod Eval
	// Rod's Eval returns a Result which can be unmarshaled
	err = res.Value.Unmarshal(&schedules)
	return schedules, err
}

// GetCookies retrieves cookies from the current page for HTTP client use
func (be *BrowserEngine) GetCookies(page *rod.Page) string {
	cookies := page.MustCookies()
	var parts []string
	for _, c := range cookies {
		parts = append(parts, fmt.Sprintf("%s=%s", c.Name, c.Value))
	}
	return strings.Join(parts, "; ")
}
