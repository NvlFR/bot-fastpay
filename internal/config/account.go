package config

import (
	"encoding/json"
	"io/ioutil"
	"os"
)

type Account struct {
	PhoneNumber string `json:"phone_number"`
	Pin         string `json:"pin"`
	Email       string `json:"email"`
	ChatID      string `json:"chatId"`
}

func LoadAccounts(path string) ([]Account, error) {
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return []Account{}, nil
	}

	data, err := ioutil.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var accounts []Account
	if err := json.Unmarshal(data, &accounts); err != nil {
		return nil, err
	}

	return accounts, nil
}

func SaveAccounts(path string, accounts []Account) error {
	data, err := json.MarshalIndent(accounts, "", "  ")
	if err != nil {
		return err
	}

	return ioutil.WriteFile(path, data, 0644)
}
