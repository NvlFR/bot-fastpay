package config

import (
	"encoding/json"
	"os"
)

type BulkSpamTarget struct {
	Origin      string `json:"origin"`
	Destination string `json:"destination"`
	Date        string `json:"date"`
	TrainCode   string `json:"train_code"`
	TrainClass  string `json:"train_class"`
	Adults      int    `json:"adults"`
	Infants     int    `json:"infants"`
	// Passenger data for this specific target
	Passengers []struct {
		Name     string `json:"name"`
		Identity string `json:"identity"`
	} `json:"passengers"`
}

func LoadBulkSpam(path string) ([]BulkSpamTarget, error) {
	var targets []BulkSpamTarget
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	err = json.Unmarshal(data, &targets)
	return targets, err
}
