package flow

import (
	"encoding/csv"
	"fmt"
	"os"
	"time"
)

// ScrapeRange loops through dates and saves all schedules to CSV
func (w *Worker) ScrapeRange(origin, dest, startDateStr string, days int) error {
	// Parse Start Date
	layout := "02/01/2006"
	startDate, err := time.Parse(layout, startDateStr)
	if err != nil {
		return fmt.Errorf("invalid date format (DD/MM/YYYY): %v", err)
	}

	// Create CSV File
	filename := fmt.Sprintf("schedules_%s_%s_%d.csv", origin, dest, time.Now().Unix())
	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	// Header
	header := []string{"Date", "TrainID", "TrainName", "Class", "SubClass", "DepTime", "ArvTime", "Price"}
	writer.Write(header)

	fmt.Printf("[SCRAPER] Starting scraping for %s -> %s (%d days)\n", origin, dest, days)

	for i := 0; i < days; i++ {
		currentDate := startDate.AddDate(0, 0, i)
		dateStr := currentDate.Format(layout)
		
		fmt.Printf("[%d/%d] Scraping %s... ", i+1, days, dateStr)
		
		// Update Config for Search
		w.Config.Origin = origin
		w.Config.Destination = dest
		w.Config.Date = dateStr
		w.Config.AdultQuantity = 1
		w.Config.InfantQuantity = 0

		// Execute Search
		schedules, err := w.Search()
		if err != nil {
			fmt.Printf("FAILED: %v\n", err)
			continue
		}

		count := 0
		for _, item := range schedules {
			s, ok := item.(map[string]interface{})
			if !ok { continue }

			// Extract Fields
			trainID := fmt.Sprintf("%v", s["train_no"])
			trainName := fmt.Sprintf("%v", s["train_name"])
			cls := fmt.Sprintf("%v", s["class"])
			subCls := fmt.Sprintf("%v", s["subclass"])
			dep := fmt.Sprintf("%v", s["dep_time"])
			arv := fmt.Sprintf("%v", s["arv_time"])
			price := fmt.Sprintf("%v", s["price"])

			// Write Row
			row := []string{dateStr, trainID, trainName, cls, subCls, dep, arv, price}
			writer.Write(row)
			count++
		}
		
		fmt.Printf("Matches: %d\n", count)
		time.Sleep(100 * time.Millisecond) // Turbo Mode
	}

	fmt.Printf("[SCRAPER] Completed! Saved to %s\n", filename)
	return nil
}
