package model

import "time"

// Offer represents a found RAM offer
type Offer struct {
	Timestamp time.Time
	Title     string
	Price     float64
	URL       string
	Source    string
}
