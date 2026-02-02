package config

import (
	"encoding/json"
	"io/ioutil"
)

type WarData struct {
	TrainID     string `json:"train_id"`
	Origin      string `json:"origin"`
	Destination string `json:"destination"`
	Date        string `json:"date"`
	Name        string `json:"name"`
	NIK         string `json:"nik"`
}

type WarWorker struct {
	WorkerName string    `json:"worker_name"`
	TargetTime string    `json:"target_time"` // hh:mm:ss
	Data       []WarData `json:"data"`
	Completed  bool      `json:"completed"`
	Log        string    `json:"log"`
}

func SaveWarWorker(path string, w WarWorker) error {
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
