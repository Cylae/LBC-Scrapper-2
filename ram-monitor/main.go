package main

import (
	"fmt"
	"math/rand"
	"os"
	"os/signal"
	"ram-monitor/model"
	"ram-monitor/scraper"
	"ram-monitor/storage"
	"ram-monitor/ui"
	"syscall"
	"time"
)

const (
	TargetPrice = 160.0
	MinSleep    = 120 // seconds (2 minutes)
	MaxSleep    = 300 // seconds (5 minutes)
)

func main() {
	// Initialize random seed
	rand.Seed(time.Now().UnixNano())

	// Ensure CSV is writable
	if err := storage.EnsureFileAccessible(); err != nil {
		fmt.Printf("Erreur critique: Impossible d'écrire le fichier CSV (%v)\n", err)
		return
	}

	// Channel for graceful shutdown
	stopChan := make(chan os.Signal, 1)
	signal.Notify(stopChan, os.Interrupt, syscall.SIGTERM)

	// Application state
	state := ui.State{
		Status:       "Initialisation...",
		RecentOffers: []model.Offer{},
	}

	// Main loop ticker (immediate first run)
	timer := time.NewTimer(0)
	defer timer.Stop()

	// Keep track of all offers found this session to display in table (limit to last 10)
	var sessionOffers []model.Offer

	for {
		select {
		case <-stopChan:
			fmt.Println("\nArrêt du programme...")
			return

		case <-timer.C:
			// Update UI: Scanning
			state.Status = "Recherche en cours..."
			state.ErrorMsg = ""
			state.LastCheck = time.Now()
			ui.Render(state)

			// Perform Scrape
			// Keywords are hardcoded inside scraper based on logic, but we can pass generic ones here if needed
			offers, err := scraper.ScrapeEbay(nil, TargetPrice)
			if err != nil {
				state.ErrorMsg = fmt.Sprintf("Erreur réseau: %v", err)
			} else {
				// Process new offers
				newCount := 0
				for _, offer := range offers {
					if saveErr := storage.AppendOffer(offer); saveErr != nil {
						state.ErrorMsg = fmt.Sprintf("Erreur sauvegarde: %v", saveErr)
					}

					// Update session offers for UI (prepend)
					sessionOffers = append([]model.Offer{offer}, sessionOffers...)
					newCount++
				}

				if newCount > 0 {
					state.Status = fmt.Sprintf("Succès! %d offres trouvées.", newCount)
				} else {
					state.Status = "Aucune nouvelle offre correspondant aux critères."
				}
			}

			// Trim session offers to last 10 for UI
			if len(sessionOffers) > 10 {
				sessionOffers = sessionOffers[:10]
			}
			state.RecentOffers = sessionOffers

			// Calculate next sleep
			sleepDuration := time.Duration(rand.Intn(MaxSleep-MinSleep)+MinSleep) * time.Second
			state.Status += fmt.Sprintf(" Pause pour %v...", sleepDuration)
			ui.Render(state)

			// Reset timer
			timer.Reset(sleepDuration)
		}
	}
}
