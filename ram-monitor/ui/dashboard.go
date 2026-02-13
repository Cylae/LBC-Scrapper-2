package ui

import (
	"fmt"
	"os"
	"ram-monitor/model"
	"text/tabwriter"
	"time"
)

// State holds the current application state for rendering
type State struct {
	LastCheck    time.Time
	Status       string
	RecentOffers []model.Offer
	ErrorMsg     string
}

// Render draws the dashboard to the console
func Render(state State) {
	// Clear screen and move cursor to top-left
	// \033[H moves cursor to home
	// \033[2J clears the screen
	fmt.Print("\033[H\033[2J")

	// Print Header
	fmt.Println("================================================================")
	fmt.Println("   MONITEUR RAM CRUCIAL BALLISTIX (BL2K16G32C16) - CLI TOOL")
	fmt.Println("================================================================")
	fmt.Printf("Dernière vérification : %s\n", state.LastCheck.Format("15:04:05"))
	fmt.Printf("Statut                : %s\n", state.Status)
	if state.ErrorMsg != "" {
		fmt.Printf("Erreur                : %s\n", state.ErrorMsg)
	}
	fmt.Println("----------------------------------------------------------------")
	fmt.Println("")

	// Print Table
	if len(state.RecentOffers) > 0 {
		fmt.Println("Dernières Offres Trouvées :")
		fmt.Println("")

		// Use tabwriter for alignment
		w := tabwriter.NewWriter(os.Stdout, 0, 0, 3, ' ', 0)
		fmt.Fprintln(w, "HEURE\tTITRE\tPRIX\tSOURCE")
		fmt.Fprintln(w, "-----\t-----\t----\t------")

		for _, offer := range state.RecentOffers {
			// Truncate title
			title := offer.Title
			if len(title) > 50 {
				title = title[:47] + "..."
			}

			fmt.Fprintf(w, "%s\t%s\t%.2f €\t%s\n",
				offer.Timestamp.Format("15:04:05"),
				title,
				offer.Price,
				offer.Source,
			)
		}
		w.Flush()
	} else {
		fmt.Println("Aucune offre trouvée pour le moment.")
	}

	fmt.Println("")
	fmt.Println("----------------------------------------------------------------")
	fmt.Println("Les résultats sont sauvegardés dans 'resultats_ram.csv'.")
	fmt.Println("Appuyez sur 'Ctrl+C' pour quitter.")
}
