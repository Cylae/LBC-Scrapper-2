package scraper

import (
	"fmt"
	"math/rand"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"ram-monitor/model"

	"github.com/PuerkitoBio/goquery"
)

// Config holds scraping configuration
type Config struct {
	MaxPrice  float64
	Keywords  []string
	UserAgent string
}

var userAgents = []string{
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/91.0.4472.124 Safari/537.36",
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Edge/91.0.864.59",
	"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/14.1.1 Safari/605.1.15",
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:89.0) Gecko/20100101 Firefox/89.0",
}

// Pre-compile regex for performance
var priceRegex = regexp.MustCompile(`[0-9]+[.,]?[0-9]*`)

func getRandomUserAgent() string {
	return userAgents[rand.Intn(len(userAgents))]
}

// ScrapeEbay searches eBay for the specific RAM
func ScrapeEbay(targetKeywords []string, maxPrice float64) ([]model.Offer, error) {
	// eBay search URL structure
	// _nkw = keywords
	// _sop=10 (Newly Listed)
	url := "https://www.ebay.fr/sch/i.html?_nkw=Crucial+Ballistix+32GB&_sacat=0&_sop=10"

	client := &http.Client{
		Timeout: 30 * time.Second,
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("User-Agent", getRandomUserAgent())
	req.Header.Set("Accept-Language", "fr-FR,fr;q=0.9,en-US;q=0.8,en;q=0.7")

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("network error: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("non-200 status code: %d", resp.StatusCode)
	}

	doc, err := goquery.NewDocumentFromReader(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to parse HTML: %w", err)
	}

	var offers []model.Offer

	// Common eBay item container: .s-item
	doc.Find(".s-item").Each(func(i int, s *goquery.Selection) {
		title := s.Find(".s-item__title").Text()
		priceText := s.Find(".s-item__price").Text()
		link, _ := s.Find(".s-item__link").Attr("href")

		// Remove "New Listing" prefix if present
		title = strings.TrimPrefix(title, "New Listing")
		title = strings.TrimSpace(title)

		if title == "" || priceText == "" {
			return
		}

		// Filter by keywords (Strict check)
		titleLower := strings.ToLower(title)
		if !strings.Contains(titleLower, "crucial") || !strings.Contains(titleLower, "ballistix") {
			return
		}

		// Check capacity: "32gb", "32go", "2x16"
		is32GB := strings.Contains(titleLower, "32gb") || strings.Contains(titleLower, "32go") || (strings.Contains(titleLower, "2x16") || strings.Contains(titleLower, "2 x 16"))
		if !is32GB {
			return
		}

		// Parse Price
		priceVal, err := parsePrice(priceText)
		if err != nil {
			return
		}

		if priceVal > maxPrice {
			return
		}

		source := "eBay"

		offer := model.Offer{
			Timestamp: time.Now(),
			Title:     title,
			Price:     priceVal,
			URL:       link,
			Source:    source,
		}
		offers = append(offers, offer)
	})

	return offers, nil
}

func parsePrice(priceStr string) (float64, error) {
	// Regex to find number (using pre-compiled regex)
	match := priceRegex.FindString(priceStr)
	if match == "" {
		return 0, fmt.Errorf("no number found")
	}

	// Normalize decimal separator
	match = strings.ReplaceAll(match, ",", ".")

	val, err := strconv.ParseFloat(match, 64)
	if err != nil {
		return 0, err
	}
	return val, nil
}
