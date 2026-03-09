package main

import (
	"fmt"
	"io/ioutil"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestMassiveConcurrentWrites(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping massive test in short mode")
	}

	tmpFile, err := ioutil.TempFile("", "ram_massive_test_*.csv")
	if err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}
	defer os.Remove(tmpFile.Name())
	tmpFile.Close()

	originalCSV := CSVFile
	CSVFile = tmpFile.Name()
	defer func() { CSVFile = originalCSV }()

	// Re-init with new file
	initCSV()

	var wg sync.WaitGroup
	// 50 000 concurrent writes
	numRoutines := 50000

	start := time.Now()

	for i := 0; i < numRoutines; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			results := []Result{
				{
					Title:    fmt.Sprintf("Item %d", id),
					Price:    float64(id),
					Currency: "EUR",
					URL:      "http://test.com",
					FoundAt:  time.Now().Format("2006-01-02 15:04:05"),
					Source:   "Test",
				},
			}
			saveToCSV(results)
		}(i)
	}

	wg.Wait()
	duration := time.Since(start)
	t.Logf("Finished massive concurrent write test. Wrote %d records in %v", numRoutines, duration)

	info, err := os.Stat(CSVFile)
	if err != nil {
		t.Fatalf("Could not stat resulting file: %v", err)
	}

	if info.Size() < 1000 {
		t.Errorf("Resulting file is suspiciously small: %d bytes", info.Size())
	}
}

func TestMassiveScrapePayload(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping massive test in short mode")
	}

	// 50 000 items in the HTML payload
	var htmlBuilder strings.Builder
	htmlBuilder.WriteString("<html><head><title>eBay Search</title></head><body>")

	numItems := 50000
	for i := 0; i < numItems; i++ {
		title := "Crucial Ballistix 32GB"
		price := "150.00 EUR"
		if i%2 == 0 {
			title = "Some Random RAM 16GB"
			price = "250.00 EUR"
		}
		htmlBuilder.WriteString(fmt.Sprintf(`
			<div class="s-item">
				<div class="s-item__title">%s - ID %d</div>
				<div class="s-item__price">%s</div>
				<a class="s-item__link" href="http://example.com/%d">Link %d</a>
			</div>
		`, title, i, price, i, i))
	}
	htmlBuilder.WriteString("</body></html>")
	giganticHTML := htmlBuilder.String()

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, giganticHTML)
	}))
	defer ts.Close()

	originalBaseURL := BaseURL
	originalSearchQuery := SearchQuery
	BaseURL = ts.URL + "?"
	SearchQuery = "" // We just hit the mock without needing the real query path logic
	defer func() {
		BaseURL = originalBaseURL
		SearchQuery = originalSearchQuery
	}()

	start := time.Now()

	results, err := scrapeEbay()

	duration := time.Since(start)
	t.Logf("Finished parsing massive payload (%d items) in %v", numItems, duration)

	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	expectedValid := numItems / 2
	if len(results) != expectedValid {
		t.Errorf("Expected %d valid results from massive payload, got %d", expectedValid, len(results))
	}
}
