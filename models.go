package main

import "time"

type MachineType string

const (
	TypeRoller   MachineType = "滚筒洗衣机"
	TypePulsator MachineType = "波轮洗衣机"
	TypeDryer    MachineType = "烘干机"
	TypeCombo    MachineType = "洗烘一体"
)

type MachineStatus string

const (
	StatusIdle    MachineStatus = "空闲"
	StatusInUse   MachineStatus = "使用中"
)

type Machine struct {
	ID     string        `json:"id"`
	Type   MachineType   `json:"type"`
	Price  int           `json:"price"`
	Status MachineStatus `json:"status"`
}

type UsageRecord struct {
	ID          string    `json:"id"`
	MachineID   string    `json:"machine_id"`
	UserName    string    `json:"user_name"`
	Phone       string    `json:"phone"`
	StartTime   time.Time `json:"start_time"`
	EndTime     time.Time `json:"end_time,omitempty"`
	Price       int       `json:"price"`
	IsCompleted bool      `json:"is_completed"`
}

type ReportItem struct {
	MachineID string `json:"machine_id"`
	Count     int    `json:"count"`
	Income    int    `json:"income"`
}

func ValidMachineType(t string) bool {
	switch MachineType(t) {
	case TypeRoller, TypePulsator, TypeDryer, TypeCombo:
		return true
	default:
		return false
	}
}
