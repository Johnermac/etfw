package main

import (
	"encoding/json"
	"os"
	"time"
)

type ETFState struct {
	Symbol    string          `json:"symbol"`
	PeakPrice float64         `json:"peak_price"`
	PeakDate  time.Time       `json:"peak_date"`
	Alerted   map[string]bool `json:"alerted"`
}

type StateStore map[string]*ETFState

func LoadState(path string) (StateStore, error) {
	f, err := os.Open(path)
	if os.IsNotExist(err) {
		return StateStore{}, nil
	}
	if err != nil {
		return nil, err
	}
	defer f.Close()

	stat, err := f.Stat()
	if err != nil {
		return nil, err
	}

	if stat.Size() == 0 {
		return StateStore{}, nil
	}

	var s StateStore
	if err := json.NewDecoder(f).Decode(&s); err != nil {
		return nil, err
	}

	return s, nil
}

func SaveState(path string, s StateStore) error {
	tmp := path + ".tmp"

	f, err := os.Create(tmp)
	if err != nil {
		return err
	}

	enc := json.NewEncoder(f)
	enc.SetIndent("", "  ")

	if err := enc.Encode(s); err != nil {
		f.Close()
		return err
	}

	if err := f.Sync(); err != nil {
		f.Close()
		return err
	}

	if err := f.Close(); err != nil {
		return err
	}

	return os.Rename(tmp, path)
}
