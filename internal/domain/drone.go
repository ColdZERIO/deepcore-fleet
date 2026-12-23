package domain

type DroneType string

const (
	DroneTypeScout     DroneType = "SCOUT"
	DroneTypeMining    DroneType = "MINING"
	DroneTypeTransport DroneType = "TRANSPORT"
)

type DroneStatus string

const (
	DroneStatusDocked    DroneStatus = "DOCKED"
	DroneStatusFlying    DroneStatus = "FLYING"
	DroneStatusScanning  DroneStatus = "SCANNING"
	DroneStatusMining    DroneStatus = "MINING"
	DroneStatusReturning DroneStatus = "RETURNING"
	DroneStatusUnloading DroneStatus = "UNLOADING"
	DroneStatusCharging  DroneStatus = "CHARGING"
	DroneStatusOffline   DroneStatus = "OFFLINE"
)

type Drone struct {
	ID              string
	Name            string
	Type            DroneType
	Status          DroneStatus
	BatteryPercent  uint32
	CargoCapacityKg int64
	CurrentCargoKg  int64
}

func (d Drone) IsCargoFull() bool {
	return d.CargoCapacityKg > 0 && d.CurrentCargoKg >= d.CargoCapacityKg
}

func (d Drone) AvailableCargoSpace() int64 {
	return max(0, d.CargoCapacityKg-d.CurrentCargoKg)
}

func (d Drone) CanMain() bool {
	return d.Type == DroneTypeMining &&
		d.Status == DroneStatusMining &&
		d.AvailableCargoSpace() > 0 &&
		d.BatteryPercent > 10
}
