package config

import (
	"encoding/json"
	"io/ioutil"
	"os"
	"path/filepath"
)

type Passenger struct {
	Name string `json:"name"`
	NIK  string `json:"nik"`
}

type WarData struct {
	Label       string `json:"label"` // e.g. "Data 1"
	TrainID     string `json:"train_id"`
	Origin      string `json:"origin"`
	Destination string `json:"destination"`
	Date        string `json:"date"`
	
	Passengers  []Passenger `json:"passengers"`
	AdultCount  int         `json:"adult"`
	InfantCount int         `json:"infant"`
	
	// New Targeting Logic
	Mode    string      `json:"mode"` // "ID" or "FILTER"
	Filter  TrainFilter `json:"filter"`
}

type TrainFilter struct {
	TrainNameKeyword string `json:"train_name_keyword"`
	// TrainCode removed as per user request
	Class    string `json:"class"`
	Subclass string `json:"subclass"`
	
	MinTime string `json:"min_time"`
	MaxTime string `json:"max_time"`
	
	MinPrice int `json:"min_price"`
	MaxPrice int `json:"max_price"`
}

type WarWorker struct {
	WorkerName string    `json:"worker_name"`
	TargetTime string    `json:"target_time"` // hh:mm:ss
	SpamInterval int     `json:"spam_interval"` // milliseconds
	Data       []WarData `json:"data"`
	Completed  bool      `json:"completed"`
	Log        string    `json:"log"`
}


func SaveWarWorker(path string, w WarWorker) error {
	// Create directory if not exists
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	
	data, err := json.MarshalIndent(w, "", "  ")
	if err != nil {
		return err
	}
	return ioutil.WriteFile(path, data, 0644)
}

func LoadWarWorker(path string) (WarWorker, error) {
	var w WarWorker
	data, err := ioutil.ReadFile(path)
	if err != nil {
		return w, err
	}
	err = json.Unmarshal(data, &w)
	return w, err
}
