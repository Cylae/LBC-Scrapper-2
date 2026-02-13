package storage

import (
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
	"ram-monitor/model"
)

const fileName = "resultats_ram.csv"

// AppendOffer adds a new offer to the CSV file
func AppendOffer(offer model.Offer) error {
	// Check if file exists to determine if we need a header
	fileInfo, err := os.Stat(fileName)
	fileExists := !os.IsNotExist(err)

	f, err := os.OpenFile(fileName, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return fmt.Errorf("failed to open file: %w", err)
	}
	defer f.Close()

	w := csv.NewWriter(f)
	defer w.Flush()

	// Write header if new file
	if !fileExists || (err == nil && fileInfo.Size() == 0) {
		header := []string{"Date/Heure", "Titre Complet", "Prix", "Lien URL", "Source"}
		if err := w.Write(header); err != nil {
			return fmt.Errorf("failed to write header: %w", err)
		}
	}

	record := []string{
		offer.Timestamp.Format("2006-01-02 15:04:05"),
		offer.Title,
		fmt.Sprintf("%.2f", offer.Price),
		offer.URL,
		offer.Source,
	}

	if err := w.Write(record); err != nil {
		return fmt.Errorf("failed to write record: %w", err)
	}

	return nil
}

// EnsureFileAccessible checks if we can write to the current directory
func EnsureFileAccessible() error {
	path, err := filepath.Abs(fileName)
	if err != nil {
		return err
	}
	// Try creating or appending to check permissions
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	f.Close()
	return nil
}
