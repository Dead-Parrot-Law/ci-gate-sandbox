package main

import (
	"fmt"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

type Finding struct {
	Name, Severity, Message string
}

// check fetches one URL and evaluates its response headers.
func check(url string) ([]Finding, error) {
	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("unexpected HTTP status: %s", resp.Status)
	}
	h := resp.Header
	https := resp.Request.URL.Scheme == "https"
	var results []Finding
	add := func(name, severity string, ok bool, message string) {
		if ok {
			results = append(results, Finding{name, "PASS", "Policy satisfied"})
		} else {
			results = append(results, Finding{name, severity, message})
		}
	}
	// Parse CSP directives rather than searching the entire header for a word.
	csp := map[string][]string{}
	for _, part := range strings.Split(h.Get("Content-Security-Policy"), ";") {
		fields := strings.Fields(part)
		if len(fields) > 0 {
			if _, exists := csp[fields[0]]; !exists {
				csp[fields[0]] = fields[1:]
			}
		}
	}
	scripts, ok := csp["script-src"]
	if !ok {
		scripts = csp["default-src"]
	}
	safe := len(scripts) > 0
	for _, source := range scripts {
		switch strings.ToLower(source) {
		case "*", "http:", "https:", "data:", "'unsafe-inline'", "'unsafe-eval'":
			safe = false
		}
	}
	add("CSP", "HIGH", safe, "Missing or overly permissive script policy")
	if https {
		age := int64(0)
		for _, part := range strings.Split(h.Get("Strict-Transport-Security"), ";") {
			key, value, found := strings.Cut(strings.TrimSpace(part), "=")
			if found && strings.EqualFold(key, "max-age") {
				age, _ = strconv.ParseInt(strings.Trim(value, "\""), 10, 64)
				break
			}
		}
		add("HSTS", "HIGH", age >= 31536000, "Missing or max-age below one year")
	} else {
		results = append(results, Finding{"HSTS", "SKIP", "HTTP target"})
	}
	add("X-Content-Type-Options", "MEDIUM", strings.EqualFold(strings.TrimSpace(h.Get("X-Content-Type-Options")), "nosniff"), "Expected nosniff")
	ref := strings.ToLower(strings.TrimSpace(h.Get("Referrer-Policy")))
	add("Referrer-Policy", "MEDIUM", ref == "no-referrer" || ref == "same-origin" || ref == "strict-origin" || ref == "strict-origin-when-cross-origin", "Missing or not in approved policy list")
	frames, exists := csp["frame-ancestors"]
	frameSafe := len(frames) == 1 && (frames[0] == "'none'" || frames[0] == "'self'")
	if !exists {
		xfo := strings.ToUpper(strings.TrimSpace(h.Get("X-Frame-Options")))
		frameSafe = xfo == "DENY" || xfo == "SAMEORIGIN"
	}
	add("Frame protection", "HIGH", frameSafe, "Missing or weak frame protection")
	cookies := resp.Cookies()
	if len(cookies) == 0 {
		results = append(results, Finding{"Cookies", "SKIP", "No parsed cookies returned"})
	}
	for _, cookie := range cookies {
		name := "Cookie " + cookie.Name
		add(name+" HttpOnly", "HIGH", cookie.HttpOnly, "HttpOnly missing")
		if https || cookie.SameSite == http.SameSiteNoneMode {
			add(name+" Secure", "HIGH", cookie.Secure, "Secure missing")
		}
		add(name+" SameSite", "MEDIUM", cookie.SameSite == http.SameSiteStrictMode || cookie.SameSite == http.SameSiteLaxMode || (cookie.SameSite == http.SameSiteNoneMode && cookie.Secure), "Missing or invalid SameSite policy")
	}
	return results, nil
}

func run(urls []string) int {
	if len(urls) == 0 {
		fmt.Println("Usage: headercheck URL [URL ...]")
		return 2
	}
	failed := false
	for _, url := range urls {
		fmt.Println("\nScanning:", url)
		results, err := check(url)
		if err != nil {
			fmt.Println("ERROR:", err)
			failed = true
			continue
		}
		for _, result := range results {
			fmt.Printf("%-7s %-28s %s\n", result.Severity, result.Name, result.Message)
			if result.Severity == "HIGH" {
				failed = true
			}
		}
	}
	if failed {
		fmt.Println("\nResult: FAILED")
		return 1
	}
	fmt.Println("\nResult: PASSED")
	return 0
}

func main() { os.Exit(run(os.Args[1:])) }
