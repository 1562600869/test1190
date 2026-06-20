package main

import (
	"encoding/json"
	"os"
)

const (
	machinesFile = "machines.json"
	recordsFile  = "records.json"
)

func LoadMachines() ([]Machine, error) {
	if _, err := os.Stat(machinesFile); os.IsNotExist(err) {
		return []Machine{}, nil
	}
	data, err := os.ReadFile(machinesFile)
	if err != nil {
		return nil, err
	}
	var machines []Machine
	if err := json.Unmarshal(data, &machines); err != nil {
		return nil, err
	}
	return machines, nil
}

func SaveMachines(machines []Machine) error {
	data, err := json.MarshalIndent(machines, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(machinesFile, data, 0644)
}

func LoadRecords() ([]UsageRecord, error) {
	if _, err := os.Stat(recordsFile); os.IsNotExist(err) {
		return []UsageRecord{}, nil
	}
	data, err := os.ReadFile(recordsFile)
	if err != nil {
		return nil, err
	}
	var records []UsageRecord
	if err := json.Unmarshal(data, &records); err != nil {
		return nil, err
	}
	return records, nil
}

func SaveRecords(records []UsageRecord) error {
	data, err := json.MarshalIndent(records, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(recordsFile, data, 0644)
}
