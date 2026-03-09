package main

import (
	"encoding/csv"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"os"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"text/tabwriter"
	"time"

	"github.com/PuerkitoBio/goquery"
)

// Config defines the monitoring parameters
var (
	TargetPrice = 160.0
	SearchQuery = "Crucial Ballistix 32GB"
	BaseURL     = "https://www.ebay.fr/sch/i.html?_nkw="
	CSVFile     = "results.csv"
	MinDelay    = 45  // Seconds
	MaxDelay    = 120 // Seconds
)

// TargetKeywords helps filter specific models
// Ref: BL2K16G32C16U4B, BL2K16G32C16U4BL, BL2K16G32C16
var TargetKeywords = []string{
	"BL2K16G32C16", // Covers most variations
	"32GB",
	"32 Go",
	"2x16",
}

// Result represents a found item
type Result struct {
	Title    string
	Price    float64
	Currency string
	URL      string
	FoundAt  string
	Source   string
}

// UserAgents to rotate
var UserAgents = []string{
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/115.0.0.0 Safari/537.36",
	"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/114.0.0.0 Safari/537.36",
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:109.0) Gecko/20100101 Firefox/115.0",
	"Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/113.0.0.0 Safari/537.36",
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/126.0.0.0 Safari/537.36",
	"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.4 Safari/605.1.15",
}

func main() {
	// Go 1.20+ automatically seeds global math/rand, so no need for rand.Seed()

	fmt.Println("========================================")
	fmt.Println("      RAM Monitor - Crucial Ballistix   ")
	fmt.Println("========================================")
	fmt.Printf("Target: %s\n", SearchQuery)
	fmt.Printf("Max Price: %.2f EUR\n", TargetPrice)
	fmt.Printf("Output: Console & %s\n", CSVFile)
	fmt.Println("Press Ctrl+C to stop.")
	fmt.Println("========================================")

	// Ensure CSV exists with headers
	initCSV()

	consecutiveFailures := 0

	for {
		results, err := scrapeEbay()

		if err != nil {
			log.Printf("Warning: %v", err)
			consecutiveFailures++
			if consecutiveFailures > 3 {
				fmt.Println("\n[!] Multiple consecutive failures detected.")
				fmt.Println("[!] You might be blocked by eBay's bot protection.")
				fmt.Println("[!] Tip: Try running this from a different IP (e.g. residential home connection) or wait a few hours.")
			}
		} else {
			consecutiveFailures = 0
			if len(results) > 0 {
				fmt.Printf("\n[%s] Found %d items:\n", time.Now().Format("15:04:05"), len(results))
				displayResults(results)
				saveToCSV(results)
			} else {
				fmt.Printf("\n[%s] No items found matching criteria (< %.2f EUR).\n", time.Now().Format("15:04:05"), TargetPrice)
			}
		}

		// Random delay
		delay := rand.Intn(MaxDelay-MinDelay) + MinDelay
		fmt.Printf("Sleeping for %d seconds...\n", delay)
		time.Sleep(time.Duration(delay) * time.Second)
	}
}

func scrapeEbay() ([]Result, error) {
	var results []Result

	// Construct URL
	// _sop=15 sorts by Price + Shipping: lowest first usually
	query := strings.ReplaceAll(SearchQuery, " ", "+")
	url := BaseURL + query + "&_sacat=0&_sop=15"

	client := &http.Client{
		Timeout: 30 * time.Second,
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return results, fmt.Errorf("error creating request: %v", err)
	}

	// Randomized Headers to look like a real browser
	ua := UserAgents[rand.Intn(len(UserAgents))]
	req.Header.Set("User-Agent", ua)
	req.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,image/avif,image/webp,image/apng,*/*;q=0.8,application/signed-exchange;v=b3;q=0.7")
	req.Header.Set("Accept-Language", "fr-FR,fr;q=0.9,en-US;q=0.8,en;q=0.7")
	req.Header.Set("Referer", "https://www.google.com/")
	req.Header.Set("Cache-Control", "max-age=0")
	req.Header.Set("Connection", "keep-alive")
	req.Header.Set("Upgrade-Insecure-Requests", "1")
	req.Header.Set("Sec-Fetch-Dest", "document")
	req.Header.Set("Sec-Fetch-Mode", "navigate")
	req.Header.Set("Sec-Fetch-Site", "none")
	req.Header.Set("Sec-Fetch-User", "?1")

	resp, err := client.Do(req)
	if err != nil {
		return results, fmt.Errorf("error fetching URL: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return results, fmt.Errorf("HTTP error: status code %d", resp.StatusCode)
	}

	doc, err := goquery.NewDocumentFromReader(resp.Body)
	if err != nil {
		return results, fmt.Errorf("error parsing HTML: %v", err)
	}

	// Check for Bot Detection / Challenge
	// Common signs: Title "Vérification de votre navigateur", "Access Denied", "Security Measure"
	pageTitle := strings.TrimSpace(doc.Find("title").Text())
	if strings.Contains(pageTitle, "Vérification") ||
		strings.Contains(pageTitle, "Security Measure") ||
		strings.Contains(pageTitle, "Access Denied") {
		return results, fmt.Errorf("eBay Bot Protection triggered (Title: %s)", pageTitle)
	}

	// Parsing Items
	// eBay dynamically switches between two structures: ".s-item" (legacy/list view) and ".s-card" (new tile view).
	// We define selector sets for both.
	type SelectorSet struct {
		Container string
		Title     string
		Price     string
		Link      string
	}

	sets := []SelectorSet{
		{".s-item", ".s-item__title", ".s-item__price", ".s-item__link"},
		{".s-card", ".s-card__title", ".s-card__price", ".s-card__link"},
	}

	var activeSet SelectorSet
	foundSet := false

	// Detect which structure is present
	for _, set := range sets {
		if doc.Find(set.Container).Length() > 0 {
			activeSet = set
			foundSet = true
			break
		}
	}

	if !foundSet {
		// Just a debug log, not a hard error, but suspicious
		// Check if we are on a "No results" page or a challenge page that wasn't caught by title
		bodyText := doc.Text()
		if strings.Contains(bodyText, "challenge") || strings.Contains(bodyText, "captcha") {
			return results, fmt.Errorf("eBay Bot Protection triggered (Hidden content)")
		}
		// Genuine 0 results or structure changed significantly
		return results, nil
	}

	items := doc.Find(activeSet.Container)
	items.Each(func(i int, s *goquery.Selection) {
		title := strings.TrimSpace(s.Find(activeSet.Title).Text())
		priceStr := strings.TrimSpace(s.Find(activeSet.Price).Text())
		link, _ := s.Find(activeSet.Link).Attr("href")

		// Ignore "Shop on eBay" header items or empty ones
		if title == "" || priceStr == "" || strings.Contains(strings.ToLower(title), "shop on ebay") {
			return
		}

		// Filter by keywords
		if !containsKeywords(title) {
			return
		}

		// Parse price
		price, currency := parsePrice(priceStr)

		// Filter by price logic
		if price > 0 && price <= TargetPrice {
			results = append(results, Result{
				Title:    title,
				Price:    price,
				Currency: currency,
				URL:      link,
				FoundAt:  time.Now().Format("2006-01-02 15:04:05"),
				Source:   "eBay",
			})
		}
	})

	return results, nil
}

func containsKeywords(title string) bool {
	lowerTitle := strings.ToLower(title)

	// Must contain "Ballistix"
	if !strings.Contains(lowerTitle, "ballistix") {
		return false
	}

	// Must contain indication of 32GB
	// Variations: "32GB", "32 Go", "2x16", "2 x 16"
	is32GB := false
	if strings.Contains(lowerTitle, "32gb") ||
		strings.Contains(lowerTitle, "32 gb") ||
		strings.Contains(lowerTitle, "32go") ||
		strings.Contains(lowerTitle, "32 go") ||
		strings.Contains(lowerTitle, "2x16") ||
		strings.Contains(lowerTitle, "2 x 16") {
		is32GB = true
	}

	return is32GB
}

func parsePrice(priceStr string) (float64, string) {
	// eBay prices often look like "145,00 EUR", "EUR 145.00" or ranges like "EUR 145.00 to EUR 160.00"
	// The regex logic below naturally picks the first number found, effectively handling ranges by taking the lower bound.

	// Regex to find the first valid number.
	// Matches: "123", "123,45", "123.45"
	// We use `[0-9]+` followed optionally by `[.,]` and more digits.
	re := regexp.MustCompile(`[0-9]+([.,][0-9]+)?`)
	match := re.FindString(priceStr)

	if match == "" {
		return 0, ""
	}

	// Normalize decimal separator (replace comma with dot)
	normalized := strings.Replace(match, ",", ".", -1)
	val, err := strconv.ParseFloat(normalized, 64)
	if err != nil {
		return 0, ""
	}

	return val, "EUR"
}

var csvMutex sync.Mutex

func initCSV() {
	csvMutex.Lock()
	defer csvMutex.Unlock()
	if _, err := os.Stat(CSVFile); os.IsNotExist(err) {
		file, err := os.Create(CSVFile)
		if err != nil {
			log.Fatalf("Cannot create CSV file: %v", err)
		}
		defer file.Close()

		writer := csv.NewWriter(file)
		writer.Write([]string{"Date", "Source", "Title", "Price", "Link"})
		writer.Flush()
	}
}

func saveToCSV(results []Result) {
	csvMutex.Lock()
	defer csvMutex.Unlock()

	var file *os.File
	var err error
	for retries := 0; retries < 5; retries++ {
		file, err = os.OpenFile(CSVFile, os.O_APPEND|os.O_WRONLY, 0644)
		if err == nil {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if err != nil {
		log.Printf("Error opening CSV after retries: %v", err)
		return
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	for _, r := range results {
		writer.Write([]string{
			r.FoundAt,
			r.Source,
			r.Title,
			fmt.Sprintf("%.2f %s", r.Price, r.Currency),
			r.URL,
		})
	}
}

func displayResults(results []Result) {
	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "SOURCE\tTITLE\tPRICE\tLINK")

	for _, r := range results {
		// Truncate title if too long
		title := r.Title
		if len(title) > 50 {
			title = title[:47] + "..."
		}

		fmt.Fprintf(w, "%s\t%s\t%.2f %s\t%s\n", r.Source, title, r.Price, r.Currency, r.URL)
	}
	w.Flush()
}
